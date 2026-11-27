package ui

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"wowhead-tui/internal/markup"
	"wowhead-tui/internal/wowhead"
)

type view int

const (
	viewList view = iota
	viewArticle
	viewComments
)

type preset struct {
	name  string
	types []int
}

var presets = []preset{
	{"all", nil},
	{"wow", []int{20, 1, 2, 3, 24, 8, 23, 10, 17, 21, 22}},
	{"retail", []int{1, 2, 3}},
	{"classic", []int{24, 8, 23, 10, 17, 21, 22}},
	{"forever", []int{24}},
	{"diablo", []int{6, 14, 15, 16}},
	{"overwatch", []int{7}},
	{"hearthstone", []int{11}},
	{"other", []int{9, 12, 13, 18, 4, 5}},
}

func PresetNames() []string {
	out := make([]string, len(presets))
	for i, p := range presets {
		out[i] = p.name
	}
	return out
}

func presetTypes(i int) []int {
	if presets[i].types == nil {
		return wowhead.AllTypeIDs()
	}
	return presets[i].types
}

func typesKey(types []int) string {
	s := slices.Clone(types)
	sort.Ints(s)
	parts := make([]string, len(s))
	for i, t := range s {
		parts[i] = strconv.Itoa(t)
	}
	return strings.Join(parts, ",")
}

func matchPreset(types []int) int {
	k := typesKey(types)
	for i := range presets {
		if typesKey(presetTypes(i)) == k {
			return i
		}
	}
	return -1
}

type pageCache struct {
	posts []wowhead.Post
	total int
	at    time.Time
}

type articleState struct {
	post    wowhead.Post
	data    *wowhead.Article
	loading bool
	err     error
	refs    []string
	sort    int
	scroll  map[view]int
	anchors []anchor
	sel     int
}

var sortNames = []string{"top", "newest", "oldest"}

type Model struct {
	client *wowhead.Client
	width  int
	height int
	view   view

	posts       []wowhead.Post
	filtered    []int
	cursor      int
	offset      int
	page        int
	totalPages  int
	preset      int
	types       []int
	listKey     string
	tagSel      map[int]bool
	cache       map[string]pageCache
	reqID       int
	loading     bool
	loadingPage int
	rowMap      []int

	searching bool
	search    textinput.Model
	query     string

	art       *articleState
	articles  map[int]*wowhead.Article
	vp        viewport.Model
	entities  map[string]markup.Entity
	attempted map[string]bool

	articleOrder []int
	fetching     map[int]bool
	sem          chan struct{}
	gen          *atomic.Int64

	picker      *picker
	showHelp    bool
	showOptions bool
	optCur      int
	opts        Options

	spinner   spinner.Model
	status    string
	statusErr bool
}

func New(c *wowhead.Client, game string) *Model {
	sp := spinner.New(
		spinner.WithSpinner(spinner.MiniDot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(accent)),
	)
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "search titles, previews, authors, tags…   try author:name tag:hotfix game:ptr"
	ti.CharLimit = 120
	ti.PromptStyle = lipgloss.NewStyle().Foreground(accent).Bold(true)
	ti.Cursor.Style = lipgloss.NewStyle().Foreground(accent)

	m := &Model{
		client:    c,
		tagSel:    map[int]bool{},
		cache:     map[string]pageCache{},
		articles:  map[int]*wowhead.Article{},
		entities:  map[string]markup.Entity{},
		attempted: map[string]bool{},
		opts:      loadOptions(),
		search:    ti,
		spinner:   sp,
		fetching:  map[int]bool{},
		sem:       make(chan struct{}, prefetchWorkers),
		gen:       &atomic.Int64{},
		vp:        viewport.New(80, 20),
	}
	for i, p := range presets {
		if strings.EqualFold(p.name, game) {
			m.preset = i
		}
	}
	m.types = presetTypes(m.preset)
	return m
}

type newsMsg struct {
	reqID int
	key   string
	page  int
	res   *wowhead.NewsPage
	err   error
}

type articleMsg struct {
	id      int
	data    *wowhead.Article
	err     error
	skipped bool
}

