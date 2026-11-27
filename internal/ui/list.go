package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"wowhead-tui/internal/wowhead"
)

func (m *Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	switch {
	case m.showHelp:
		return m.helpView()
	case m.showOptions:
		return m.optionsView()
	case m.picker != nil:
		return m.pickerView()
	case m.view == viewList:
		return m.listView()
	default:
		return m.readerView()
	}
}

func fit(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m *Model) bar(left, right string) string {
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		left = ansi.Truncate(left, max(0, m.width-lipgloss.Width(right)), "")
		gap = m.width - lipgloss.Width(left) - lipgloss.Width(right)
	}
	return left + barStyle.Render(strings.Repeat(" ", max(0, gap))) + right
}

func brand() string {
	return logoStyle.Render(" W ") + barBold.Render(" Wowhead News ")
}

func (m *Model) listHeader() string {
	var tabs []string
	for i, p := range presets {
		st := barStyle
		if i == m.preset {
			st = barActive
		}
		tabs = append(tabs, st.Render(p.name))
	}
	if m.preset < 0 {
		tabs = append(tabs, barActive.Render("custom"))
	}
	left := brand() + barStyle.Render(" ") + strings.Join(tabs, barStyle.Render(" | "))
	right := ""
	if m.totalPages > 0 {
		right = barStyle.Render(fmt.Sprintf(" page %d/%d ", m.page, m.totalPages))
	}
	return m.bar(left, right)
}

func (m *Model) listTop() int {
	top := 2
	if m.searching || m.query != "" {
		top++
	}
	if len(m.tagSel) > 0 {
		top++
	}
	return top
}

func (m *Model) listHeight() int {
	return max(1, m.height-m.listTop()-1)
}

func (m *Model) rankBase() int { return max(0, m.page-1) * perPage }

func (m *Model) rankWidth() int {
	return len(fmt.Sprint(max(m.rankBase()+len(m.posts), 9)))
}

func (m *Model) previewLines(p wowhead.Post) []string {
	if p.Preview == "" {
		return nil
	}
	indent := 2 + m.rankWidth() + 1 + 2
	w := max(20, min(m.width-indent-2, 96))
	lines := strings.Split(ansi.Wrap(p.Preview, w, ""), "\n")
	if len(lines) > 3 {
		lines = lines[:3]
		lines[2] = ansi.Truncate(lines[2], w-1, "") + "…"
	}
	return lines
}

func (m *Model) itemHeight(i int) int {
	if i >= len(m.filtered) {
		return 2
	}
	h := 3
	if i == m.cursor {
		h += len(m.previewLines(m.posts[m.filtered[i]]))
	}
	return h
}

func (m *Model) ensureVisible() {
	avail := m.listHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	for m.offset < m.cursor {
		h := 0
		for i := m.offset; i <= m.cursor; i++ {
			h += m.itemHeight(i)
		}
		if h <= avail {
			break
		}
		m.offset++
	}
}

func (m *Model) renderItem(i int) []string {
	p := m.posts[m.filtered[i]]
	sel := i == m.cursor
	gutter := "  "
	if sel {
		gutter = accentStyle.Render("▌ ")
	}
	rank := dimStyle.Render(fmt.Sprintf("%*d.", m.rankWidth(), m.rankBase()+m.filtered[i]+1))
	arrow := subtleStyle.Render("▲")
	ts := titleStyle
	if sel {
		arrow = accentStyle.Render("▲")
		ts = selTitle
	}
	if m.highlightBlue(p) {
		ts = ts.Foreground(blueTitle)
	}
	prefix := gutter + rank + " " + arrow + " "
	indent := strings.Repeat(" ", lipgloss.Width(prefix)-2)

	pill := gamePill(p.TypeID, p.TypeName)
	pin := ""
	if p.Pinned {
		pin = goldStyle.Render("⚑ ")
	}
	titleW := m.width - lipgloss.Width(prefix) - lipgloss.Width(pill) - lipgloss.Width(pin) - 2
	title := pin + ts.Render(ansi.Truncate(p.Title, max(10, titleW), "…"))
	line1 := prefix + title + " " + pill

	sub := dimStyle.Render("by ") + userStyle(p.Author).UnsetBold().Render(p.Author) +
		dimStyle.Render(" · "+p.Posted)
	if c := m.commentLabel(p); c != "" {
		sub += dimStyle.Render(" · ") + c
	}
	for _, t := range p.Tags {
		sub += dimStyle.Render(" · ") + subtleStyle.Render("#"+strings.ToLower(strings.ReplaceAll(t.Name, " ", "-")))
	}
	sub = ansi.Truncate(sub, max(10, m.width-lipgloss.Width(prefix)-1), "…")
	g2 := "  "
	if sel {
		g2 = gutter
	}
	lines := []string{line1, g2 + indent + sub}
	if sel {
		for _, l := range m.previewLines(p) {
			lines = append(lines, gutter+indent+previewSty.Render(l))
		}
	}
	return append(lines, "")
}

