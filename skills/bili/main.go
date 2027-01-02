// Command bili reads public Bilibili videos for AI agents. It is read-only.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const usage = `bili 'SHARE TEXT, URL, BV OR AV ID' [options]   read one video
bili batch 'VIDEO' 'VIDEO' ...                 read 2-10 videos; JSON array, stops on error
bili search 'KEYWORD' [--limit 1-30] [--sort general|latest|plays] [--md]
bili login | status | logout                   sign in for subtitles; status is local

Output is compact JSON. Long transcripts are saved to subtitles.path. Times are seconds unless written as [h:]mm:ss.
Options:`

// failure is an error an agent can branch on by code.
type failure struct {
	Code    string `json:"code"`
	Message string `json:"error"`
	Until   string `json:"retry_after,omitempty"`
}

func (f failure) Error() string { return f.Message }

func bad(format string, a ...any) error {
	return failure{Code: "usage", Message: fmt.Sprintf(format, a...)}
}

// parse accepts flags before or after positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	fs.SetOutput(io.Discard)
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, bad("%v; see bili --help", err)
		}
		if fs.NArg() == 0 {
			return words, nil
		}
		words, args = append(words, fs.Arg(0)), fs.Args()[1:]
	}
}

func run(ctx context.Context, args []string, w io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "search":
			return searchCommand(ctx, args[1:], w)
		case "batch":
			return batchCommand(ctx, args[1:], w)
		case "login", "status", "logout":
			if len(args) > 1 {
				return bad("bili %s takes no arguments", args[0])
			}
			switch args[0] {
			case "login":
				return loginCommand(ctx, w)
			case "status":
				return statusCommand(w)
			}
			return logoutCommand(ctx, w)
		}
	}
	return readCommand(ctx, args, w)
}

func emit(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func readCommand(ctx context.Context, args []string, w io.Writer) error {
	var m media
	var at string
	fs := flag.NewFlagSet("bili", flag.ContinueOnError)
	part := fs.Int("part", 0, "part of a multi-part video (default: the part in the link, or 1)")
	lang := fs.String("lang", "", "subtitle language from subtitles.languages (default: human-made first, then AI Chinese)")
	md := fs.Bool("md", false, "Markdown instead of JSON")
	refresh := fs.Bool("refresh", false, "bypass the 10-minute cache")
	fs.StringVar(&at, "at", "", "save frames at exact times, e.g. 12:30,1:02:03 (ffmpeg)")
	fs.IntVar(&m.frames, "frames", 0, "save 1-32 evenly spaced frames (ffmpeg)")
	fs.BoolVar(&m.audio, "audio", false, "save the audio as M4A (yt-dlp, ffmpeg)")
	fs.BoolVar(&m.download, "download", false, "save the best video available without sign-in (yt-dlp, ffmpeg)")
	fs.StringVar(&m.out, "out", ".", "parent for a new media directory")
	words, err := parse(fs, args)
	if errors.Is(err, flag.ErrHelp) || len(args) == 0 {
		fmt.Fprintln(w, usage)
		fs.SetOutput(w)
		fs.PrintDefaults()
		return nil
	}
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return bad("expected one quoted video; see bili --help")
	}
	fs.Visit(func(f *flag.Flag) {
		switch {
		case f.Name == "part" && *part < 1:
			err = bad("--part must be at least 1")
		case f.Name == "frames" && (m.frames < 1 || m.frames > 32):
			err = bad("--frames must be between 1 and 32")
		case f.Name == "at":
			m.at, err = parseTimes(at)
		}
	})
	if err != nil {
		return err
	}
	if err := m.tools(); err != nil {
		return err
	}
	v, err := read(ctx, words[0], *part, *lang, *refresh)
	if err != nil {
		return err
	}
	if m.wanted() {
		if v.Files, err = m.save(ctx, v); err != nil {
			return err
		}
	}
	if *md {
		v.markdown(w)
		return nil
	}
	return emit(w, v)
}

func batchCommand(ctx context.Context, args []string, w io.Writer) error {
	if len(args) < 2 || len(args) > 10 {
		return bad("bili batch takes 2-10 videos and no options")
	}
	for _, raw := range args { // reject bad input before using the network
		if strings.HasPrefix(raw, "-") {
			return bad("bili batch takes 2-10 videos and no options")
		}
		if _, err := parseInput(raw); err != nil {
			return err
		}
	}
	rows := make([]Video, 0, len(args))
	for _, raw := range args {
		v, err := read(ctx, raw, 0, "", false)
		if err != nil {
			return err
		}
		rows = append(rows, v)
	}
	return emit(w, rows)
}

func clock(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func (v Video) markdown(w io.Writer) {
	fmt.Fprintf(w, "# %s\n\n%s · [%s](%s) · %s · %s\n", v.Title, v.Author, v.ID, v.URL, v.Date, clock(v.Duration))
	if len(v.Parts) > 1 {
		fmt.Fprintf(w, "\nPart %d of %d: %s\n", v.Part, len(v.Parts), v.PartTitle)
	}
	if v.Text != "" {
		fmt.Fprintf(w, "\n%s\n", v.Text)
	}
	for i, c := range v.Chapters {
		if i == 0 {
			fmt.Fprint(w, "\n## Chapters\n\n")
		}
		fmt.Fprintf(w, "- %s %s\n", c.At, c.Title)
	}
	fmt.Fprint(w, "\n## Subtitles\n\n")
	switch b := v.Subtitles; {
	case b.Path != "":
		fmt.Fprintf(w, "%s, %d characters: %s\n", b.Lang, b.Chars, b.Path)
	case b.Text != "":
		fmt.Fprintf(w, "%s\n\n%s\n", b.Lang, strings.ReplaceAll(b.Text, "\n", "  \n"))
	default:
		fmt.Fprintln(w, strings.TrimSpace(b.Status+" "+b.Message))
	}
	if len(v.Parts) > 1 {
		fmt.Fprintln(w)
		for _, p := range v.Parts {
			fmt.Fprintf(w, "%d. %s (%s)\n", p.Part, p.Title, clock(p.Duration))
		}
	}
	for _, f := range v.Files {
		fmt.Fprintf(w, "\n- %s %s", f.Path, strings.TrimSpace(f.At+" "+f.Quality))
	}
	if len(v.Files) > 0 {
		fmt.Fprintln(w)
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err == nil {
		return
	}
	var f failure
	if !errors.As(err, &f) {
		f = failure{Code: "failed", Message: err.Error()}
	}
	_ = emit(os.Stderr, f)
	os.Exit(1)
}

func date(unix int64) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(unix, 0).In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
}
