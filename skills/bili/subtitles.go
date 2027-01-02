package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// inlineLimit keeps long transcripts out of an agent's context (in characters).
const inlineLimit = 6000

// Subtitles always states why text is absent. Only "none" means that the
// site lists no subtitles for this part.
type Subtitles struct {
	Status    string   `json:"status"` // ok, none, login_required, unavailable
	Message   string   `json:"message,omitempty"`
	Lang      string   `json:"lang,omitempty"`
	AI        bool     `json:"ai,omitempty"`
	Languages []string `json:"languages,omitempty"`
	Chars     int      `json:"chars,omitempty"`
	Text      string   `json:"text,omitempty"`
	Path      string   `json:"path,omitempty"`
}

type Chapter struct {
	At    string `json:"at"`
	Title string `json:"title"`
}

type track struct {
	Lang string `json:"lan"`
	URL  string `json:"subtitle_url"`
}

type playerReply struct {
	Code int `json:"code"`
	Data struct {
		Aid       int64 `json:"aid"`
		Cid       int64 `json:"cid"`
		NeedLogin bool  `json:"need_login_subtitle"`
		Subtitle  *struct {
			Tracks []track `json:"subtitles"`
		} `json:"subtitle"`
		Chapters []struct {
			From  float64 `json:"from"`
			Title string  `json:"content"`
		} `json:"view_points"`
	} `json:"data"`
}

type cue struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
	Text string  `json:"content"`
}

func (t track) ai() bool { return strings.HasPrefix(t.Lang, "ai-") }

// pick prefers Chinese made by people, then other human tracks, then AI Chinese.
func pick(tracks []track, lang string) (track, bool) {
	rank := func(t track) int {
		zh := strings.Contains(t.Lang, "zh")
		switch {
		case !t.ai() && zh:
			return 0
		case !t.ai():
			return 1
		case zh:
			return 2
		}
		return 3
	}
	best, ok := track{}, false
	for _, t := range tracks {
		if lang != "" {
			if t.Lang == lang {
				return t, true
			}
		} else if !ok || rank(t) < rank(best) {
			best, ok = t, true
		}
	}
	return best, ok
}

// transcript joins short cues into timed lines of roughly 15 seconds.
func transcript(cues []cue) string {
	var b strings.Builder
	start := -1.0
	for _, c := range cues {
		text := strings.Join(strings.Fields(c.Text), " ")
		if text == "" {
			continue
		}
		if start < 0 || c.From-start >= 15 {
			if start >= 0 {
				b.WriteByte('\n')
			}
			start = c.From
			fmt.Fprintf(&b, "[%s]", clock(int(c.From)))
		}
		b.WriteString(" " + text)
	}
	return b.String()
}

// retryable excludes refusals and other failures that bili has named.
func retryable(ctx context.Context, err error) bool {
	var f failure
	return err != nil && ctx.Err() == nil && !errors.As(err, &f)
}

var errUnread = errors.New("subtitle file could not be read")

func unavailable(message string) Subtitles { return Subtitles{Status: "unavailable", Message: message} }

// body checks that a transcript can belong to this part before using it.
func body(raw string, duration int) (string, error) {
	var v struct {
		Body []cue `json:"body"`
	}
	if json.Unmarshal([]byte(raw), &v) != nil || len(v.Body) == 0 {
		return "", errUnread
	}
	if last := v.Body[len(v.Body)-1].To; last > float64(duration)+5 {
		return "", errors.New("subtitles run past the end of the video, so they may belong to another one")
	}
	text := transcript(v.Body)
	if text == "" {
		return "", errors.New("the subtitle track exists but is blank; the words may be shown in the picture or only spoken")
	}
	return text, nil
}

const stateJS = `(()=>{const v=window.__INITIAL_STATE__?.videoData;if(!v)return null;return {aid:v.aid,bvid:v.bvid,cid:v.pages?.[%d]?.cid||0}})()`
const fetchJS = `fetch(%q).then(async r=>({status:r.status,text:await r.text()})).catch(()=>({status:0,text:''}))`

type subtitleRecord struct {
	Subtitles Subtitles
	Chapters  []Chapter
}

// addSubtitles fills in subtitles and chapters. Only a refusal is an error:
// other failures leave the rest of the result usable.
func (s *store) addSubtitles(ctx context.Context, v *Video, lang string, refresh bool) error {
	sess, err := openSession()
	if err != nil {
		return err
	}
	if !sess.SignedIn {
		v.Subtitles = Subtitles{Status: "login_required", Message: "ask the user to run bili login"}
		return nil
	}
	key := fmt.Sprintf("subs-%s-%d-%s", v.ID, v.Part, lang)
	var r subtitleRecord
	if refresh || !s.load(key, &r) {
		if r, err = s.loadSubtitles(ctx, sess, v, lang); err != nil {
			return err
		}
		if r.Subtitles.Status == "ok" || r.Subtitles.Status == "none" {
			s.save(key, r)
		}
	}
	v.Subtitles, v.Chapters = r.Subtitles, r.Chapters
	return v.Subtitles.spill(s, v)
}

