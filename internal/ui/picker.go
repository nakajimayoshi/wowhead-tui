package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"wowhead-tui/internal/wowhead"
)

type pickRow struct {
	label string
	depth int
	ids   []int
	leaf  bool
}

type picker struct {
	rows []pickRow
	cur  int
	tcur int
	pane int
	sel  map[int]bool
	tsel map[int]bool
}

func buildRows(gs []wowhead.Group, depth int) []pickRow {
	var out []pickRow
	for _, g := range gs {
		out = append(out, pickRow{label: g.Label, depth: depth, ids: g.IDs(), leaf: g.Leaf()})
		if !g.Leaf() {
			out = append(out, buildRows(g.Children, depth+1)...)
		}
	}
	return out
}

func newPicker(types []int, tags map[int]bool) *picker {
	p := &picker{rows: buildRows(wowhead.FilterGroups, 0), sel: map[int]bool{}, tsel: map[int]bool{}}
	for _, id := range types {
		p.sel[id] = true
	}
	for id, on := range tags {
		if on {
			p.tsel[id] = true
		}
	}
	return p
}

func (p *picker) state(ids []int) int {
	n := 0
	for _, id := range ids {
		if p.sel[id] {
			n++
		}
	}
	switch n {
	case 0:
		return 0
	case len(ids):
		return 2
	}
	return 1
}

func (p *picker) toggle() {
	if p.pane == 1 {
		id := wowhead.ContentTags[p.tcur].ID
		if p.tsel[id] {
			delete(p.tsel, id)
		} else {
			p.tsel[id] = true
		}
		return
	}
	ids := p.rows[p.cur].ids
	on := p.state(ids) != 2
	for _, id := range ids {
		if on {
			p.sel[id] = true
		} else {
			delete(p.sel, id)
		}
	}
}

func (p *picker) toggleAll() {
	if p.pane == 1 {
		if len(p.tsel) > 0 {
			p.tsel = map[int]bool{}
		} else {
			for _, t := range wowhead.ContentTags {
				p.tsel[t.ID] = true
			}
		}
		return
	}
	all := wowhead.AllTypeIDs()
	if p.state(all) == 2 {
		p.sel = map[int]bool{}
	} else {
		for _, id := range all {
			p.sel[id] = true
		}
	}
}

func (m *Model) pickerKey(k string) tea.Cmd {
	p := m.picker
	switch k {
	case "esc", "q", "f":
		m.picker = nil
	case "enter":
		return m.applyPicker()
	case "tab", "shift+tab", "left", "right", "h", "l":
		p.pane = 1 - p.pane
	case "up", "k":
		if p.pane == 0 {
			p.cur = max(0, p.cur-1)
		} else {
			p.tcur = max(0, p.tcur-1)
		}
	case "down", "j":
		if p.pane == 0 {
			p.cur = min(len(p.rows)-1, p.cur+1)
		} else {
			p.tcur = min(len(wowhead.ContentTags)-1, p.tcur+1)
		}
	case " ", "x":
		p.toggle()
	case "a":
		p.toggleAll()
	}
	return nil
}

func (m *Model) applyPicker() tea.Cmd {
	p := m.picker
	m.picker = nil
	var ids []int
	all := wowhead.AllTypeIDs()
	for _, id := range all {
		if p.sel[id] {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		ids = all
	}
	m.tagSel = p.tsel
	m.preset = matchPreset(ids)
	changed := typesKey(ids) != typesKey(m.types)
	m.types = ids
	m.cursor, m.offset = 0, 0
	if changed {
		return m.reload(true)
	}
	m.refilter()
	return nil
}

func checkbox(state int) string {
	switch state {
	case 2:
		return lipgloss.NewStyle().Foreground(green).Render("[x]")
	case 1:
		return goldStyle.Render("[-]")
	}
	return subtleStyle.Render("[ ]")
}

func window(cur, n, size int) (int, int) {
	if n <= size {
		return 0, n
	}
	start := max(0, min(cur-size/2, n-size))
	return start, start + size
}

func (m *Model) pickerView() string {
	p := m.picker
	maxRows := max(5, m.height-12)
	head := func(s string, active bool) string {
		if active {
			return accentStyle.Bold(true).Underline(true).Render(s)
		}
		return dimStyle.Bold(true).Render(s)
	}

	var left []string
	left = append(left, head("Games", p.pane == 0), "")
	s, e := window(p.cur, len(p.rows), maxRows)
	for i := s; i < e; i++ {
		r := p.rows[i]
		cursor := "  "
		if i == p.cur && p.pane == 0 {
			cursor = accentStyle.Render("› ")
		}
		label := r.label
		if r.leaf {
			label = lipgloss.NewStyle().Foreground(typeColor(r.ids[0])).Render("● ") + titleStyle.Render(label)
		} else {
			label = selTitle.Render(label)
		}
		left = append(left, cursor+strings.Repeat("  ", r.depth)+checkbox(p.state(r.ids))+" "+label)
	}

	var right []string
	right = append(right, head("Tags", p.pane == 1)+dimStyle.Render("  (none = any)"), "")
	s, e = window(p.tcur, len(wowhead.ContentTags), maxRows)
	for i := s; i < e; i++ {
		t := wowhead.ContentTags[i]
		cursor := "  "
		if i == p.tcur && p.pane == 1 {
			cursor = accentStyle.Render("› ")
		}
		st := 0
		if p.tsel[t.ID] {
			st = 2
		}
		right = append(right, cursor+checkbox(st)+" "+titleStyle.Render(t.Name))
	}

	cols := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(left, "\n"), "     ", strings.Join(right, "\n"))
	help := hint("↑↓", "move", "space", "toggle", "tab", "column", "a", "all/none", "enter", "apply", "esc", "cancel")
	content := accentStyle.Bold(true).Render("Filter news") + "\n\n" + cols + "\n\n" + help
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		Padding(1, 2).
		Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m *Model) helpView() string {
	section := func(title string, rows ...[2]string) string {
		var b strings.Builder
		b.WriteString(goldStyle.Bold(true).Render(title) + "\n")
		for _, r := range rows {
			b.WriteString("  " + keyStyle.Render(padRight(r[0], 12)) + titleStyle.Render(r[1]) + "\n")
		}
		return b.String()
	}
	content := accentStyle.Bold(true).Render("Wowhead News — keys") + "\n\n" +
		section("Stories",
			[2]string{"j/k ↑/↓", "move"},
			[2]string{"g / G", "top / bottom"},
			[2]string{"enter", "read article"},
			[2]string{"c", "read comments"},
			[2]string{"o", "open in browser"},
			[2]string{"n / p", "next / previous page"},
			[2]string{"→ / ←", "next / previous page"},
			[2]string{"r", "refresh"},
			[2]string{",", "options"},
		) + "\n" +
		section("Filter & search",
			[2]string{"1-9", "game tabs (all, wow, retail, …)"},
			[2]string{"tab", "next game tab"},
			[2]string{"f", "pick games & tags"},
			[2]string{"/", "search this page"},
			[2]string{"", "author:x  tag:hotfix  game:ptr"},
			[2]string{"esc", "clear search / tags"},
		) + "\n" +
		section("Reading",
			[2]string{"j/k space", "scroll"},
			[2]string{"c / tab", "article ⇄ comments"},
			[2]string{"n / N", "next / prev comment (like HN)"},
			[2]string{"s", "sort comments"},
			[2]string{"[ / ]", "previous / next story"},
			[2]string{"esc / h", "back to stories"},
		) + "\n" + dimStyle.Render("press any key to close")
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 3).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func padRight(s string, n int) string {
	if w := lipgloss.Width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s + " "
}