func prefetchArticles(c *wowhead.Client, sem chan struct{}, gen *atomic.Int64, posts []wowhead.Post) tea.Cmd {
	want := gen.Load()
	cmds := make([]tea.Cmd, 0, len(posts))
	for _, p := range posts {
		cmds = append(cmds, func() tea.Msg {
			sem <- struct{}{}
			defer func() { <-sem }()
			if gen.Load() != want {
				return articleMsg{id: p.ID, skipped: true}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			a, err := c.Article(ctx, p.URL)
			return articleMsg{id: p.ID, data: a, err: err}
		})
	}
	return tea.Batch(cmds...)
}

const prefetchWorkers = 4

const maxCachedArticles = 300

func (m *Model) cacheArticle(id int, a *wowhead.Article) {
	if _, ok := m.articles[id]; !ok {
		m.articleOrder = append(m.articleOrder, id)
	}
	m.articles[id] = a
	for len(m.articleOrder) > maxCachedArticles {
		delete(m.articles, m.articleOrder[0])
		m.articleOrder = m.articleOrder[1:]
	}
}

type entitiesMsg struct{ ents map[string]markup.Entity }

func fetchNews(c *wowhead.Client, reqID int, types []int, page int) tea.Cmd {
	key := typesKey(types)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := c.News(ctx, types, page)
		return newsMsg{reqID: reqID, key: key, page: page, res: res, err: err}
	}
}

func fetchArticle(c *wowhead.Client, p wowhead.Post) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		a, err := c.Article(ctx, p.URL)
		return articleMsg{id: p.ID, data: a, err: err}
	}
}

func (m *Model) openURL(u string) tea.Cmd {
	if !wowhead.IsWowheadURL(u) {
		m.setStatus("not opening a non-Wowhead link", true)
		return nil
	}
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", u)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
		default:
			cmd = exec.Command("xdg-open", u)
		}
		_ = cmd.Start()
		return nil
	}
}

func (m *Model) Init() tea.Cmd {
	return m.reload(false)
}

func (m *Model) busy() bool {
	return m.loading || (m.art != nil && m.art.loading)
}

func (m *Model) setStatus(s string, isErr bool) {
	m.status, m.statusErr = s, isErr
}

const perPage = 20

func pageKey(types string, page int) string { return types + "#" + strconv.Itoa(page) }

func (m *Model) reload(useCache bool) tea.Cmd {
	return m.goToPage(1, useCache)
}

func (m *Model) goToPage(page int, useCache bool) tea.Cmd {
	if page < 1 || (m.totalPages > 0 && page > m.totalPages) {
		return nil
	}
	m.reqID++
	key := typesKey(m.types)
	if key != m.listKey {
		m.posts, m.filtered = nil, nil
		m.cursor, m.offset = 0, 0
		m.page, m.totalPages = 0, 0
	}
	m.listKey = key
	m.setStatus("", false)
	if c, ok := m.cache[pageKey(key, page)]; ok && useCache && time.Since(c.at) < 10*time.Minute {
		m.loading = false
		return m.showPage(page, c.posts, c.total)
	}
	m.loading = true
	m.loadingPage = page
	return tea.Batch(fetchNews(m.client, m.reqID, m.types, page), m.spinner.Tick)
}

func (m *Model) showPage(page int, posts []wowhead.Post, total int) tea.Cmd {
	m.posts = slices.Clone(posts)
	m.page, m.totalPages = page, total
	m.cursor, m.offset = 0, 0
	m.refilter()
	return m.prefetchPage()
}