func (s *store) loadSubtitles(ctx context.Context, sess *session, v *Video, lang string) (r subtitleRecord, err error) {
	// Loads occasionally drop. Try twice, but never repeat a refusal.
	for range 2 {
		err = s.admit(ctx, func() error {
			return openTab(ctx, sess.profile(), false, 40*time.Second, func(t *tab) (err error) {
				r, err = readSubtitles(t, sess, v, lang)
				return err
			})
		})
		if !retryable(ctx, err) {
			break
		}
	}
	if retryable(ctx, err) {
		r.Subtitles, err = unavailable("page did not deliver subtitles: "+err.Error()), nil
	}
	var f failure
	if errors.As(err, &f) && (f.Code == noChrome.Code || f.Code == keychainLocked.Code) {
		r.Subtitles, err = unavailable(f.Message), nil
	}
	return r, err
}

func readSubtitles(t *tab, sess *session, v *Video, lang string) (r subtitleRecord, err error) {
	if err = t.open(fmt.Sprintf("https://www.bilibili.com/video/%s/?p=%d", v.ID, v.Part)); err != nil {
		return r, err
	}
	yes, err := t.signedIn(10 * time.Second)
	if err != nil {
		return r, err
	}
	if err = sess.record(yes); err != nil {
		return r, err
	}
	if !yes {
		r.Subtitles = Subtitles{Status: "login_required", Message: "sign-in has expired; ask the user to run bili login"}
		return r, nil
	}
	var page *struct {
		Aid  int64  `json:"aid"`
		Cid  int64  `json:"cid"`
		Bvid string `json:"bvid"`
	}
	if err = t.eval(fmt.Sprintf(stateJS, v.Part-1), &page); err != nil {
		return r, err
	}
	if page == nil || page.Bvid != v.ID || page.Cid == 0 {
		r.Subtitles = unavailable("page describes a different video")
		return r, nil
	}
	var p playerReply
	err = t.await("player", 10*time.Second, func(b []byte) bool {
		p = playerReply{}
		return json.Unmarshal(b, &p) == nil && (riskCode(p.Code) || p.Code == 0 && p.Data.Aid == page.Aid && p.Data.Cid == page.Cid)
	})
	if err != nil {
		return r, err
	}
	if riskCode(p.Code) {
		return r, refusal(fmt.Sprintf("code %d", p.Code))
	}
	for _, c := range p.Data.Chapters {
		r.Chapters = append(r.Chapters, Chapter{clock(int(c.From)), c.Title})
	}
	if p.Data.Subtitle == nil || p.Data.Subtitle.Tracks == nil {
		r.Subtitles = unavailable("unrecognized subtitle list; Bilibili may have changed its format")
		return r, nil
	}
	tracks := p.Data.Subtitle.Tracks
	if len(tracks) == 0 {
		if r.Subtitles.Status = "none"; p.Data.NeedLogin {
			r.Subtitles = Subtitles{Status: "login_required", Message: "sign-in was not accepted for subtitles; ask the user to run bili login"}
		}
		return r, nil
	}
	var langs []string
	for _, t := range tracks {
		langs = append(langs, t.Lang)
	}
	chosen, ok := pick(tracks, lang)
	if !ok {
		r.Subtitles = unavailable("no subtitles in " + lang)
		r.Subtitles.Languages = langs
		return r, nil
	}
	link, e := url.Parse(chosen.URL)
	if e != nil || !strings.HasSuffix(link.Host, ".hdslb.com") ||
		chosen.ai() && !strings.Contains(link.Path, fmt.Sprintf("%d%d", page.Aid, page.Cid)) {
		r.Subtitles = unavailable("subtitle address does not match this video")
		return r, nil
	}
	link.Scheme = "https"
	var file struct {
		Status int    `json:"status"`
		Text   string `json:"text"`
	}
	if err = t.eval(fmt.Sprintf(fetchJS, link), &file); err != nil {
		return r, err
	}
	switch file.Status {
	case 403, 412, 429:
		return r, refusal(fmt.Sprintf("HTTP %d", file.Status))
	}
	text, e := body(file.Text, v.Duration)
	if e == errUnread {
		return r, e
	}
	if e != nil {
		r.Subtitles = unavailable(e.Error())
		return r, nil
	}
	r.Subtitles = Subtitles{Status: "ok", Lang: chosen.Lang, AI: chosen.ai(), Languages: langs, Chars: utf8.RuneCountInString(text), Text: text}
	return r, nil
}

// spill moves a long transcript into a file that is kept for a day.
func (b *Subtitles) spill(s *store, v *Video) error {
	if b.Chars <= inlineLimit {
		return nil
	}
	dir := filepath.Join(s.dir, "transcripts")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	for _, p := range old {
		if st, err := os.Stat(p); err == nil && time.Since(st.ModTime()) > 24*time.Hour {
			_ = os.Remove(p)
		}
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-p%d-%s.txt", v.ID, v.Part, b.Lang))
	if err := os.WriteFile(path, []byte(b.Text+"\n"), 0600); err != nil {
		return err
	}
	b.Text, b.Path = "", path
	return nil
}
