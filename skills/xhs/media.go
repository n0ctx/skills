package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type File struct {
	Path        string `json:"path"`
	Quality     string `json:"quality,omitempty"`
	motionIndex int    // 1-based source image, including motion found only in the JPEG
}

func extension(b []byte, video bool) string {
	if video {
		if len(b) >= 12 && string(b[4:8]) == "ftyp" {
			return ".mp4"
		}
		return ""
	}
	if len(b) >= 12 && string(b[4:8]) == "ftyp" {
		switch string(b[8:12]) {
		case "heic", "heix":
			return ".heic"
		case "mif1":
			return ".heif"
		case "avif", "avis":
			return ".avif"
		}
	}
	return map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp", "image/gif": ".gif"}[http.DetectContentType(b)]
}

// Detect short CDN responses without decoding pixels or requiring FFmpeg.
func complete(f *os.File, head []byte, ext string) bool {
	st, e := f.Stat()
	if e != nil || st.Size() < 24 {
		return false
	}
	total := st.Size()
	ends := func(s string) bool {
		b := make([]byte, len(s))
		_, e := f.ReadAt(b, total-int64(len(s)))
		return e == nil && string(b) == s
	}
	switch ext {
	case ".png":
		return total >= 57 && string(head[12:16]) == "IHDR" && ends("IEND\xaeB`\x82")
	case ".jpg":
		return ends("\xff\xd9") || motion(f, total) != nil
	case ".gif":
		return ends(";")
	case ".webp":
		return int64(binary.LittleEndian.Uint32(head[4:8]))+8 == total
	}
	// ISO BMFF: require metadata and media data boxes within the file.
	var meta, data bool
	var h [16]byte
	pos := int64(0)
	for i := 0; i < 4096 && pos < total; i++ {
		if _, e = f.ReadAt(h[:8], pos); e != nil {
			return false
		}
		size := int64(binary.BigEndian.Uint32(h[:4]))
		if size == 1 {
			if _, e = f.ReadAt(h[8:], pos+8); e != nil {
				return false
			}
			size = int64(binary.BigEndian.Uint64(h[8:]))
			if size < 16 {
				return false
			}
		} else if size == 0 {
			size = total - pos
		}
		if size < 8 || size > total-pos {
			return false
		}
		if size > 8 {
			switch string(h[4:8]) {
			case "moov":
				meta = ext == ".mp4"
			case "meta":
				meta = meta || ext != ".mp4"
			case "mdat":
				data = true
			}
		}
		pos += size
	}
	return pos == total && meta && data
}

// Some original JPEGs contain a better motion track than imageList.stream.
// Layout observed on notes_pre_post: JPEG | MP4 | 40-byte footer ending in LIVE_<size>.
func motion(f *os.File, total int64) *io.SectionReader {
	var tail [40]byte
	if _, e := f.ReadAt(tail[:], total-40); e != nil {
		return nil
	}
	size, ok := strings.CutPrefix(strings.TrimSpace(string(tail[20:])), "LIVE_")
	n, e := strconv.ParseInt(size, 10, 64)
	if !ok || e != nil || n < 24 || n > total-42 {
		return nil
	}
	start := total - 40 - n
	var boundary [10]byte
	if _, e = f.ReadAt(boundary[:], start-2); e != nil || string(boundary[:2]) != "\xff\xd9" || string(boundary[6:]) != "ftyp" {
		return nil
	}
	// The LIVE length includes an optional 20-byte producer tag.
	var tag [20]byte
	if _, e := f.ReadAt(tag[:], total-60); e == nil && strings.HasPrefix(string(tag[:]), "v3_") {
		n -= 20
	}
	return io.NewSectionReader(f, start, n)
}