func (m *Model) prefetchPage() tea.Cmd {
	m.gen.Add(1)
	clear(m.fetching)
	if !m.opts.ShowCommentCounts {
		return nil
	}
	var todo []wowhead.Post
	for _, p := range m.posts {
		if _, ok := m.articles[p.ID]; !ok {
			m.fetching[p.ID] = true
			todo = append(todo, p)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	return prefetchArticles(m.client, m.sem, m.gen, todo)
}

func (m *Model) hasNext() bool { return m.page > 0 && m.page < m.totalPages }

func (m *Model) nextPage() tea.Cmd {
	if !m.hasNext() {
		return nil
	}
	return m.goToPage(m.page+1, true)
}

func (m *Model) prevPage() tea.Cmd { return m.goToPage(m.page-1, true) }

func (m *Model) handleNews(msg newsMsg) tea.Cmd {
	if msg.reqID != m.reqID {
		return nil
	}
	m.loading = false
	if msg.err != nil {
		m.setStatus(fmt.Sprintf("couldn't load page %d: %s", msg.page, msg.err), true)
		return nil
	}
	m.cache[pageKey(msg.key, msg.page)] = pageCache{posts: msg.res.Posts, total: msg.res.TotalPages, at: time.Now()}
	return m.showPage(msg.page, msg.res.Posts, msg.res.TotalPages)
}

type query struct {
	terms                []string
	authors, tags, games []string
}

func parseQuery(s string) query {
	var q query
	for _, f := range strings.Fields(strings.ToLower(s)) {
		k, v, ok := strings.Cut(f, ":")
		if ok && v != "" {
			switch k {
			case "author", "by":
				q.authors = append(q.authors, v)
				continue
			case "tag":
				q.tags = append(q.tags, v)
				continue
			case "game", "type":
				q.games = append(q.games, v)
				continue
			}
		}
		q.terms = append(q.terms, f)
	}
	return q
}

func (q query) match(p wowhead.Post) bool {
	for _, a := range q.authors {
		if !strings.Contains(strings.ToLower(p.Author), a) {
			return false
		}
	}
	for _, g := range q.games {
		if !strings.Contains(strings.ToLower(p.TypeName), g) {
			return false
		}
	}
	var tagNames strings.Builder
	for _, t := range p.Tags {
		tagNames.WriteString(strings.ToLower(t.Name) + " ")
	}
	for _, t := range q.tags {
		if !strings.Contains(tagNames.String(), t) {
			return false
		}
	}
	if len(q.terms) == 0 {
		return true
	}
	hay := strings.ToLower(p.Title + " " + p.Preview + " " + p.Author + " " + p.TypeName + " " + tagNames.String())
	for _, t := range q.terms {
		if !strings.Contains(hay, t) {
			return false
		}
	}
	return true
}

func (m *Model) tagOK(p wowhead.Post) bool {
	if len(m.tagSel) == 0 {
		return true
	}
	for _, t := range p.Tags {
		if m.tagSel[t.ID] {
			return true
		}
	}
	return false
}

func (m *Model) refilter() {
	q := parseQuery(m.query)
	m.filtered = m.filtered[:0]
	for i, p := range m.posts {
		if m.tagOK(p) && q.match(p) {
			m.filtered = append(m.filtered, i)
		}
	}
	m.clampCursor()
}

func (m *Model) rows() int {
	n := len(m.filtered)
	if m.hasNext() {
		n++
	}
	return n
}

func (m *Model) clampCursor() {
	m.cursor = max(0, min(m.cursor, m.rows()-1))
	m.offset = max(0, min(m.offset, m.cursor))
}

func (m *Model) move(d int) {
	m.cursor += d
	m.clampCursor()
}

func (m *Model) selected() (wowhead.Post, bool) {
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return m.posts[m.filtered[m.cursor]], true
	}
	return wowhead.Post{}, false
}

func (m *Model) setPreset(i int) tea.Cmd {
	if i < 0 || i >= len(presets) {
		return nil
	}
	m.preset = i
	m.types = presetTypes(i)
	return m.reload(true)
}

func (m *Model) readWidth() int {
	return max(20, min(m.width-4, 100))
}

func (m *Model) margin() int {
	return max(2, (m.width-m.readWidth())/2)
}

func (m *Model) resolve(key string) (markup.Entity, bool) {
	e, ok := m.entities[key]
	return e, ok
}

func (m *Model) openArticle(p wowhead.Post, comments bool) tea.Cmd {
	m.view = viewArticle
	if comments {
		m.view = viewComments
	}
	m.art = &articleState{post: p, sel: -1}
	if a, ok := m.articles[p.ID]; ok {
		m.art.data = a
		m.refreshArticle()
		m.vp.GotoTop()
		return m.resolveCmd()
	}
	m.art.loading = true
	m.refreshArticle()
	return tea.Batch(fetchArticle(m.client, p), m.spinner.Tick)
}

func (m *Model) layoutArticle() {
	m.vp.Width = m.width
	m.vp.Height = max(1, m.height-2-lipgloss.Height(m.articleTop()))
}

func (m *Model) refreshArticle() {
	if m.art == nil {
		return
	}
	m.layoutArticle()
	w := m.readWidth()
	var content string
	var refs []string
	switch {
	case m.art.loading:
	case m.art.err != nil:
		content = errStyle.Render(ansi.Wrap("Couldn't load this article: "+m.art.err.Error(), w, "")) +
			"\n\n" + dimStyle.Render("press r to retry or o to open it in your browser")
	case m.view == viewComments:
		content, refs = m.renderComments(w)
	default:
		content, refs = markup.Render(m.art.data.Markup, w, m.resolve, markup.Options{})
	}
	m.art.refs = refs
	content = indent(content+"\n", m.margin())
	if m.view == viewComments {
		content = m.markFocus(content, m.margin())
	}
	m.vp.SetContent(content)
}

func (m *Model) resolveCmd() tea.Cmd {
	if m.art == nil {
		return nil
	}
	var keys []string
	for _, k := range m.art.refs {
		if _, ok := m.entities[k]; ok || m.attempted[k] {
			continue
		}
		m.attempted[k] = true
		keys = append(keys, k)
		if len(keys) >= 100 {
			break
		}
	}
	if len(keys) == 0 {
		return nil
	}
	c := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		out := map[string]markup.Entity{}
		for k, e := range c.Entities(ctx, keys) {
			out[k] = markup.Entity{Name: e.Name, Quality: e.Quality}
		}
		return entitiesMsg{ents: out}
	}
}

