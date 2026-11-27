package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"wowhead-tui/internal/markup"
	"wowhead-tui/internal/wowhead"
)

func (m *Model) articleTop() string {
	if m.art == nil {
		return ""
	}
	p := m.art.post
	w := m.readWidth()
	titleColor := gold
	if m.highlightBlue(p) {
		titleColor = blueTitle
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(titleColor).Render(ansi.Wrap(p.Title, w, ""))

	meta := dimStyle.Render("by ") + userStyle(p.Author).Render(p.Author) +
		dimStyle.Render(" · "+p.Posted+" · ") + gamePill(p.TypeID, p.TypeName)
	for _, t := range p.Tags {
		meta += " " + subtleStyle.Render("#"+strings.ToLower(strings.ReplaceAll(t.Name, " ", "-")))
	}
	meta = ansi.Wrap(meta, w, "")

	active := accentStyle.Bold(true).Underline(true)
	inactive := dimStyle
	n := "…"
	if m.art.data != nil {
		n = fmt.Sprint(m.art.data.CommentCount())
	}
	artTab, comTab := inactive.Render("article"), inactive.Render("comments ("+n+")")
	if m.view == viewArticle {
		artTab = active.Render("article")
	} else {
		comTab = active.Render("comments (" + n + ")")
	}
	tabs := artTab + dimStyle.Render("  ·  ") + comTab
	rule := subtleStyle.Render(strings.Repeat("─", w))

	return indent("\n"+title+"\n"+meta+"\n\n"+tabs+"\n"+rule, m.margin())
}

func (m *Model) readerView() string {
	crumb := ""
	if m.art != nil {
		crumb = barStyle.Render(" › ") + barBold.Render(strings.ToLower(m.art.post.TypeName))
	}
	header := m.bar(brand()+crumb, barStyle.Render(" esc back "))

	var body string
	if m.art != nil && m.art.loading {
		body = lipgloss.Place(m.width, m.vp.Height, lipgloss.Center, lipgloss.Center,
			m.spinner.View()+dimStyle.Render(" loading article…"))
	} else {
		body = fit(m.vp.View(), m.vp.Height)
	}

	pct := ""
	if m.art != nil && !m.art.loading {
		pct = dimStyle.Render(fmt.Sprintf("%3.0f%%  ", m.vp.ScrollPercent()*100))
	}
	var hints string
	if m.view == viewComments {
		hints = hint("n/N", "next/prev comment", "c", "article", "s", "sort: "+sortNames[m.art.sort], "[ ]", "story", "o", "browser", "esc", "back")
	} else {
		hints = hint("j/k", "scroll", "c", "comments", "[ ]", "prev/next", "o", "browser", "esc", "back")
	}
	return header + "\n" + m.articleTop() + "\n" + body + "\n" + m.footer(pct+hints)
}

func ago(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	plural := func(n int, unit string) string {
		if n == 1 {
			return fmt.Sprintf("1 %s ago", unit)
		}
		return fmt.Sprintf("%d %ss ago", n, unit)
	}
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return plural(int(d.Minutes()), "minute")
	case d < 24*time.Hour:
		return plural(int(d.Hours()), "hour")
	case d < 30*24*time.Hour:
		return plural(int(d.Hours()/24), "day")
	case d < 365*24*time.Hour:
		return plural(int(d.Hours()/24/30), "month")
	}
	return plural(int(d.Hours()/24/365), "year")
}

func ratingBadge(r int) string {
	st := dimStyle
	switch {
	case r > 0:
		st = lipgloss.NewStyle().Foreground(green)
	case r < 0:
		st = lipgloss.NewStyle().Foreground(red)
	}
	return accentStyle.Render("▲") + st.Bold(true).Render(fmt.Sprintf(" %d", r))
}

func (m *Model) renderComments(w int) (string, []string) {
	a := m.art.data
	if len(a.Comments) == 0 {
		return dimStyle.Render("No comments yet. Press o to open the article in your browser."), nil
	}
	cs := slices.Clone(a.Comments)
	switch m.art.sort {
	case 1:
		slices.SortStableFunc(cs, func(x, y wowhead.Comment) int { return y.Date.Compare(x.Date) })
	case 2:
		slices.SortStableFunc(cs, func(x, y wowhead.Comment) int { return x.Date.Compare(y.Date) })
	}
	var refs []string
	summary := fmt.Sprintf("%d comments · sorted by %s · s to change", a.CommentCount(), sortNames[m.art.sort])
	if a.CommentCount() > len(a.Comments) {
		summary = fmt.Sprintf("showing the first %d of %d comments · sorted by %s · s to change · o for all in browser",
			len(a.Comments), a.CommentCount(), sortNames[m.art.sort])
	}
	head := dimStyle.Render(ansi.Wrap(summary, w, ""))
	blocks := []string{head}
	line := lineCount(head) + 1
	idx := 0
	m.art.anchors = m.art.anchors[:0]
	for _, c := range cs {
		s, as := m.renderComment(c, w, 0, &refs, &idx)
		for _, a := range as {
			m.art.anchors = append(m.art.anchors, a.shift(line))
		}
		line += lineCount(s) + 1
		blocks = append(blocks, s)
	}
	return strings.Join(blocks, "\n\n"), refs
}