func saveMotion(still, path string) bool {
	if !strings.HasSuffix(still, ".jpg") {
		return false
	}
	f, e := os.Open(still)
	if e != nil {
		return false
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return false
	}
	src := motion(f, st.Size())
	if src == nil {
		return false
	}
	out, e := os.Create(path)
	if e != nil {
		return false
	}
	n, e := io.Copy(out, src)
	ok := e == nil && n == src.Size() && complete(out, nil, ".mp4")
	if out.Close() != nil || !ok {
		os.Remove(path)
		return false
	}
	return true
}
func transfer(ctx context.Context, raw, path string, video bool, limit int64) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	u, e := url.Parse(raw)
	if e != nil {
		return "", invalid
	}
	for i := 0; i < 4; i++ {
		r, e := request(ctx, u, desktop, true)
		if e != nil {
			return "", e
		}
		if r.StatusCode != 200 {
			r.Body.Close()
			u, e = r.Location()
			if e != nil {
				return "", unavailable
			}
			if e = redirectProblem(u); e != nil {
				return "", e
			}
			continue
		}
		defer r.Body.Close()
		if r.ContentLength > limit {
			return "", tooLarge
		}
		head := make([]byte, 512)
		size, e := io.ReadFull(r.Body, head)
		if e != nil && e != io.ErrUnexpectedEOF {
			return "", e
		}
		ext := extension(head[:size], video)
		if ext == "" {
			if bytes.HasPrefix(bytes.TrimSpace(head[:size]), []byte("<")) || strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
				page := io.MultiReader(bytes.NewReader(head[:size]), r.Body)
				data, _ := io.ReadAll(io.LimitReader(page, min(limit, pageLimit)))
				if e := titleProblem(data); e != nil {
					return "", e
				}
			}
			return "", errors.New("unexpected media format")
		}
		path += ext
		f, e := os.Create(path)
		if e != nil {
			return "", e
		}
		_, e = f.Write(head[:size])
		if e == nil {
			var n int64
			n, e = io.Copy(f, io.LimitReader(r.Body, limit-int64(size)+1))
			if e == nil && r.ContentLength >= 0 && n+int64(size) != r.ContentLength {
				e = io.ErrUnexpectedEOF
			}
			if n+int64(size) > limit {
				e = tooLarge
			}
		}
		if e == nil && !complete(f, head[:size], ext) {
			e = errors.New("incomplete media container")
		}
		closeErr := f.Close()
		if e == nil {
			e = closeErr
		}
		if e != nil {
			os.Remove(path)
			return "", e
		}
		return path, nil
	}
	return "", unavailable
}

var tooLarge = errors.New("media exceeds size limit; raise --max-mib")

func stopDownload(e error) bool {
	var f failure
	return errors.As(e, &f) || errors.Is(e, context.DeadlineExceeded) || errors.Is(e, context.Canceled) || errors.Is(e, limited) || errors.Is(e, transient) || errors.Is(e, login)
}

func (o options) downloadMedia(ctx context.Context, a Asset, path string, video bool) (File, error) {
	var last error = errors.New("no public media URL")
	for _, src := range a.Sources {
		var p string
		e := withTraffic(ctx, false, func() error {
			var err error
			p, err = transfer(ctx, src.URL, path, video, o.maxMiB<<20)
			return err
		})
		if e == nil {
			return File{Path: p, Quality: src.Quality}, nil
		}
		if errors.Is(e, expired) || (!errors.Is(last, expired) && !errors.Is(last, tooLarge)) {
			last = e
		}
		var pe *os.PathError
		if errors.As(e, &pe) || stopDownload(e) || ctx.Err() != nil {
			last = e
			break
		}
	}
	return File{}, fmt.Errorf("%s: %w", filepath.Base(path), last)
}

func probeFrames(ctx context.Context, video string) (float64, int, error) {
	b, e := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-select_streams", "V:0", "-show_entries", "stream=width,height,duration:format=duration", "-of", "csv=p=0", video).Output()
	// Strip only the two added columns. Keep the previous CSV duration
	// parsing, including format fallback for streams with side data.
	fields := string(b)
	var width, height int
	if w, rest, ok := strings.Cut(fields, ","); ok {
		if h, tail, ok := strings.Cut(rest, ","); ok {
			width, _ = strconv.Atoi(w)
			height, _ = strconv.Atoi(h)
			fields = tail
		}
	}
	var duration float64
	for _, field := range strings.Fields(fields) {
		if d, err := strconv.ParseFloat(field, 64); err == nil && d > 0 {
			duration = d
			break
		}
	}
	if e != nil || duration <= 0 {
		return 0, 0, errors.New("ffprobe: no video duration")
	}
	// Share startup, but not seek state. Cap concurrent decoder surfaces
	// at roughly two 1080p streams; large or unknown inputs run alone.
	batch := 1
	if width > 0 && height > 0 {
		batch = max(1, min(4, 2*1920*1080/width/height))
	}
	return duration, batch, nil
}