func (m *Model) stepArticle(d int) tea.Cmd {
	if m.art == nil {
		return nil
	}
	idx := -1
	for i, pi := range m.filtered {
		if m.posts[pi].ID == m.art.post.ID {
			idx = i
		}
	}
	next := idx + d
	if idx < 0 || next < 0 || next >= len(m.filtered) {
		return nil
	}
	m.cursor = next
	return m.openArticle(m.posts[m.filtered[next]], m.view == viewComments)
}

func indent(s string, n int) string {
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = pad + l
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.search.Width = max(10, m.width-8)
		m.refreshArticle()

	case spinner.TickMsg:
		if m.busy() {
			m.spinner, cmd = m.spinner.Update(msg)
		}

	case newsMsg:
		cmd = m.handleNews(msg)

	case articleMsg:
		if msg.skipped {
			break
		}
		delete(m.fetching, msg.id)
		if msg.err == nil {
			m.cacheArticle(msg.id, msg.data)
		}

		if m.art != nil && m.art.post.ID == msg.id && m.art.loading {
			m.art.loading = false
			m.art.data, m.art.err = msg.data, msg.err
			m.refreshArticle()
			m.vp.GotoTop()
			cmd = m.resolveCmd()
		}

	case entitiesMsg:
		for k, e := range msg.ents {
			m.entities[k] = e
		}
		if m.art != nil && len(msg.ents) > 0 {
			m.refreshArticle()
		}

	case tea.MouseMsg:
		cmd = m.handleMouse(msg)

	case tea.KeyMsg:

		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste && !m.searching {
			var cmds []tea.Cmd
			for _, r := range msg.Runes {
				cmds = append(cmds, m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}))
				if m.view == viewList {
					m.ensureVisible()
				}
			}
			cmd = tea.Batch(cmds...)
		} else {
			cmd = m.handleKey(msg)
		}
	}
	if m.view == viewList {
		m.ensureVisible()
	}
	return m, cmd
}

func (m *Model) handleMouse(msg tea.MouseMsg) tea.Cmd {
	if m.picker != nil || m.showHelp || m.showOptions {
		return nil
	}
	if m.view != viewList {
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return cmd
	}
	if msg.Action != tea.MouseActionPress {
		return nil
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.move(-1)
	case tea.MouseButtonWheelDown:
		m.move(1)
	case tea.MouseButtonLeft:
		row := msg.Y - m.listTop()
		if row < 0 || row >= len(m.rowMap) || m.rowMap[row] < 0 {
			return nil
		}
		idx := m.rowMap[row]
		if idx == m.cursor {
			return m.activate(false)
		}
		m.cursor = idx
	}
	return nil
}

func (m *Model) activate(comments bool) tea.Cmd {
	if p, ok := m.selected(); ok {
		return m.openArticle(p, comments)
	}
	if m.cursor == len(m.filtered) {
		return m.nextPage()
	}
	return nil
}

