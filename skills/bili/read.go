package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type Part struct {
	Part     int    `json:"part"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
}

// Video describes one part of a video. Duration belongs to that part.
type Video struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Date      string    `json:"date"`
	Text      string    `json:"text,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Part      int       `json:"part"`
	PartTitle string    `json:"part_title,omitempty"`
	Duration  int       `json:"duration"`
	Parts     []Part    `json:"parts,omitempty"`
	Paid      bool      `json:"paid,omitempty"`
	Chapters  []Chapter `json:"chapters,omitempty"`
	Subtitles Subtitles `json:"subtitles"`
	Files     []File    `json:"files,omitempty"`
}

var (
	idPattern = regexp.MustCompile(`(?:^|[^0-9A-Za-z])(BV1[0-9A-Za-z]{9}|av[1-9][0-9]{0,18})(?:$|[^0-9A-Za-z])`)
	linkToken = regexp.MustCompile(`(?:https?://)?(?:(?:www\.|m\.)?bilibili\.com|b23\.tv|bili2233\.cn)/[A-Za-z0-9_./?=%&+~:;,@-]+`)
	shortPath = regexp.MustCompile(`^/[A-Za-z0-9]+/?$`)
)

type target struct {
	id    string
	part  int
	short string
}

// parseInput takes the first supported link, otherwise a bare ID.
func parseInput(raw string) (target, error) {
	invalid := bad("expected a bilibili.com/video or b23.tv link, or a BV or av ID")
	found := linkToken.FindString(raw)
	if found == "" {
		if m := idPattern.FindStringSubmatch(raw); m != nil {
			return target{id: m[1]}, nil
		}
		return target{}, invalid
	}
	if !strings.Contains(found, "://") {
		found = "https://" + found
	}
	u, err := url.Parse(found)
	if err != nil {
		return target{}, invalid
	}
	if !strings.HasSuffix(u.Host, "bilibili.com") {
		if idPattern.MatchString(u.Path) {
			return target{id: idPattern.FindStringSubmatch(u.Path)[1]}, nil
		}
		if !shortPath.MatchString(u.Path) {
			return target{}, invalid
		}
		return target{short: "https://" + u.Host + u.Path}, nil
	}
	m := idPattern.FindStringSubmatch(u.Path)
	if m == nil || !strings.HasPrefix(u.Path, "/video/") {
		return target{}, failure{Code: "unsupported", Message: "only ordinary videos are supported, not series, courses, live rooms or posts"}
	}
	t := target{id: m[1]}
	if p, err := strconv.Atoi(u.Query().Get("p")); err == nil && p > 0 {
		t.part = p
	}
	return t, nil
}

type pageState struct {
	Error struct {
		Code     int `json:"code"`
		TrueCode int `json:"trueCode"`
	} `json:"error"`
	Tags []struct {
		Name string `json:"tag_name"`
	} `json:"tags"`
	Video struct {
		ID    string `json:"bvid"`
		Aid   int64  `json:"aid"`
		Title string `json:"title"`
		Date  int64  `json:"pubdate"`
		Text  string `json:"desc"`
		Owner struct {
			Name string `json:"name"`
		} `json:"owner"`
		Stat struct {
			View int64 `json:"view"`
			Like int64 `json:"like"`
		} `json:"stat"`
		Pages []struct {
			Page     int    `json:"page"`
			Title    string `json:"part"`
			Duration int    `json:"duration"`
		} `json:"pages"`
		Rights struct {
			Pay    int `json:"pay"`
			UGCPay int `json:"ugc_pay"`
			Arc    int `json:"arc_pay"`
		} `json:"rights"`
		Charging bool `json:"is_upower_exclusive"`
		Season   bool `json:"is_chargeable_season"`
	} `json:"videoData"`
}

var changed = failure{Code: "format_changed", Message: "unrecognized page; Bilibili may have changed its format"}

func parseVideo(page, want string) (Video, error) {
	const mark = "window.__INITIAL_STATE__="
	i := strings.Index(page, mark)
	if i < 0 {
		return Video{}, changed
	}
	var s pageState
	if json.NewDecoder(strings.NewReader(page[i+len(mark):])).Decode(&s) != nil {
		return Video{}, changed
	}
	d := s.Video
	if d.ID == "" {
		if s.Error.Code != 0 || s.Error.TrueCode != 0 {
			return Video{}, failure{Code: "unavailable", Message: "video is deleted, private or not visible without sign-in"}
		}
		return Video{}, changed
	}
	if want != d.ID && want != fmt.Sprintf("av%d", d.Aid) {
		return Video{}, failure{Code: "wrong_video", Message: "page describes a different video"}
	}
	if len(d.Pages) == 0 {
		return Video{}, changed
	}
	v := Video{ID: d.ID, Title: d.Title, Author: d.Owner.Name, Date: date(d.Date), Text: strings.TrimSpace(d.Text),
		Views: d.Stat.View, Likes: d.Stat.Like,
		Paid: d.Charging || d.Season || d.Rights.Pay+d.Rights.UGCPay+d.Rights.Arc > 0}
	if v.Text == "-" {
		v.Text = ""
	}
	for _, t := range s.Tags {
		v.Tags = append(v.Tags, t.Name)
	}
	for _, p := range d.Pages {
		v.Parts = append(v.Parts, Part{p.Page, p.Title, p.Duration})
	}
	return v, nil
}

// choose selects a part and drops the list when there is only one.
func (v Video) choose(part int) (Video, error) {
	if part == 0 {
		part = 1
	}
	if part > len(v.Parts) {
		return v, bad("video has %d part(s), not %d", len(v.Parts), part)
	}
	p := v.Parts[part-1]
	v.Part, v.Duration = p.Part, p.Duration
	v.URL = "https://www.bilibili.com/video/" + v.ID + "/"
	if len(v.Parts) == 1 {
		v.Parts = nil
		return v, nil
	}
	v.PartTitle = p.Title
	v.URL += "?p=" + strconv.Itoa(p.Part)
	return v, nil
}

func read(ctx context.Context, raw string, part int, lang string, refresh bool) (Video, error) {
	t, err := parseInput(raw)
	if err != nil {
		return Video{}, err
	}
	s, err := openStore()
	if err != nil {
		return Video{}, err
	}
	if t.short != "" {
		to, err := s.location(ctx, t.short)
		if err != nil {
			return Video{}, err
		}
		if t, err = parseInput(to); err != nil {
			return Video{}, err
		}
		if t.short != "" {
			return Video{}, changed
		}
	}
	fromLink := part == 0
	if fromLink {
		part = t.part
	}
	var v Video
	if refresh || !s.load(t.id, &v) {
		page, err := s.get(ctx, "https://www.bilibili.com/video/"+t.id+"/")
		if err != nil {
			return Video{}, err
		}
		if v, err = parseVideo(page, t.id); err != nil {
			return Video{}, err
		}
		s.save(t.id, v)
	}
	if fromLink && len(v.Parts) == 1 {
		part = 1 // shared links can carry a stray p; the site ignores it too
	}
	if v, err = v.choose(part); err != nil {
		return Video{}, err
	}
	return v, s.addSubtitles(ctx, &v, lang, refresh)
}