type anchor struct{ line, end, depth int }

func (a anchor) shift(n int) anchor { return anchor{line: a.line + n, end: a.end + n, depth: a.depth} }

func lineCount(s string) int { return strings.Count(s, "\n") + 1 }

func (m *Model) renderComment(c wowhead.Comment, w, depth int, refs *[]string, idx *int) (string, []anchor) {
	*idx++
	head := ratingBadge(c.Rating) + "  " + userStyle(c.User).Render(c.User)
	if when := ago(c.Date); when != "" {
		head += dimStyle.Render(" · " + when)
	}
	if c.Sticky {
		head += goldStyle.Render("  ⚑ sticky")
	}
	var body string
	if c.Deleted {
		body = dimStyle.Italic(true).Render("[deleted]")
	} else {
		var r []string
		body, r = markup.Render(c.Body, w, m.resolve, markup.Options{InlineLinks: true})
		*refs = append(*refs, r...)
		if c.Rating <= -5 {
			lines := strings.Split(ansi.Strip(body), "\n")
			for i, l := range lines {
				lines[i] = subtleStyle.Render(l)
			}
			body = strings.Join(lines, "\n")
		}
	}
	s := head + "\n" + body
	anchors := []anchor{{line: 0, end: lineCount(s) - 1, depth: depth}}
	if len(c.Replies) > 0 {
		var rs []string
		offset := lineCount(s) + 1
		line := 0
		for i, r := range c.Replies {
			if i > 0 {
				line++
			}
			rstr, ras := m.renderComment(r, w-4, depth+1, refs, idx)
			for _, a := range ras {
				anchors = append(anchors, a.shift(line+offset))
			}
			line += lineCount(rstr)
			rs = append(rs, rstr)
		}
		thread := lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(threadColors[depth%len(threadColors)]).
			PaddingLeft(2).
			MarginLeft(1).
			Render(strings.Join(rs, "\n\n"))
		s += "\n\n" + thread
	}
	return s, anchors
}

func (m *Model) jumpComment(d int) {
	as := m.art.anchors
	if len(as) == 0 {
		return
	}
	top, bottom := m.vp.YOffset, m.vp.YOffset+m.vp.Height
	cur := m.art.sel
	if cur < 0 || cur >= len(as) || as[cur].line < top || as[cur].line >= bottom {
		cur = len(as) - 1
		for i, a := range as {
			if a.line >= top {
				cur = i
				break
			}
		}
		m.selectComment(cur)
		return
	}
	depth := as[cur].depth
	if d > 0 {
		for i := cur + 1; i < len(as); i++ {
			if as[i].depth <= depth {
				m.selectComment(i)
				return
			}
		}
		m.setStatus("that's the last comment", false)
		return
	}
	for i := cur - 1; i >= 0 && as[i].depth >= depth; i-- {
		if as[i].depth == depth {
			m.selectComment(i)
			return
		}
	}
	m.setStatus("no previous comment at this level", false)
}

var focusBar = lipgloss.NewStyle().Foreground(accent).Render("▎")

func (m *Model) markFocus(s string, margin int) string {
	if m.art == nil || m.art.sel < 0 || m.art.sel >= len(m.art.anchors) || margin < 2 {
		return s
	}
	a := m.art.anchors[m.art.sel]
	lines := strings.Split(s, "\n")
	pad := strings.Repeat(" ", margin-2)
	for i := a.line; i <= a.end && i < len(lines); i++ {
		rest := ""
		if len(lines[i]) > margin {
			rest = lines[i][margin:]
		}
		lines[i] = pad + focusBar + " " + rest
	}
	return strings.Join(lines, "\n")
}

func (m *Model) selectComment(i int) {
	m.art.sel = i
	m.setStatus("", false)
	m.refreshArticle()
	m.vp.SetYOffset(max(0, m.art.anchors[i].line-1))
}