func (m *Model) handleKey(msg tea.KeyMsg) tea.Cmd {
	k := msg.String()
	if k == "ctrl+c" {
		return tea.Quit
	}
	if m.showHelp {
		m.showHelp = false
		return nil
	}
	if m.showOptions {
		return m.optionsKey(k)
	}
	if m.picker != nil {
		return m.pickerKey(k)
	}
	if k == "," && !m.searching {
		m.showOptions = true
		return nil
	}
	if m.view != viewList {
		return m.readerKey(msg)
	}
	if m.searching {
		return m.searchKey(msg)
	}

	switch k {
	case "q":
		return tea.Quit
	case "?":
		m.showHelp = true
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup", "ctrl+u", "b":
		m.move(-max(1, m.listHeight()/4))
	case "pgdown", "ctrl+d", " ":
		m.move(max(1, m.listHeight()/4))
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = max(0, m.rows()-1)
	case "enter":
		return m.activate(false)
	case "c":
		return m.activate(true)
	case "o":
		if p, ok := m.selected(); ok {
			return m.openURL(p.URL)
		}
	case "/":
		m.searching = true
		m.search.SetValue(m.query)
		m.search.CursorEnd()
		return m.search.Focus()
	case "esc":
		if m.query != "" {
			m.query = ""
			m.search.SetValue("")
			m.refilter()
		} else if len(m.tagSel) > 0 {
			m.tagSel = map[int]bool{}
			m.refilter()
		}
	case "f":
		m.picker = newPicker(m.types, m.tagSel)
	case "tab":
		return m.setPreset((max(m.preset, 0) + 1) % len(presets))
	case "shift+tab":
		return m.setPreset((max(m.preset, 0) + len(presets) - 1) % len(presets))
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return m.setPreset(int(k[0] - '1'))
	case "n", "]", "right", "l", "m":
		return m.nextPage()
	case "p", "[", "left", "h":
		return m.prevPage()
	case "r":
		return m.goToPage(max(1, m.page), false)
	}
	return nil
}

func (m *Model) searchKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.searching = false
		m.search.Blur()
		m.search.SetValue("")
		m.query = ""
		m.refilter()
		return nil
	case "enter":
		m.searching = false
		m.search.Blur()
		return nil
	case "up", "ctrl+p":
		m.move(-1)
		return nil
	case "down", "ctrl+n":
		m.move(1)
		return nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	if v := m.search.Value(); v != m.query {
		m.query = v
		m.cursor, m.offset = 0, 0
		m.refilter()
	}
	return cmd
}

func (m *Model) readerKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc", "q", "backspace", "h", "left":
		m.view = viewList
		m.art = nil
		return nil
	case "?":
		m.showHelp = true
		return nil
	case "c", "tab":
		if m.art == nil {
			return nil
		}
		if m.art.scroll == nil {
			m.art.scroll = map[view]int{}
		}
		m.art.scroll[m.view] = m.vp.YOffset
		if m.view == viewArticle {
			m.view = viewComments
		} else {
			m.view = viewArticle
		}
		m.refreshArticle()
		m.vp.SetYOffset(m.art.scroll[m.view])
		return m.resolveCmd()
	case "s":
		if m.view == viewComments && m.art != nil {
			m.art.sort = (m.art.sort + 1) % len(sortNames)
			m.art.sel = -1
			m.refreshArticle()
			m.vp.GotoTop()
		}
		return nil
	case "o":
		if m.art != nil {
			u := m.art.post.URL
			if m.view == viewComments {
				u += "#comments"
			}
			return m.openURL(u)
		}
		return nil
	case "n", "N":
		if m.view == viewComments && m.art != nil && !m.art.loading {
			if msg.String() == "n" {
				m.jumpComment(1)
			} else {
				m.jumpComment(-1)
			}
			return nil
		}
		if msg.String() == "n" {
			return m.stepArticle(1)
		}
		return nil
	case "]":
		return m.stepArticle(1)
	case "[", "p":
		return m.stepArticle(-1)
	case "r":
		if m.art != nil && !m.art.loading {
			m.art.loading, m.art.err = true, nil
			m.refreshArticle()
			return tea.Batch(fetchArticle(m.client, m.art.post), m.spinner.Tick)
		}
		return nil
	case "g", "home":
		m.vp.GotoTop()
		return nil
	case "G", "end":
		m.vp.GotoBottom()
		return nil
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return cmd
}
