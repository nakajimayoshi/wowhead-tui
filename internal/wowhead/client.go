package wowhead

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	BaseURL    = "https://www.wowhead.com"
	tooltipURL = "https://nether.wowhead.com/tooltip"
	userAgent  = "Mozilla/5.0 (compatible; wowhead-tui/1.0)"
)

type Client struct {
	http *http.Client

	mu       sync.Mutex
	entities map[string]Entity
}

func NewClient() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				const maxRedirects = 5
				if len(via) >= maxRedirects {
					return errors.New("too many redirects")
				}
				if !IsWowheadURL(req.URL.String()) {
					return fmt.Errorf("refusing redirect to %s", req.URL.Host)
				}
				return nil
			},
		},
		entities: map[string]Entity{},
	}
}

func IsWowheadURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "wowhead.com" || strings.HasSuffix(h, ".wowhead.com")
}

func isUnsafeRune(r rune) bool {
	switch {
	case r == '\n' || r == '\t':
		return false
	case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
		return true
	case (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069):
		return true
	}
	return false
}

func clean(s string) string {
	if !strings.ContainsFunc(s, isUnsafeRune) {
		return s
	}
	return strings.Map(func(r rune) rune {
		if isUnsafeRune(r) {
			return -1
		}
		return r
	}, s)
}

func (c *Client) fetch(ctx context.Context, u string) ([]byte, error) {
	if !IsWowheadURL(u) {
		return nil, fmt.Errorf("refusing to fetch non-Wowhead URL %q", clean(u))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wowhead returned %s", clean(resp.Status))
	}
	return io.ReadAll(io.LimitReader(resp.Body, 16<<20))
}

type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Post struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Posted      string `json:"posted"`
	PostedFull  string `json:"postedFull"`
	PostedShort string `json:"postedShort"`
	URL         string `json:"postUrl"`
	Preview     string `json:"preview"`
	Thumbnail   string `json:"thumbnailUrl"`
	Pinned      bool   `json:"pinned"`
	Tags        []Tag  `json:"tags"`
	TypeID      int    `json:"typeId"`
	TypeName    string `json:"typeName"`
}

type NewsPage struct {
	Page       int    `json:"-"`
	TotalPages int    `json:"totalPages"`
	Posts      []Post `json:"newsPosts"`
}

func NewsURL(types []int, page int) string {
	var q []string
	if len(types) > 0 {
		ids := make([]string, len(types))
		for i, t := range types {
			ids[i] = strconv.Itoa(t)
		}
		q = append(q, "type="+strings.Join(ids, ","))
	}
	if page > 1 {
		q = append(q, "page="+strconv.Itoa(page))
	}
	u := BaseURL + "/news"
	if len(q) > 0 {
		u += "?" + strings.Join(q, "&")
	}
	return u
}

func (c *Client) News(ctx context.Context, types []int, page int) (*NewsPage, error) {
	body, err := c.fetch(ctx, NewsURL(types, page))
	if err != nil {
		return nil, err
	}
	raw, ok := jsonScript(string(body), "data.news.newsData")
	if !ok {
		return nil, errors.New("couldn't find news data on the page (Wowhead's layout may have changed)")
	}
	var np NewsPage
	if err := json.Unmarshal([]byte(raw), &np); err != nil {
		return nil, fmt.Errorf("decoding news data: %w", err)
	}
	np.Page = page
	for i := range np.Posts {
		p := &np.Posts[i]
		if strings.HasPrefix(p.URL, "/") {
			p.URL = BaseURL + p.URL
		}
		p.Title = clean(html.UnescapeString(p.Title))
		p.Preview = clean(html.UnescapeString(strings.TrimSpace(p.Preview)))
		p.Author = clean(p.Author)
		p.Posted = clean(p.Posted)
		p.TypeName = clean(p.TypeName)
		for j := range p.Tags {
			p.Tags[j].Name = clean(html.UnescapeString(p.Tags[j].Name))
		}
	}
	return &np, nil
}

func jsonScript(h, id string) (string, bool) {
	marker := `<script type="application/json" id="` + id + `">`
	i := strings.Index(h, marker)
	if i < 0 {
		return "", false
	}
	rest := h[i+len(marker):]
	j := strings.Index(rest, "</script>")
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}

type Comment struct {
	ID      int
	User    string
	Body    string
	Date    time.Time
	Rating  int
	Deleted bool
	Sticky  bool
	Replies []Comment
}

type Article struct {
	Markup string

	Comments []Comment

	TotalComments int
}

func (a *Article) CommentCount() int { return max(a.TotalComments, len(a.Comments)) }

var reCommentLabel = regexp.MustCompile(`data-show-label="Show ([\d,]+) Comments?"`)

func (c *Client) Article(ctx context.Context, postURL string) (*Article, error) {
	body, err := c.fetch(ctx, postURL)
	if err != nil {
		return nil, err
	}
	h := string(body)
	a := &Article{}
	start := strings.Index(h, "news-post-content")
	if start < 0 {
		start = 0
	}
	if m, ok := printHTMLArg(h[start:]); ok {
		a.Markup = m
	} else if fb, ok := noscriptText(h[start:]); ok {
		a.Markup = fb
	} else {
		return nil, errors.New("couldn't find the article body (Wowhead's layout may have changed)")
	}
	a.Markup = clean(a.Markup)
	a.Comments = parseComments(h)
	if m := reCommentLabel.FindStringSubmatch(h); m != nil {
		a.TotalComments, _ = strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	}
	return a, nil
}

