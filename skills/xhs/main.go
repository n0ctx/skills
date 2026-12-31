package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"
)

type options struct {
	maxMiB                                   int64
	download, audio, urls, refresh, md, live bool
	image                                    int
	frames                                   int
	out                                      string
}
type result struct {
	Note
	LiveCount  int            `json:"live_photos,omitempty"`
	LiveURLs   map[int]string `json:"live_urls,omitempty"`
	ImageCount int            `json:"images,omitempty"`
	URLs       []string       `json:"urls,omitempty"`
	Files      []File         `json:"files,omitempty"`
}

func project(n Note, files []File, urls bool) result {
	r := result{Note: n, Files: files}
	assets := n.Images
	if n.Type == "video" {
		assets = []Asset{n.Video}
	} else {
		r.ImageCount = len(assets)
		savedMotion := map[int]bool{}
		for _, f := range files {
			if f.motionIndex > 0 {
				savedMotion[f.motionIndex] = true
			}
		}
		for i, a := range assets {
			if len(a.Live) > 0 || savedMotion[i+1] {
				r.LiveCount++
				if urls && len(a.Live) > 0 {
					if r.LiveURLs == nil {
						r.LiveURLs = map[int]string{}
					}
					r.LiveURLs[i+1] = a.Live[0].URL
				}
			}
		}
	}
	if urls {
		for _, a := range assets {
			u := ""
			if len(a.Sources) > 0 {
				u = a.Sources[0].URL
			}
			r.URLs = append(r.URLs, u)
		}
	}
	return r
}
func (r result) markdown(w io.Writer) {
	if r.StaleAt != "" {
		fmt.Fprintf(w, "> Stale: cached at %s; live read unavailable.\n\n", r.StaleAt)
	}
	if r.Preview {
		fmt.Fprint(w, "> Preview only; text or media may be incomplete.\n\n")
	}
	if r.Title != "" {
		fmt.Fprintf(w, "# %s\n\n", r.Title)
	}
	if r.Author != "" {
		fmt.Fprintf(w, "%s · ", r.Author)
	}
	fmt.Fprintf(w, "[%s](https://www.xiaohongshu.com/explore/%s)", r.Type, r.ID)
	if r.Time > 0 {
		fmt.Fprint(w, " · ", time.UnixMilli(r.Time).UTC().Format("2006-01-02"))
	}
	if r.ImageCount == 1 {
		fmt.Fprint(w, " · 1 image")
	} else if r.ImageCount > 0 {
		fmt.Fprintf(w, " · %d images", r.ImageCount)
	}
	if r.LiveCount == 1 {
		fmt.Fprint(w, " · 1 Live Photo")
	} else if r.LiveCount > 0 {
		fmt.Fprintf(w, " · %d Live Photos", r.LiveCount)
	}
	fmt.Fprintf(w, "\n\n%s\n", r.Text)
	for i, u := range r.URLs {
		fmt.Fprintln(w, "\n<"+u+">")
		if live := r.LiveURLs[i+1]; live != "" {
			fmt.Fprintf(w, "\nLive %d: <%s>\n", i+1, live)
		}
	}
	for _, f := range r.Files {
		fmt.Fprintf(w, "\n- %s %s", f.Path, f.Quality)
	}
	fmt.Fprintln(w)
}

type commandStart struct{}

func publishedDuring(ctx context.Context, at time.Time) bool {
	start, ok := ctx.Value(commandStart{}).(time.Time)
	return ok && at.After(start)
}

func run(ctx context.Context, args []string, w io.Writer) error {
	ctx = context.WithValue(ctx, commandStart{}, time.Now())
	out := bufio.NewWriter(w)
	if err := dispatch(ctx, args, out); err != nil {
		return err
	}
	return out.Flush()
}

