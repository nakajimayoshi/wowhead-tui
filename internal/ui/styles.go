package ui

import (
	"hash/fnv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	accent  = lipgloss.AdaptiveColor{Light: "#1565c0", Dark: "#4a90e2"}
	barBlue = lipgloss.Color("#1565c0")
	gold    = lipgloss.Color("#ffd100")
	black   = lipgloss.Color("#000000")
	red     = lipgloss.Color("#ff5f5f")
	green   = lipgloss.Color("#5fd75f")
	dim     = lipgloss.AdaptiveColor{Light: "#6b6b6b", Dark: "#8a8a8a"}
	subtle  = lipgloss.AdaptiveColor{Light: "#a8a8a8", Dark: "#4e4e4e"}
	fg      = lipgloss.AdaptiveColor{Light: "#1a1a1a", Dark: "#d8d6d2"}
	bright  = lipgloss.AdaptiveColor{Light: "#000000", Dark: "#ffffff"}

	barStyle    = lipgloss.NewStyle().Background(barBlue).Foreground(lipgloss.Color("#cfe0f5"))
	barBold     = barStyle.Foreground(lipgloss.Color("#ffffff")).Bold(true)
	barActive   = barStyle.Foreground(gold).Bold(true)
	logoStyle   = lipgloss.NewStyle().Background(lipgloss.Color("#0b1a2e")).Foreground(gold).Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(dim)
	subtleStyle = lipgloss.NewStyle().Foreground(subtle)
	accentStyle = lipgloss.NewStyle().Foreground(accent)
	goldStyle   = lipgloss.NewStyle().Foreground(gold)
	errStyle    = lipgloss.NewStyle().Foreground(red)
	titleStyle  = lipgloss.NewStyle().Foreground(fg)
	selTitle    = lipgloss.NewStyle().Foreground(bright).Bold(true)
	previewSty  = lipgloss.NewStyle().Foreground(dim).Italic(true)
	keyStyle    = lipgloss.NewStyle().Foreground(accent).Bold(true)
)

var typeColors = map[int]string{
	20: "#ffd100",
	1:  "#f8b700",
	2:  "#3fc7eb",
	3:  "#a335ee",
	24: "#ff7c0a",
	8:  "#c69b6d",
	23: "#33937f",
	10: "#1eff00",
	17: "#69ccf0",
	21: "#ff4400",
	22: "#00ff98",
	6:  "#c41e3a",
	14: "#c41e3a",
	15: "#c41e3a",
	16: "#e0303f",
	7:  "#fa9c1e",
	9:  "#5aa0ff",
	11: "#e9b44c",
	12: "#8f5bd9",
	13: "#3399ff",
	18: "#9fd356",
	4:  "#148eff",
	5:  "#e04a3a",
}

func typeColor(id int) lipgloss.Color {
	if c, ok := typeColors[id]; ok {
		return lipgloss.Color(c)
	}
	return lipgloss.Color("#888888")
}

func gamePill(id int, name string) string {
	return lipgloss.NewStyle().
		Background(typeColor(id)).
		Foreground(black).
		Padding(0, 1).
		Render(strings.ToLower(name))
}

var userPalette = []lipgloss.Color{
	"#ff9e40", "#71d5ff", "#aad372", "#f48cba", "#fff468",
	"#8788ee", "#3fc7eb", "#00ff98", "#ff7c0a", "#c69b6d",
}

func userStyle(name string) lipgloss.Style {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(name)))
	return lipgloss.NewStyle().Foreground(userPalette[h.Sum32()%uint32(len(userPalette))]).Bold(true)
}

var threadColors = []lipgloss.TerminalColor{accent, lipgloss.Color("#3fc7eb"), lipgloss.Color("#a335ee"), lipgloss.Color("#1eff00")}