func printHTMLArg(h string) (string, bool) {
	const call = "WH.markup.printHtml("
	i := strings.Index(h, call)
	if i < 0 {
		return "", false
	}
	rest := strings.TrimLeft(h[i+len(call):], " \t\r\n")
	if rest == "" || (rest[0] != '"' && rest[0] != '\'') {
		return "", false
	}
	return unquoteJS(rest)
}

func unquoteJS(s string) (string, bool) {
	q := s[0]
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == q:
			return b.String(), true
		case ch == '\\':
			i++
			if i >= len(s) {
				return "", false
			}
			switch e := s[i]; e {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b', 'f', 'v', '\n':
			case 'u':
				if i+4 < len(s) {
					if v, err := strconv.ParseUint(s[i+1:i+5], 16, 32); err == nil {
						i += 4
						r := rune(v)
						if utf16.IsSurrogate(r) && i+6 < len(s) && s[i+1] == '\\' && s[i+2] == 'u' {
							if v2, err := strconv.ParseUint(s[i+3:i+7], 16, 32); err == nil {
								r = utf16.DecodeRune(r, rune(v2))
								i += 6
							}
						}
						b.WriteRune(r)
						continue
					}
				}
				b.WriteByte('u')
			case 'x':
				if i+2 < len(s) {
					if v, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
						b.WriteRune(rune(v))
						i += 2
						continue
					}
				}
				b.WriteByte('x')
			default:
				b.WriteByte(e)
			}
		default:
			b.WriteByte(ch)
		}
	}
	return "", false
}

var (
	reBr      = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>|</li>`)
	reHTMLTag = regexp.MustCompile(`<[^>]+>`)
)

func noscriptText(h string) (string, bool) {
	i := strings.Index(h, "<noscript>")
	if i < 0 {
		return "", false
	}
	rest := h[i+len("<noscript>"):]
	j := strings.Index(rest, "</noscript>")
	if j < 0 {
		return "", false
	}
	s := reBr.ReplaceAllString(rest[:j], "\n")
	s = reHTMLTag.ReplaceAllString(s, "")
	return html.UnescapeString(s), true
}

type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	switch s {
	case "true":
		*f = 1
	case "false", "null", "":
		*f = 0
	default:
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil
		}
		*f = flexInt(n)
	}
	return nil
}

type rawComment struct {
	ID           flexInt      `json:"id"`
	User         string       `json:"user"`
	Username     string       `json:"username"`
	Body         string       `json:"body"`
	Date         string       `json:"date"`
	CreationDate string       `json:"creationdate"`
	Rating       flexInt      `json:"rating"`
	Deleted      flexInt      `json:"deleted"`
	Sticky       flexInt      `json:"sticky"`
	Replies      []rawComment `json:"replies"`
}

func (r rawComment) toComment() Comment {
	c := Comment{
		ID:      int(r.ID),
		User:    clean(r.User),
		Body:    clean(r.Body),
		Rating:  int(r.Rating),
		Deleted: r.Deleted != 0,
		Sticky:  r.Sticky != 0,
	}
	if c.User == "" {
		c.User = clean(r.Username)
	}
	d := r.Date
	if d == "" {
		d = r.CreationDate
	}
	c.Date, _ = time.Parse(time.RFC3339, d)
	for _, rr := range r.Replies {
		c.Replies = append(c.Replies, rr.toComment())
	}
	return c
}

var reComments = regexp.MustCompile(`lv_newsComments\s*=\s*\[`)

func parseComments(h string) []Comment {
	loc := reComments.FindStringIndex(h)
	if loc == nil {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(h[loc[1]-1:]))
	var raw []rawComment
	if err := dec.Decode(&raw); err != nil {
		return nil
	}
	out := make([]Comment, 0, len(raw))
	for _, r := range raw {
		out = append(out, r.toComment())
	}
	return out
}

type Entity struct {
	Name    string
	Quality int
}

func (c *Client) Entities(ctx context.Context, keys []string) map[string]Entity {
	out := map[string]Entity{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, k := range keys {
		c.mu.Lock()
		e, ok := c.entities[k]
		c.mu.Unlock()
		if ok {
			out[k] = e
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			e, err := c.tooltip(ctx, k)
			if err != nil {
				return
			}
			c.mu.Lock()
			c.entities[k] = e
			c.mu.Unlock()
			mu.Lock()
			out[k] = e
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

func (c *Client) tooltip(ctx context.Context, key string) (Entity, error) {
	body, err := c.fetch(ctx, tooltipURL+"/"+key)
	if err != nil {
		return Entity{}, err
	}
	var r struct {
		Name    string `json:"name"`
		Quality *int   `json:"quality"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return Entity{}, err
	}
	if r.Error != "" || r.Name == "" {
		return Entity{}, fmt.Errorf("tooltip %s: %s", key, r.Error)
	}
	q := -1
	if r.Quality != nil {
		q = *r.Quality
	}
	return Entity{Name: clean(html.UnescapeString(r.Name)), Quality: q}, nil
}