func dispatch(ctx context.Context, args []string, w io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "skill":
			return skillCommand(ctx, args[1:], w)
		case "login", "logout", "status":
			return authCommand(ctx, args, w)
		case "search":
			return searchCommand(ctx, args[1:], w)
		}
	}
	var anon bool
	var o options
	fs := flag.NewFlagSet("xhs", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&anon, "anonymous", false, "ignore any saved login; public links only")
	fs.Int64Var(&o.maxMiB, "max-mib", 2048, "maximum MiB per media file; try smaller variants above this")
	fs.BoolVar(&o.live, "live", false, "save Live Photo motion clips (combine with --download for stills)")
	fs.IntVar(&o.image, "image", 0, "save only image N (1-based); with --live selects that motion clip")
	fs.BoolVar(&o.md, "md", false, "Markdown instead of compact JSON")
	fs.BoolVar(&o.urls, "urls", false, "include preferred media URLs (not checked until download)")
	fs.BoolVar(&o.refresh, "refresh", false, "bypass 10-minute note cache")
	fs.BoolVar(&o.download, "download", false, "save all original images or best video; fall back to page media")
	fs.IntVar(&o.frames, "frames", 0, "sample 1–32 video frames (ffmpeg + ffprobe)")
	fs.BoolVar(&o.audio, "audio", false, "extract video audio to M4A (ffmpeg)")
	fs.StringVar(&o.out, "out", ".", "parent for a new media directory")
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = append(args[1:], args[0])
	}
	e := fs.Parse(args)
	if errors.Is(e, flag.ErrHelp) || len(args) == 0 {
		fmt.Fprintln(w, "xhs 'SHARE TEXT OR NOTE URL OR REF' [options]\n"+authHelp+"\n"+searchHelp+"\nxhs skill [install [--replace]]    print or install the embedded Agent Skill\nUses a saved session when available; otherwise reads anonymously. Default: JSON. No media saved unless requested.")
		fs.SetOutput(w)
		fs.PrintDefaults()
		return nil
	}
	if e != nil {
		return fmt.Errorf("%w; see xhs --help", e)
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "frames" && o.frames == 0 {
			e = errors.New("--frames must be between 1 and 32")
		}
		if f.Name == "image" && o.image < 1 {
			e = errors.New("--image must be at least 1")
		}
	})
	if e != nil {
		return e
	}
	if (o.image > 0 || o.live) && (o.audio || o.frames > 0) {
		return errors.New("--image and --live cannot be combined with --audio or --frames")
	}
	if o.maxMiB < 1 || o.maxMiB > 1<<30 {
		return errors.New("--max-mib must be between 1 and 1073741824")
	}
	if fs.NArg() != 1 || o.frames < 0 || o.frames > 32 {
		return errors.New("expected one quoted share and 1–32 frames when requested; see xhs --help")
	}
	var s *session
	release := func() {}
	if !anon {
		s, release, e = openSession(ctx, "")
		if e != nil {
			return e
		}
	}
	defer func() { release() }()
	u, e := input(fs.Arg(0))
	if refPattern.MatchString(fs.Arg(0)) {
		u, e = s.reference(fs.Arg(0))
	}
	if e != nil {
		return e
	}
	for _, bin := range []string{"ffmpeg", "ffprobe"} {
		if o.frames > 0 || o.audio && bin == "ffmpeg" {
			if _, e := exec.LookPath(bin); e != nil {
				return fmt.Errorf("install %s or omit extraction flags", bin)
			}
		}
	}
	n, cached, e := s.readNote(ctx, u, o.refresh)
	release()
	release = func() {}
	if e != nil {
		return e
	}
	var files []File
	if o.download || o.audio || o.frames > 0 || o.live || o.image != 0 {
		files, e = save(ctx, n, o)
		if e != nil && cached && n.StaleAt == "" && ctx.Err() == nil && errors.Is(e, expired) {
			if s != nil {
				next, done, err := openSession(ctx, "")
				if err != nil {
					return err
				}
				if next == nil || next.Dir != s.Dir {
					done()
					return staleRef
				}
				s = next
				release = done
			}
			// A 410 invalidates the copy used for this transfer, even if it
			// was published after the original command began.
			n, _, e = s.readNote(context.WithValue(ctx, commandStart{}, time.Now()), u, true)
			release()
			release = func() {}
			if e == nil {
				files, e = save(ctx, n, o)
			}
		}
		if e != nil {
			return e
		}
	}
	r := project(n, files, o.urls)
	if o.md {
		r.markdown(w)
		return nil
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if e := run(ctx, os.Args[1:], os.Stdout); e != nil {
		var f failure
		var r siteRestriction
		if errors.As(e, &f) && f == restricted && errors.As(e, &r) {
			json.NewEncoder(os.Stderr).Encode(r)
		} else if errors.As(e, &f) {
			json.NewEncoder(os.Stderr).Encode(f)
		} else {
			json.NewEncoder(os.Stderr).Encode(map[string]string{"error": e.Error()})
		}
		os.Exit(1)
	}
}
