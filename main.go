package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

var version = "dev"

const (
	appName    = "ssherpa"
	tagline    = "Your guide to SSH hosts, right in the terminal."
	quitText   = "Press q to quit."
	indentSize = 4
)

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
