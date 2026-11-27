package markup

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type Entity struct {
	Name    string
	Quality int
}

type Resolver func(key string) (Entity, bool)

var Resolvable = map[string]bool{
	"item": true, "spell": true, "npc": true, "quest": true,
	"achievement": true, "currency": true, "object": true,
}

type Options struct {
	InlineLinks bool
}

var (
	colLink    = lipgloss.Color("#71d5ff")
	colH2      = lipgloss.Color("#ffd100")
	colH3      = lipgloss.Color("#ff9e40")
	colBlizz   = lipgloss.Color("#00aeff")
	colQuote   = lipgloss.AdaptiveColor{Light: "#b0b0b0", Dark: "#5a5a5a"}
	colDim     = lipgloss.AdaptiveColor{Light: "#6b6b6b", Dark: "#8a8a8a"}
	colCode    = lipgloss.Color("#e5c07b")
	colBullet  = lipgloss.AdaptiveColor{Light: "#1565c0", Dark: "#4a90e2"}
	dimStyle   = lipgloss.NewStyle().Foreground(colDim)
	imageStyle = lipgloss.NewStyle().Foreground(colDim).Italic(true)
)

var qualityColors = []lipgloss.TerminalColor{
	lipgloss.Color("#9d9d9d"),
	lipgloss.AdaptiveColor{Light: "#333333", Dark: "#ffffff"},
	lipgloss.Color("#1eff00"),
	lipgloss.Color("#0070dd"),
	lipgloss.Color("#a335ee"),
	lipgloss.Color("#ff8000"),
	lipgloss.Color("#e6cc80"),
	lipgloss.Color("#00ccff"),
	lipgloss.Color("#00ccff"),
}

var classColors = map[string]string{
	"c1": "#c69b6d", "c2": "#f48cba", "c3": "#aad372", "c4": "#fff468",
	"c5": "#ffffff", "c6": "#c41e3a", "c7": "#0070dd", "c8": "#3fc7eb",
	"c9": "#8788ee", "c10": "#00ff98", "c11": "#ff7c0a", "c12": "#a330c9",
	"c13": "#33937f",
}

var namedColors = map[string]string{
	"red": "#ff5555", "green": "#55dd55", "blue": "#5599ff", "yellow": "#ffd100",
	"orange": "#ff9e40", "purple": "#b07cff", "gray": "#9d9d9d", "grey": "#9d9d9d",
	"white": "#ffffff",
}

func colorFor(v string) lipgloss.TerminalColor {
	v = strings.ToLower(strings.Trim(v, `"' `))
	switch {
	case strings.HasPrefix(v, "#"):
		return lipgloss.Color(v)
	case len(v) == 2 && v[0] == 'q' && v[1] >= '0' && v[1] <= '8':
		return qualityColors[v[1]-'0']
	case v == "q":
		return qualityColors[1]
	}
	if c, ok := classColors[v]; ok {
		return lipgloss.Color(c)
	}
	if c, ok := namedColors[v]; ok {
		return lipgloss.Color(c)
	}
	return nil
}

type node struct {
	tag     string
	unknown bool
	text    string
	val     string
	attrs   map[string]string
	kids    []*node
}

var reTag = regexp.MustCompile(`^\[(/?)([a-zA-Z][a-zA-Z0-9-]*)((?:=|\s)[^\[\]\n]*)?\]`)

var containerTags = set("b", "i", "u", "s", "del", "strong", "em", "small", "sup", "sub",
	"color", "url", "quote", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li",
	"table", "tr", "td", "th", "thead", "tbody", "center", "div", "span", "p", "code",
	"pre", "spoiler", "tabs", "tab", "screenshot", "icon", "minibox", "left", "right",
	"section", "tooltip", "collapsible", "big", "pad")

var voidTags = set("img", "hr", "br", "toc", "db", "youtube", "video", "ad", "clear")

var entityTags = set("item", "spell", "npc", "quest", "achievement", "currency", "object",
	"zone", "faction", "battle-pet", "pet", "mount", "toy", "transmog-set", "item-set",
	"title", "skill", "guide", "class", "race", "sound", "event", "building", "follower",
	"mission", "affix", "azerite-essence", "storyline", "outfit", "decor")