func (m *Model) commentLabel(p wowhead.Post) string {
	if !m.opts.ShowCommentCounts {
		return ""
	}
	a, ok := m.articles[p.ID]
	switch {
	case ok && a.CommentCount() == 0:
		return dimStyle.Render("discuss")
	case ok:
		n := a.CommentCount()
		word := " comments"
		if n == 1 {
			word = " comment"
		}
		return lipgloss.NewStyle().Foreground(fg).Bold(true).Render(fmt.Sprint(n)) + dimStyle.Render(word)
	case m.fetching[p.ID]:
		return subtleStyle.Render("… comments")
	}
	return ""
}

func (m *Model) renderMore() []string {
	sel := m.cursor == len(m.filtered)
	gutter := "  "
	st := dimStyle
	if sel {
		gutter = accentStyle.Render("▌ ")
		st = accentStyle.Bold(true)
	}
	label := st.Render("More ›")
	if m.loading {
		label = m.spinner.View() + dimStyle.Render(fmt.Sprintf(" loading page %d…", m.loadingPage))
	}
	nav := dimStyle.Render(fmt.Sprintf("   page %d of %d", m.page, m.totalPages))
	if m.page > 1 {
		nav += dimStyle.Render(" · ") + keyStyle.Render("p") + dimStyle.Render(" prev")
	}
	nav += dimStyle.Render(" · ") + keyStyle.Render("n") + dimStyle.Render(" next")
	pad := strings.Repeat(" ", m.rankWidth()+4)
	return []string{gutter + pad + label + nav, ""}
}

func (m *Model) renderList(avail int) string {
	m.rowMap = m.rowMap[:0]
	if len(m.posts) == 0 {
		var msg string
		switch {
		case m.loading:
			msg = m.spinner.View() + " fetching news from Wowhead…"
		case m.status != "":
			msg = errStyle.Render(m.status) + "\n\n" + dimStyle.Render("press r to retry")
		default:
			msg = dimStyle.Render("No stories.")
		}
		return lipgloss.Place(m.width, avail, lipgloss.Center, lipgloss.Center, msg)
	}
	if len(m.filtered) == 0 && !m.hasNext() {
		return lipgloss.Place(m.width, avail, lipgloss.Center, lipgloss.Center,
			dimStyle.Render("No stories match. Press esc to clear the search or tag filter."))
	}
	var lines []string
	for i := m.offset; i < m.rows() && len(lines) < avail; i++ {
		var item []string
		if i < len(m.filtered) {
			item = m.renderItem(i)
		} else {
			item = m.renderMore()
		}
		for range item {
			m.rowMap = append(m.rowMap, i)
		}
		lines = append(lines, item...)
	}
	if len(m.filtered) == 0 {
		hint := dimStyle.Render(fmt.Sprintf("  No matches on page %d — press n for the next page, esc to clear.", m.page))
		lines = append([]string{hint, ""}, lines...)
		m.rowMap = append([]int{-1, -1}, m.rowMap...)
	}
	return fit(strings.Join(lines, "\n"), avail)
}

func (m *Model) footer(hints string) string {
	var left string
	switch {
	case m.busy():
		left = m.spinner.View() + dimStyle.Render(" loading")
	case m.status != "" && m.statusErr:
		left = errStyle.Render(m.status)
	case m.status != "":
		left = goldStyle.Render(m.status)
	}
	if m.view == viewList && !m.busy() && !m.statusErr {
		count := fmt.Sprintf("stories %d–%d", m.rankBase()+1, m.rankBase()+len(m.posts))
		if len(m.posts) == 0 {
			count = "no stories"
		} else if len(m.filtered) != len(m.posts) {
			count = fmt.Sprintf("%d of %d on this page", len(m.filtered), len(m.posts))
		}
		if left != "" {
			left += dimStyle.Render(" · ")
		}
		left += dimStyle.Render(count)
	}
	left = " " + left
	right := hints + " "
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		right = ansi.Truncate(right, max(0, m.width-lipgloss.Width(left)-1), "…")
		gap = max(1, m.width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return left + strings.Repeat(" ", gap) + right
}

func hint(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, keyStyle.Render(pairs[i])+" "+dimStyle.Render(pairs[i+1]))
	}
	return strings.Join(parts, dimStyle.Render("  "))
}

func (m *Model) listView() string {
	var b strings.Builder
	b.WriteString(m.listHeader() + "\n\n")
	if m.searching || m.query != "" {
		if m.searching {
			b.WriteString(" " + m.search.View() + "\n")
		} else {
			b.WriteString(" " + accentStyle.Bold(true).Render("/ ") + m.query + dimStyle.Render("   (/ to edit, esc to clear)") + "\n")
		}
	}
	if len(m.tagSel) > 0 {
		var names []string
		for _, t := range wowhead.ContentTags {
			if m.tagSel[t.ID] {
				names = append(names, goldStyle.Render("#"+strings.ToLower(strings.ReplaceAll(t.Name, " ", "-"))))
			}
		}
		b.WriteString(" " + dimStyle.Render("tags: ") + strings.Join(names, " ") + dimStyle.Render("   (f to change)") + "\n")
	}
	b.WriteString(m.renderList(m.listHeight()) + "\n")

	var hints string
	if m.searching {
		hints = hint("enter", "done", "esc", "clear", "↑↓", "move")
	} else {
		hints = hint("enter", "read", "c", "comments", "/", "search", "f", "filter", "1-9", "games", "n/p", "page", ",", "options", "?", "help")
	}
	b.WriteString(m.footer(hints))
	return b.String()
}