func derive(ctx context.Context, video, dir string, o options) ([]File, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var files []File
	input := []string{"-protocol_whitelist", "file", "-f", "mov"}
	run := func(names []string, args []string) error {
		cmd := exec.CommandContext(ctx, "ffmpeg", append([]string{"-nostdin", "-loglevel", "error"}, args...)...)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: ffmpeg failed; check source tracks and codecs", names[0])
		}
		for _, name := range names {
			if st, e := os.Stat(filepath.Join(dir, name)); e != nil || st.Size() == 0 {
				return fmt.Errorf("%s: empty ffmpeg output", name)
			}
		}
		for _, name := range names {
			files = append(files, File{Path: filepath.Join(dir, name)})
		}
		return nil
	}
	if o.audio {
		args := append(input, "-i", video, "-map", "0:a:0", "-c:a", "copy", filepath.Join(dir, "audio.m4a"))
		if e := run([]string{"audio.m4a"}, args); e != nil {
			return nil, e
		}
	}
	if o.frames > 0 {
		duration, batch, err := probeFrames(ctx, video)
		if err != nil {
			return nil, err
		}
		for i := 0; i < o.frames; {
			count := min(batch, o.frames-i)
			var args, names []string
			for j := 0; j < count; j++ {
				pos := duration * (float64(i+j) + 0.5) / float64(o.frames)
				args = append(args, input...)
				// Avoid a full CPU-sized decoder pool per simultaneous seek.
				if count > 1 {
					args = append(args, "-threads:v", strconv.Itoa(8/count))
				}
				args = append(args, "-ss", fmt.Sprintf("%.6f", pos), "-noaccurate_seek", "-i", video)
			}
			// Keep preroll from each seek. Rounding later timestamps up makes
			// output time zero the frame visible at pos, even inside the last frame.
			for j := 0; j < count; j++ {
				name := fmt.Sprintf("frame-%02d.jpg", i+j+1)
				names = append(names, name)
				args = append(args, "-map", fmt.Sprintf("%d:V:0", j), "-vf", "fps=1:start_time=0:round=up:eof_action=pass", "-frames:v", "1", "-q:v", "2", "-update", "1", filepath.Join(dir, name))
			}
			if err := run(names, args); err != nil {
				if count == 1 || ctx.Err() != nil {
					return nil, err
				}
				// Recover from resource limits and identify the exact failing frame.
				for _, name := range names {
					os.Remove(filepath.Join(dir, name))
				}
				batch = 1
				continue
			}
			i += count
		}
	}
	return files, nil
}
func save(ctx context.Context, n Note, o options) (files []File, err error) {
	video := n.Type == "video"
	if video && (o.live || o.image != 0) {
		return nil, errors.New("use --download for a video note")
	}
	if o.image < 0 || o.image > len(n.Images) {
		return nil, fmt.Errorf("choose --image 1 to %d", len(n.Images))
	}
	if !video && (o.frames > 0 || o.audio) {
		return nil, errors.New("this note has no video")
	}
	if !video && len(n.Images) == 0 {
		return nil, errors.New("no public images")
	}
	base, e := filepath.Abs(o.out)
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(base, 0755); e != nil {
		return nil, e
	}
	dir, e := os.MkdirTemp(base, "xhs-"+n.ID+"-")
	if e != nil {
		return nil, e
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	if !video {
		clips := 0
		for i, a := range n.Images {
			if o.image > 0 && o.image != i+1 {
				continue
			}
			keep := !o.live || o.download
			var still File
			embedded := len(a.Sources) > 0 && strings.Contains(a.Sources[0].URL, "/notes_pre_post/")
			if keep || embedded {
				still, e = o.downloadMedia(ctx, a, filepath.Join(dir, fmt.Sprintf("image-%02d", i+1)), false)
				if e != nil && (keep || len(a.Live) == 0 || stopDownload(e)) {
					return nil, e
				}
				if keep {
					files = append(files, still)
				} else if still.Path != "" {
					defer os.Remove(still.Path)
				}
			}
			if o.live && (still.Path != "" || len(a.Live) > 0) {
				path := filepath.Join(dir, fmt.Sprintf("live-%02d", i+1))
				clip := File{Path: path + ".mp4", Quality: "original"}
				if !saveMotion(still.Path, clip.Path) {
					if len(a.Live) == 0 {
						continue
					}
					clip, e = o.downloadMedia(ctx, Asset{Sources: a.Live}, path, true)
					if e != nil {
						return nil, e
					}
				}
				clip.motionIndex = i + 1
				files = append(files, clip)
				clips++
			}
		}
		if o.live && clips == 0 {
			return nil, errors.New("no motion clip for selected images")
		}
		return files, nil
	}
	f, e := o.downloadMedia(ctx, n.Video, filepath.Join(dir, "video"), true)
	if e != nil {
		return nil, e
	}
	if o.download {
		files = append(files, f)
	} else {
		defer os.Remove(f.Path)
	}
	extra, e := derive(ctx, f.Path, dir, o)
	if e != nil {
		return nil, e
	}
	return append(files, extra...), nil
}
