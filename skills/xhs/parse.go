package main

import (
	"bytes"
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// A note is also the cache record. Keep ordered alternatives out of the CLI projection.
type Note struct {
	StaleAt  string         `json:"stale_at,omitempty"`
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Title    string         `json:"title,omitempty"`
	Text     string         `json:"text"`
	Author   string         `json:"author,omitempty"`
	AuthorID string         `json:"author_id,omitempty"`
	Time     int64          `json:"published_ms,omitempty"`
	Tags     []string       `json:"tags,omitempty"`
	Counts   map[string]any `json:"counts,omitempty"`
	Preview  bool           `json:"preview,omitempty"`
	Images   []Asset        `json:"-"`
	Video    Asset          `json:"-"`
}

func (n Note) hasMedia() bool {
	if n.Type == "video" {
		return len(n.Video.Sources) > 0
	}
	for _, a := range n.Images {
		if len(a.Sources) == 0 {
			return false
		}
	}
	return len(n.Images) > 0
}

type Asset struct {
	Sources       []Source
	Width, Height int
	Live          []Source
}
type Source struct {
	URL     string
	Quality string
}

func (a *Asset) add(raw, q string) {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if rest, ok := strings.CutPrefix(raw, "http://"); ok {
		raw = "https://" + rest
	}
	u, err := url.Parse(raw)
	if err != nil || !allowed(u, true) || strings.HasSuffix(strings.ToLower(u.Path), ".m3u8") {
		return
	}
	for _, s := range a.Sources {
		if s.URL == raw {
			return
		}
	}
	a.Sources = append(a.Sources, Source{raw, q})
}

type imageData struct {
	Width, Height                            int
	FileID, TraceID, URL, URLDefault, URLPre string
	Stream                                   map[string][]rendition
	InfoList                                 []struct{ URL string }
}
type rendition struct {
	Width, Height, VideoBitrate, AvgBitrate, Size int64
	MasterURL                                     string
	BackupURLs                                    []string
}
type rawNote struct {
	NoteID, Type, Title, Desc string
	Time                      int64
	User                      struct{ Nickname, UserID string }
	TagList                   []struct{ Name string }
	InteractInfo              map[string]any
	ImageList                 []imageData
	Video                     struct {
		Consumer struct{ OriginVideoKey string }
		Media    struct{ Stream map[string][]rendition }
	}
}

var keyPattern = regexp.MustCompile(`^(?:[\w-]+/)*[\w.-]{8,}$`)
var signedPath = regexp.MustCompile(`^/\d{8,14}/[a-fA-F0-9]{32}/(.+)$`)

func picture(im imageData) Asset {
	a := Asset{Width: im.Width, Height: im.Height}
	urls := []string{im.URLDefault, im.URL}
	for _, v := range im.InfoList {
		urls = append(urls, v.URL)
	}
	urls = append(urls, im.URLPre)
	key := im.FileID
	if key == "" {
		key = im.TraceID
	}
	a.Live = streams(Asset{}, im.Stream).Sources
	for _, v := range urls {
		if u, e := url.Parse(v); e == nil {
			if m := signedPath.FindStringSubmatch(u.Path); m != nil {
				k, _, _ := strings.Cut(m[1], "!")
				if keyPattern.MatchString(k) {
					key = k
					break
				}
			}
		}
	}
	if keyPattern.MatchString(key) {
		for _, host := range []string{"sns-img-bd.xhscdn.com", "ci.xiaohongshu.com"} {
			a.add("https://"+host+"/"+key, "original")
		}
	}
	for _, v := range urls {
		a.add(v, "page")
	}
	return a
}
func movie(r rawNote) Asset {
	var a Asset
	if k := r.Video.Consumer.OriginVideoKey; keyPattern.MatchString(k) {
		a.add("https://sns-video-bd.xhscdn.com/"+k, "original")
	}
	return streams(a, r.Video.Media.Stream)
}
func streams(a Asset, groups map[string][]rendition) Asset {
	var variants []rendition
	for _, vs := range groups {
		variants = append(variants, vs...)
	}
	sort.Slice(variants, func(i, j int) bool {
		x, y := variants[i], variants[j]
		for _, pair := range [][2]int64{{x.Width * x.Height, y.Width * y.Height}, {max(x.VideoBitrate, x.AvgBitrate), max(y.VideoBitrate, y.AvgBitrate)}, {x.Size, y.Size}} {
			if pair[0] != pair[1] {
				return pair[0] > pair[1]
			}
		}
		return x.MasterURL < y.MasterURL
	})
	for _, v := range variants {
		a.add(v.MasterURL, "stream")
		for _, u := range v.BackupURLs {
			a.add(u, "stream")
		}
	}
	return a
}
func (r rawNote) normalize(id string) Note {
	n := Note{ID: id, Type: "image", Title: r.Title, Text: r.Desc, Time: r.Time, Author: r.User.Nickname, AuthorID: r.User.UserID, Counts: map[string]any{}}
	for _, t := range r.TagList {
		if t.Name != "" {
			n.Tags = append(n.Tags, t.Name)
		}
	}
	// Prefer shareCount when both spellings are present.
	for _, field := range [][2]string{{"likedCount", "likes"}, {"collectedCount", "saves"}, {"commentCount", "comments"}, {"sharedCount", "shares"}, {"shareCount", "shares"}} {
		if x := r.InteractInfo[field[0]]; x != nil && x != "" {
			n.Counts[field[1]] = x
		}
	}
	for _, im := range r.ImageList {
		n.Images = append(n.Images, picture(im))
	}
	n.Video = movie(r)
	if r.Type == "video" || len(n.Video.Sources) > 0 {
		n.Type = "video"
	}
	return n
}

var stateStart = regexp.MustCompile(`window\.(?:__INITIAL_STATE__|__SETUP_SERVER_STATE__)\s*=\s*`)
var jsTokens = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|\bundefined\b|new (?:Map|Set)\(\[(?:[^"()]|"(?:[^"\\]|\\.)*")*\]\)`)

func (r rawNote) matches(id string) bool {
	return r.NoteID == id && (r.Title != "" || r.Desc != "" || len(r.ImageList) > 0 || len(movie(r).Sources) > 0)
}

// Keep numeric display counts exact (including values beyond float64).
func decodeCounts(data []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if len(bytes.TrimSpace(data[d.InputOffset():])) != 0 {
		return formatFailure
	}
	return nil
}

func decodeState(s, id string) (rawNote, bool) {
	var state struct {
		NoteData struct {
			Data struct{ NoteData, Note json.RawMessage }
		}
		Note struct {
			NoteDetailMap map[string]json.RawMessage
		}
		Setup struct{ NoteData json.RawMessage } `json:"LAUNCHER_SSR_STORE_PAGE_DATA"`
	}
	if !json.Valid([]byte(s)) {
		s = jsTokens.ReplaceAllStringFunc(s, func(v string) string {
			if v[0] == '"' {
				return v
			}
			return "null"
		})
	}
	// Decode only the first value: the script may append another assignment.
	if json.NewDecoder(strings.NewReader(s)).Decode(&state) != nil {
		return rawNote{}, false
	}
	// A malformed recommendation must not invalidate the requested note.
	for _, data := range []json.RawMessage{state.NoteData.Data.NoteData, state.NoteData.Data.Note, state.Setup.NoteData} {
		var r rawNote
		if len(data) > 0 && decodeCounts(data, &r) == nil && r.matches(id) {
			return r, true
		}
	}
	cards := state.Note.NoteDetailMap
	decodeCard := func(key string) (rawNote, bool) {
		var v struct{ Note rawNote }
		if decodeCounts(cards[key], &v) != nil {
			return rawNote{}, false
		}
		if v.Note.NoteID == "" && key == id {
			v.Note.NoteID = id
		}
		return v.Note, v.Note.matches(id)
	}
	if r, ok := decodeCard(id); ok {
		return r, true
	}
	for key := range cards {
		if key != id {
			if r, ok := decodeCard(key); ok {
				return r, true
			}
		}
	}
	return rawNote{}, false
}

var metaTag = regexp.MustCompile(`(?i)<meta\s+[^>]+>`)
var attr = regexp.MustCompile(`(?i)(property|name|content)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

func parsePage(page, id string) Note {
	n := Note{ID: id, Preview: true, Type: "image"}
	for _, loc := range stateStart.FindAllStringIndex(page, 4) {
		s, _, _ := strings.Cut(page[loc[1]:], "</script>")
		if r, ok := decodeState(strings.TrimSuffix(strings.TrimSpace(s), ";"), id); ok {
			n = r.normalize(id)
			break
		}
	}
	head, _, _ := strings.Cut(page, "</head>")
	var pictures []Asset
	for _, tag := range metaTag.FindAllString(head, 300) {
		var key, value string
		for _, m := range attr.FindAllStringSubmatch(tag, -1) {
			if strings.EqualFold(m[1], "content") {
				value = m[2] + m[3]
			} else {
				key = m[2] + m[3]
			}
		}
		switch key {
		case "og:image", "og:video", "og:video:url":
			value = unescapeURL(value)
		default:
			value = html.UnescapeString(value)
		}
		switch key {
		case "og:title":
			if n.Title == "" {
				n.Title = strings.TrimSuffix(value, " - 小红书")
			}
		case "og:description", "description":
			if n.Preview && n.Text == "" {
				n.Text = value
			}
		case "og:image":
			if len(n.Images) == 0 {
				a := picture(imageData{URL: value})
				if len(a.Sources) > 0 {
					pictures = append(pictures, a)
				}
			}
		case "og:video", "og:video:url":
			n.Video.add(value, "page")
		}
	}
	if len(n.Images) == 0 {
		n.Images = pictures
	}
	if len(n.Video.Sources) > 0 {
		n.Type = "video"
	}
	if n.Preview && ((n.Title == "" && n.Text == "") || (len(n.Images) == 0 && len(n.Video.Sources) == 0)) {
		return Note{}
	}
	return n
}
