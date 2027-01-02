package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type File struct {
	Path    string `json:"path"`
	At      string `json:"at,omitempty"`
	Quality string `json:"quality,omitempty"`
}

type media struct {
	at              []int
	frames          int
	audio, download bool
	out             string
}

func (m media) stills() bool { return len(m.at) > 0 || m.frames > 0 }
func (m media) wanted() bool { return m.stills() || m.audio || m.download }

func (m media) tools() error {
	if !m.wanted() {
		return nil
	}
	for _, bin := range []string{"yt-dlp", "ffmpeg"} {
		if _, err := exec.LookPath(bin); err != nil {
			return failure{Code: "missing_tool", Message: "install " + bin + " or omit media options"}
		}
	}
	return nil
}

var timePattern = regexp.MustCompile(`^(?:(?:([0-9]{1,3}):)?([0-9]{1,3}):)?([0-9]{1,6})$`)

func parseTimes(raw string) ([]int, error) {
	var out []int
	for _, s := range strings.Split(raw, ",") {
		m := timePattern.FindStringSubmatch(strings.TrimSpace(s))
		if m == nil {
			return nil, bad("--at takes times such as 90, 12:30 or 1:02:03, separated by commas")
		}
		h, _ := strconv.Atoi(m[1])
		min, _ := strconv.Atoi(m[2])
		sec, _ := strconv.Atoi(m[3])
		if m[2] != "" && sec > 59 || m[1] != "" && min > 59 {
			return nil, bad("invalid time %q", s)
		}
		out = append(out, h*3600+min*60+sec)
	}
	if len(out) > 32 {
		return nil, bad("--at takes at most 32 times")
	}
	return out, nil
}

// moments merges exact times with the midpoints of equal intervals.
func (m media) moments(duration int) ([]int, error) {
	out := append([]int{}, m.at...)
	for _, t := range m.at {
		if t >= duration {
			return nil, bad("--at %s is past the end; this part lasts %s", clock(t), clock(duration))
		}
	}
	for i := range m.frames {
		out = append(out, duration*(2*i+1)/(2*m.frames))
	}
	return out, nil
}

func (m media) save(ctx context.Context, v Video) (files []File, err error) {
	if v.Paid {
		return nil, failure{Code: "paid", Message: "paid or members-only video; media is not supported"}
	}
	times, err := m.moments(v.Duration)
	if err != nil {
		return nil, err
	}
	s, err := openStore()
	if err != nil {
		return nil, err
	}
	parent, err := filepath.Abs(m.out)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(parent, fmt.Sprintf("bili-%s-p%d-", v.ID, v.Part))
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	err = s.admit(ctx, func() error {
		if len(times) > 0 {
			got, err := stills(ctx, v, dir, times)
			if err != nil {
				return err
			}
			files = append(files, got...)
		}
		if m.audio {
			f, err := download(ctx, v, dir, "audio.%(ext)s", "ba[ext=m4a]/ba")
			if err != nil {
				return err
			}
			files = append(files, f)
		}
		if m.download {
			f, err := download(ctx, v, dir, "video.%(ext)s", "bv*[vcodec^=avc1]+ba[ext=m4a]/bv*+ba/b")
			if err != nil {
				return err
			}
			files = append(files, f)
		}
		return nil
	})
	return files, err
}

// ytdlp never reads the user's configuration or any browser's cookies.
func ytdlp(ctx context.Context, v Video, args ...string) ([]byte, error) {
	args = append([]string{"--ignore-config", "--no-playlist", "--no-warnings", "--no-progress", "--socket-timeout", "20", "--retries", "3"}, args...)
	return command(ctx, "yt-dlp", append(args, "--", v.URL)...)
}

var httpRefusal = regexp.MustCompile(`HTTP [Ee]rror (403|412|429)`)

// guard runs a tool and kills its whole process group once bili is gone, even
// if bili was killed outright. File 3 is a pipe that only bili holds open.
const guard = `"$@" 3<&- & c=$!; (read _ <&3; kill -KILL 0) >/dev/null 2>&1 & w=$!; wait $c; s=$?; kill $w; exit $s`

func command(ctx context.Context, name string, args ...string) ([]byte, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	defer w.Close()
	cmd := exec.CommandContext(ctx, "/bin/sh", append([]string{"-c", guard, "bili", name}, args...)...)
	cmd.ExtraFiles = []*os.File{r}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var out, log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &log
	err = cmd.Run()
	if err == nil {
		return out.Bytes(), nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if m := httpRefusal.FindStringSubmatch(log.String()); m != nil {
		return nil, refusal("HTTP " + m[1])
	}
	lines := strings.Split(strings.TrimSpace(log.String()), "\n")
	return nil, failure{Code: "media", Message: name + " failed: " + lines[len(lines)-1]}
}

func download(ctx context.Context, v Video, dir, name, format string) (File, error) {
	out, err := ytdlp(ctx, v, "-f", format, "--merge-output-format", "mp4", "-o", filepath.Join(strings.ReplaceAll(dir, "%", "%%"), name),
		"--no-simulate", "--print", "after_move:%(.{filepath,height})j")
	if err != nil {
		return File{}, err
	}
	var r struct {
		Path   string `json:"filepath"`
		Height int    `json:"height"`
	}
	if json.Unmarshal(out, &r) != nil || r.Path == "" {
		return File{}, failure{Code: "media", Message: "yt-dlp did not report a saved file"}
	}
	f := File{Path: r.Path}
	if r.Height > 0 {
		f.Quality = fmt.Sprintf("%dp", r.Height)
	}
	return f, nil
}

// stills seeks inside the remote stream, so a long video is not downloaded.
func stills(ctx context.Context, v Video, dir string, times []int) ([]File, error) {
	out, err := ytdlp(ctx, v, "-f", "bv*[vcodec^=avc1]/bv*/b", "-J")
	if err != nil {
		return nil, err
	}
	var s struct {
		URL     string            `json:"url"`
		Height  int               `json:"height"`
		Headers map[string]string `json:"http_headers"`
	}
	if json.Unmarshal(out, &s) != nil || !strings.HasPrefix(s.URL, "https://") {
		return nil, failure{Code: "media", Message: "no readable video stream"}
	}
	var headers strings.Builder
	for k, h := range s.Headers {
		if !strings.ContainsAny(k+h, "\r\n") {
			fmt.Fprintf(&headers, "%s: %s\r\n", k, h)
		}
	}
	var files []File
	for _, t := range times {
		at := clock(t)
		path := filepath.Join(dir, fmt.Sprintf("frame-%02d-%s.jpg", len(files)+1, strings.ReplaceAll(at, ":", "-")))
		_, err := command(ctx, "ffmpeg", "-nostdin", "-v", "warning", "-rw_timeout", "20000000", "-headers", headers.String(),
			"-ss", strconv.Itoa(t), "-i", s.URL, "-frames:v", "1", "-q:v", "2", "-update", "1", path)
		if err != nil {
			return nil, err
		}
		if st, err := os.Stat(path); err != nil || st.Size() == 0 {
			return nil, errors.New("no frame at " + at)
		}
		files = append(files, File{Path: path, At: at, Quality: fmt.Sprintf("%dp", s.Height)})
	}
	return files, nil
}
