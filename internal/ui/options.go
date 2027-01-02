package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"wowhead-tui/internal/wowhead"
)

type Options struct {
	HighlightBluePosts bool `json:"highlightBluePosts"`
	ShowCommentCounts  bool `json:"showCommentCounts"`
}

func defaultOptions() Options {
	return Options{HighlightBluePosts: true, ShowCommentCounts: true}
}

type optionRow struct {
	label, desc string
	field       func(*Options) *bool
}

var optionRows = []optionRow{
	{
		label: "Highlight blue posts",
		desc:  "Show titles of #blue-post stories in Blizzard blue",
		field: func(o *Options) *bool { return &o.HighlightBluePosts },
	},
	{
		label: "Show comment counts",
		desc:  "Fetch each story on the page in the background (opening them is then instant)",
		field: func(o *Options) *bool { return &o.ShowCommentCounts },
	},
}

func ConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "wowhead-tui"), nil
}

func optionsPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "options.json"), nil
}

func loadOptions() Options {
	o := defaultOptions()
	if p, err := optionsPath(); err == nil {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &o)
		}
	}
	return o
}

func saveOptions(o Options) error {
	p, err := optionsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(b, '\n'), 0o644)
}

const blueTagID = 16

var blueTitle = lipgloss.Color("#00B4FF")

func isBluePost(p wowhead.Post) bool {
	for _, t := range p.Tags {
		if t.ID == blueTagID {
			return true
		}
	}
	return false
}

func (m *Model) highlightBlue(p wowhead.Post) bool {
	return m.opts.HighlightBluePosts && isBluePost(p)
}

func (m *Model) optionsKey(k string) tea.Cmd {
	switch k {
	case "esc", "q", ",":
		m.showOptions = false
	case "up", "k":
		m.optCur = max(0, m.optCur-1)
	case "down", "j":
		m.optCur = min(len(optionRows)-1, m.optCur+1)
	case " ", "enter", "x":
		f := optionRows[m.optCur].field(&m.opts)
		*f = !*f
		if err := saveOptions(m.opts); err != nil {
			m.setStatus("couldn't save options: "+err.Error(), true)
		}
		m.refreshArticle()
		return m.prefetchPage()
	}
	return nil
}

func (m *Model) optionsView() string {
	var rows []string
	for i, r := range optionRows {
		cursor := "  "
		if i == m.optCur {
			cursor = accentStyle.Render("› ")
		}
		state := 0
		if *r.field(&m.opts) {
			state = 2
		}
		rows = append(rows,
			cursor+checkbox(state)+" "+selTitle.Render(r.label),
			"      "+dimStyle.Render(r.desc))
	}
	help := hint("↑↓", "move", "space", "toggle", "esc", "close")
	content := accentStyle.Bold(true).Render("Options") + "\n\n" + strings.Join(rows, "\n") + "\n\n" + help
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(1, 2).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
