package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

var version = "dev"

const (
	appName  = "ssherpa"
	tagline  = "Your guide to SSH hosts, right in the terminal."
	quitText = "Press q to quit."
)

type model struct {
	height int
	width  int
}

func initialModel() model {
	return model{}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m model) View() tea.View {
	s := fmt.Sprintf("%s %s\n\n%s\n\n", appName, version, tagline)
	s += fmt.Sprintf("Terminal size: %dx%d\n\n", m.width, m.height)
	s += quitText

	v := tea.NewView(s)
	v.AltScreen = true

	return v
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