var blockTags = set("h1", "h2", "h3", "h4", "h5", "h6", "quote", "ul", "ol", "li", "hr",
	"center", "div", "p", "table", "screenshot", "code", "pre", "tab", "tabs", "spoiler",
	"youtube", "video", "minibox", "section", "collapsible")

func set(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

type tagKind int

const (
	kLiteral tagKind = iota
	kContainer
	kVoid
	kEntity
)

var reCloser = regexp.MustCompile(`\[/([a-zA-Z][a-zA-Z0-9-]*)\]`)

func classify(name, rest string, closing bool, closers map[string]bool) tagKind {
	switch {
	case containerTags[name]:
		return kContainer
	case voidTags[name]:
		return kVoid
	case closing && entityTags[name]:
		return kVoid
	case !closing && strings.HasPrefix(rest, "="):
		v, _ := readValue(rest[1:])
		if v != "" && isDigits(v) {
			return kEntity
		}
	}
	if closers[name] {
		return kContainer
	}
	return kLiteral
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func readValue(s string) (val, rest string) {
	if s == "" {
		return "", ""
	}
	if s[0] == '"' || s[0] == '\'' {
		if j := strings.IndexByte(s[1:], s[0]); j >= 0 {
			return s[1 : j+1], s[j+2:]
		}
		return s[1:], ""
	}
	if j := strings.IndexAny(s, " \t"); j >= 0 {
		return s[:j], s[j:]
	}
	return s, ""
}

func parseAttrs(rest string) (string, map[string]string) {
	attrs := map[string]string{}
	var val string
	if strings.HasPrefix(rest, "=") {
		val, rest = readValue(rest[1:])
	}
	for {
		rest = strings.TrimLeft(rest, " \t")
		if rest == "" {
			break
		}
		j := strings.IndexAny(rest, "= \t")
		if j < 0 {
			attrs[strings.ToLower(rest)] = ""
			break
		}
		key := strings.ToLower(rest[:j])
		if rest[j] == '=' {
			var v string
			v, rest = readValue(rest[j+1:])
			attrs[key] = v
		} else {
			attrs[key] = ""
			rest = rest[j:]
		}
	}
	return val, attrs
}

func parse(src string) *node {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	closers := map[string]bool{}
	for _, m := range reCloser.FindAllStringSubmatch(src, -1) {
		closers[strings.ToLower(m[1])] = true
	}
	root := &node{tag: "root"}
	stack := []*node{root}
	var text strings.Builder
	top := func() *node { return stack[len(stack)-1] }
	flush := func() {
		if text.Len() > 0 {
			t := top()
			t.kids = append(t.kids, &node{text: text.String()})
			text.Reset()
		}
	}
	popIfTop := func(names ...string) {
		for _, n := range names {
			if len(stack) > 1 && top().tag == n {
				stack = stack[:len(stack)-1]
			}
		}
	}

	for i := 0; i < len(src); {
		if src[i] != '[' {
			j := strings.IndexByte(src[i:], '[')
			if j < 0 {
				j = len(src) - i
			}
			text.WriteString(src[i : i+j])
			i += j
			continue
		}
		m := reTag.FindStringSubmatch(src[i:])
		if m == nil {
			text.WriteByte('[')
			i++
			continue
		}
		closing, name, rest := m[1] == "/", strings.ToLower(m[2]), m[3]
		kind := classify(name, rest, closing, closers)
		if kind == kLiteral {
			text.WriteByte('[')
			i++
			continue
		}
		i += len(m[0])

		if closing {
			for k := len(stack) - 1; k > 0; k-- {
				if stack[k].tag == name {
					flush()
					stack = stack[:k]
					break
				}
			}
			continue
		}

		flush()
		val, attrs := parseAttrs(rest)
		n := &node{tag: name, val: val, attrs: attrs}
		n.unknown = kind == kContainer && !containerTags[name]
		switch kind {
		case kEntity:
			n.tag = "entity"
			n.attrs["kind"] = name
			top().kids = append(top().kids, n)
		case kVoid:
			top().kids = append(top().kids, n)
		case kContainer:
			if len(stack) > maxDepth {
				continue
			}
			switch name {
			case "li":
				popIfTop("li")
			case "td", "th":
				popIfTop("td", "th")
			case "tr":
				popIfTop("td", "th")
				popIfTop("tr")
			}
			top().kids = append(top().kids, n)
			stack = append(stack, n)
		}
	}
	flush()
	return root
}

type style struct {
	bold, italic, underline, strike, faint bool
	fg                                     lipgloss.TerminalColor
}

func (s style) lip() lipgloss.Style {
	ls := lipgloss.NewStyle().Bold(s.bold).Italic(s.italic).Underline(s.underline).Strikethrough(s.strike)
	switch {
	case s.fg != nil:
		ls = ls.Foreground(s.fg)
	case s.faint:
		ls = ls.Foreground(colDim)
	}
	return ls
}

func (s style) render(text string) string {
	if text == "" || s == (style{}) {
		return text
	}
	ls := s.lip()
	parts := strings.Split(text, "\n")
	for i, p := range parts {
		core := strings.TrimSpace(p)
		if core == "" {
			continue
		}
		lead := p[:strings.Index(p, core)]
		trail := p[len(lead)+len(core):]
		parts[i] = lead + ls.Render(core) + trail
	}
	return strings.Join(parts, "\n")
}

type renderer struct {
	res   Resolver
	opts  Options
	links []string
	refs  []string
	seen  map[string]bool
}

func Render(src string, width int, res Resolver, opts Options) (string, []string) {
	if width < 20 {
		width = 20
	}
	r := &renderer{res: res, opts: opts, seen: map[string]bool{}}
	out := r.blocks(parse(src).kids, width, style{})
	if len(r.links) > 0 {
		var b strings.Builder
		b.WriteString(out)
		b.WriteString("\n\n" + dimStyle.Render(strings.Repeat("─", min(width, 8))+" links") + "\n")
		for i, l := range r.links {
			line := lipgloss.NewStyle().Foreground(colBullet).Render(fmt.Sprintf("[%d] ", i+1)) + dimStyle.Render(l)
			b.WriteString(ansi.Wrap(line, width, "/") + "\n")
		}
		out = b.String()
	}
	return tidy(out), r.refs
}

func tidy(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		if strings.TrimSpace(ansi.Strip(l)) == "" {
			blank++
			if blank == 1 && len(out) > 0 {
				out = append(out, "")
			}
			continue
		}
		blank = 0
		out = append(out, strings.TrimRight(l, " \t"))
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}

func isBlank(s string) bool { return strings.TrimSpace(ansi.Strip(s)) == "" }

func wrap(s string, width int) string { return ansi.Wrap(s, width, "") }

func (r *renderer) blocks(kids []*node, width int, st style) string {
	width = max(width, 10)
	var parts []string
	var inl strings.Builder
	flush := func() {
		s := strings.Trim(inl.String(), " \t\n")
		inl.Reset()
		if !isBlank(s) {
			parts = append(parts, wrap(s, width))
		}
	}
	for _, k := range kids {
		if isBlockNode(k) {
			flush()
			if b := r.block(k, width, st); !isBlank(b) {
				parts = append(parts, b)
			}
			continue
		}
		r.inline(k, st, &inl)
	}
	flush()
	return tidy(strings.Join(parts, "\n\n"))
}

func isBlockNode(n *node) bool {
	if n.tag == "" {
		return false
	}
	if blockTags[n.tag] || n.tag == "box-highlight" {
		return true
	}
	if n.unknown {
		for _, k := range n.kids {
			if isBlockNode(k) {
				return true
			}
		}
	}
	return false
}

func (r *renderer) inlineKids(n *node, st style) string {
	var b strings.Builder
	for _, k := range n.kids {
		r.inline(k, st, &b)
	}
	return strings.Trim(b.String(), " \t\n")
}

func plainText(n *node) string {
	if n.tag == "" {
		return n.text
	}
	var b strings.Builder
	for _, k := range n.kids {
		b.WriteString(plainText(k))
	}
	return b.String()
}

func (r *renderer) inline(n *node, st style, b *strings.Builder) {
	if n.tag == "" {
		b.WriteString(st.render(n.text))
		return
	}
	switch n.tag {
	case "b", "strong":
		st.bold = true
	case "i", "em":
		st.italic = true
	case "u":
		st.underline = true
	case "s", "del":
		st.strike = true
	case "small", "sup", "sub":
		st.faint = true
	case "color":
		if c := colorFor(n.val); c != nil {
			st.fg = c
		}
	case "code":
		st.fg = colCode
	case "spoiler":
		st.faint = true
	case "br":
		b.WriteString("\n")
		return
	case "url":
		r.url(n, st, b)
		return
	case "entity":
		if s := b.String(); strings.HasSuffix(s, "›") || strings.HasSuffix(s, "]"+ansiReset) {
			b.WriteString(" ")
		}
		b.WriteString(r.entity(n, st))
		return
	case "img", "screenshot":
		b.WriteString(r.image(n, st))
		return
	case "youtube", "video":
		b.WriteString(r.video(n))
		return
	case "hr":
		b.WriteString("\n" + dimStyle.Render(strings.Repeat("─", 24)) + "\n")
		return
	case "toc", "db", "ad", "clear":
		return
	default:
		if isBlockNode(n) {
			b.WriteString("\n")
			for _, k := range n.kids {
				r.inline(k, st, b)
			}
			b.WriteString("\n")
			return
		}
	}
	for _, k := range n.kids {
		r.inline(k, st, b)
	}
}

func absURL(u string) string {
	u = strings.TrimSpace(strings.Trim(u, `"'`))
	switch {
	case u == "":
		return ""
	case strings.HasPrefix(u, "//"):
		return "https:" + u
	case strings.HasPrefix(u, "/"):
		return "https://www.wowhead.com" + u
	case strings.HasPrefix(u, "http://"), strings.HasPrefix(u, "https://"):
		return u
	case strings.Contains(u, "=") && !strings.Contains(u, "."):
		return "https://www.wowhead.com/" + u
	}
	return u
}

func (r *renderer) addLink(href string) int {
	for i, l := range r.links {
		if l == href {
			return i + 1
		}
	}
	r.links = append(r.links, href)
	return len(r.links)
}

func (r *renderer) url(n *node, st style, b *strings.Builder) {
	text := strings.TrimSpace(plainText(n))
	href := n.val
	if href == "" {
		href = text
	}
	href = absURL(href)
	st.underline = true
	if st.fg == nil {
		st.fg = colLink
	}
	inner := r.inlineKids(n, st)
	if isBlank(inner) {
		inner = st.render(href)
		text = href
	}
	b.WriteString(inner)
	if strings.HasPrefix(href, "http") && !strings.EqualFold(strings.TrimRight(text, "/"), strings.TrimRight(href, "/")) {
		if r.opts.InlineLinks {
			b.WriteString(dimStyle.Render(" (" + href + ")"))
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(colBullet).Render(fmt.Sprintf("[%d]", r.addLink(href))))
		}
	}
}

const ansiReset = "\x1b[0m"

func (r *renderer) entity(n *node, st style) string {
	kind, id := n.attrs["kind"], n.val
	key := kind + "/" + id
	if kind == "battle-pet" {
		key = "npc/" + id
	}
	lookup := strings.SplitN(key, "/", 2)[0]
	if Resolvable[lookup] && !r.seen[key] {
		r.seen[key] = true
		r.refs = append(r.refs, key)
	}
	var label string
	q := -1
	if r.res != nil {
		if e, ok := r.res(key); ok {
			label, q = e.Name, e.Quality
		}
	}
	if label == "" {
		return dimStyle.Italic(true).Render("‹" + strings.ReplaceAll(kind, "-", " ") + " " + id + "›")
	}
	var c lipgloss.TerminalColor = colLink
	if q >= 0 && q < len(qualityColors) {
		c = qualityColors[q]
	}
	return lipgloss.NewStyle().Foreground(c).Bold(st.bold).Render("[" + label + "]")
}

func (r *renderer) image(n *node, st style) string {
	alt := strings.TrimSpace(n.attrs["alt"])
	if alt == "" {
		alt = "image"
	}
	s := imageStyle.Render("▣ " + alt)
	if cap := r.inlineKids(n, st); !isBlank(cap) {
		s += " " + cap
	}
	return s
}

func (r *renderer) video(n *node) string {
	id := n.val
	if id == "" {
		id = n.attrs["id"]
	}
	s := imageStyle.Render("▶ video")
	if id != "" && n.tag == "youtube" {
		href := "https://www.youtube.com/watch?v=" + id
		if r.opts.InlineLinks {
			s += dimStyle.Render(" (" + href + ")")
		} else {
			s += lipgloss.NewStyle().Foreground(colBullet).Render(fmt.Sprintf("[%d]", r.addLink(href)))
		}
	}
	return s
}

func (r *renderer) block(n *node, width int, st style) string {
	width = max(width, 10)
	switch n.tag {
	case "h1", "h2":
		hs := style{bold: true, fg: colH2}
		return wrap(hs.render("◆ ")+r.inlineKids(n, hs), width)
	case "h3", "h4", "h5", "h6":
		hs := style{bold: true, fg: colH3}
		return wrap(hs.render("▸ ")+r.inlineKids(n, hs), width)
	case "quote":
		return r.quote(n, width, st)
	case "ul", "ol":
		return r.list(n, width, st)
	case "li":
		return r.listItem("• ", n.kids, width, st)
	case "hr":
		return dimStyle.Render(strings.Repeat("─", width))
	case "center":
		return centerLines(r.blocks(n.kids, width, st), width)
	case "div", "p", "minibox", "section":
		s := r.blocks(n.kids, width, st)
		if strings.EqualFold(n.attrs["align"], "center") {
			s = centerLines(s, width)
		}
		return s
	case "table":
		return r.table(n, width, st)
	case "screenshot":
		return wrap(r.image(n, st), width)
	case "youtube", "video":
		return r.video(n)
	case "code", "pre":
		cs := lipgloss.NewStyle().Foreground(colCode)
		lines := strings.Split(strings.Trim(plainText(n), "\n"), "\n")
		for i, l := range lines {
			lines[i] = dimStyle.Render("│ ") + cs.Render(ansi.Truncate(l, width-2, "…"))
		}
		return strings.Join(lines, "\n")
	case "tab":
		name := n.attrs["name"]
		if name == "" {
			name = n.val
		}
		body := r.blocks(n.kids, width, st)
		if name == "" {
			return body
		}
		hs := style{bold: true, fg: colH3}
		return hs.render("▸ "+name) + "\n\n" + body
	case "box-highlight":
		return r.box(n, width, st)
	case "spoiler", "collapsible":
		fs := st
		fs.faint = true
		return dimStyle.Render("▾ spoiler") + "\n" + r.blocks(n.kids, width, fs)
	}
	return r.blocks(n.kids, width, st)
}

var cssClassColors = map[string]string{
	"warrior": "c1", "paladin": "c2", "hunter": "c3", "rogue": "c4", "priest": "c5",
	"death-knight": "c6", "shaman": "c7", "mage": "c8", "warlock": "c9", "monk": "c10",
	"druid": "c11", "demon-hunter": "c12", "evoker": "c13",
}

const (
	maxDepth      = 64
	minDecorWidth = 16
)

func (r *renderer) box(n *node, width int, st style) string {
	if width < minDecorWidth {
		return r.blocks(n.kids, width, st)
	}
	var bc lipgloss.TerminalColor = colH3
	if c := colorFor(n.attrs["color"]); c != nil {
		bc = c
	} else if c := colorFor(cssClassColors[strings.ToLower(n.attrs["color"])]); c != nil {
		bc = c
	}
	inner := r.blocks(n.kids, width-4, st)
	if name := strings.TrimSpace(n.attrs["name"]); name != "" {
		inner = lipgloss.NewStyle().Bold(true).Foreground(bc).Render(name) + "\n" + inner
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(bc).
		Padding(0, 1).
		Width(width - 2).
		Render(inner)
}

func (r *renderer) quote(n *node, width int, st style) string {
	if width < minDecorWidth {
		return r.blocks(n.kids, width, st)
	}
	who := strings.TrimSpace(n.val)
	bc := lipgloss.TerminalColor(colQuote)
	if strings.EqualFold(n.attrs["type"], "blizzard") || strings.EqualFold(who, "blizzard") {
		bc = colBlizz
	}
	inner := r.blocks(n.kids, width-2, st)
	if who != "" {
		head := lipgloss.NewStyle().Bold(true).Foreground(bc).Render(who) + dimStyle.Render(" wrote:")
		if src := absURL(n.attrs["url"]); strings.HasPrefix(src, "http") {
			if r.opts.InlineLinks {
				head += dimStyle.Render(" (" + src + ")")
			} else {
				head += lipgloss.NewStyle().Foreground(colBullet).Render(fmt.Sprintf(" [%d]", r.addLink(src)))
			}
		}
		inner = head + "\n" + inner
	}
	return lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(bc).
		PaddingLeft(1).
		Render(inner)
}

func hasContent(ns []*node) bool {
	for _, n := range ns {
		if n.tag != "" || strings.TrimSpace(n.text) != "" {
			return true
		}
	}
	return false
}

func (r *renderer) list(n *node, width int, st style) string {
	var items [][]*node
	var loose []*node
	for _, k := range n.kids {
		if k.tag == "li" {
			if hasContent(loose) {
				items = append(items, loose)
			}
			loose = nil
			items = append(items, k.kids)
			continue
		}
		loose = append(loose, k)
	}
	if hasContent(loose) {
		items = append(items, loose)
	}
	out := make([]string, 0, len(items))
	for i, it := range items {
		bullet := "• "
		if n.tag == "ol" {
			bullet = fmt.Sprintf("%d. ", i+1)
		}
		out = append(out, r.listItem(bullet, it, width, st))
	}
	return strings.Join(out, "\n")
}

func (r *renderer) listItem(bullet string, kids []*node, width int, st style) string {
	w := ansi.StringWidth(bullet)
	if width < minDecorWidth {
		bullet, w = "", 0
	}
	lines := strings.Split(r.blocks(kids, width-w, st), "\n")
	bs := lipgloss.NewStyle().Foreground(colBullet)
	for i := range lines {
		if i == 0 {
			lines[i] = bs.Render(bullet) + lines[i]
		} else if lines[i] != "" {
			lines[i] = strings.Repeat(" ", w) + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}

func (r *renderer) table(n *node, width int, st style) string {
	var rows [][]string
	var header []bool
	var walk func(*node)
	walk = func(x *node) {
		for _, k := range x.kids {
			switch k.tag {
			case "tr":
				var cells []string
				isHead := false
				for _, c := range k.kids {
					if c.tag != "td" && c.tag != "th" {
						continue
					}
					cs := st
					if c.tag == "th" {
						isHead, cs.bold = true, true
					}
					s := strings.Join(strings.Fields(strings.ReplaceAll(r.inlineKids(c, cs), "\n", " ")), " ")
					cells = append(cells, s)
				}
				if len(cells) > 0 {
					rows = append(rows, cells)
					header = append(header, isHead)
				}
			case "thead", "tbody":
				walk(k)
			}
		}
	}
	walk(n)
	if len(rows) == 0 {
		return r.blocks(n.kids, width, st)
	}
	ncol := 0
	for _, row := range rows {
		ncol = max(ncol, len(row))
	}
	colw := make([]int, ncol)
	for _, row := range rows {
		for j, c := range row {
			colw[j] = max(colw[j], ansi.StringWidth(c))
		}
	}
	total := 3 * (ncol - 1)
	for _, w := range colw {
		total += w
	}
	sep := dimStyle.Render(" │ ")
	var out []string
	if total <= width {
		for i, row := range rows {
			cells := make([]string, ncol)
			for j := range ncol {
				c := ""
				if j < len(row) {
					c = row[j]
				}
				cells[j] = c + strings.Repeat(" ", colw[j]-ansi.StringWidth(c))
			}
			out = append(out, strings.TrimRight(strings.Join(cells, sep), " "))
			if i == 0 && header[0] {
				rule := make([]string, ncol)
				for j, w := range colw {
					rule[j] = strings.Repeat("─", w)
				}
				out = append(out, dimStyle.Render(strings.Join(rule, "─┼─")))
			}
		}
	} else {
		for _, row := range rows {
			out = append(out, wrap(strings.Join(row, sep), width))
		}
	}
	return strings.Join(out, "\n")
}

func centerLines(s string, width int) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = strings.Trim(l, " ")
		if w := ansi.StringWidth(l); w < width {
			l = strings.Repeat(" ", (width-w)/2) + l
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}
