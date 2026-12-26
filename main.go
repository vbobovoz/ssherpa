package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/vbobovoz/ssherpa/internal/tui"
)

var version = "dev"

func main() {
	p := tea.NewProgram(tui.New(version))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
