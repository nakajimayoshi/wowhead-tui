package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"wowhead-tui/internal/commands"
	"wowhead-tui/internal/ui"
	"wowhead-tui/internal/wowhead"
)

var version = "dev"

func main() {
	game := flag.String("game", "all", "game tab to start on: "+strings.Join(ui.PresetNames(), ", "))
	showVersion := flag.Bool("version", false, "print the version and exit")

	if len(os.Args) > 1 && os.Args[1] == "uninstall" {
		os.Exit(commands.Uninstall(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), "Usage:\n  wowhead-tui [flags]\n  wowhead-tui uninstall [-yes]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("wowhead-tui", version)
		return
	}
	if !slices.Contains(ui.PresetNames(), strings.ToLower(*game)) {
		fmt.Fprintf(os.Stderr, "unknown game %q; choose one of: %s\n", *game, strings.Join(ui.PresetNames(), ", "))
		os.Exit(2)
	}

	p := tea.NewProgram(ui.New(wowhead.NewClient(), *game), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
