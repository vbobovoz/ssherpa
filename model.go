package main

import (
	"os"
	"os/user"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	height      int
	width       int
	hostsCount  int
	groupsCount int
	viewType    string

	mode           string
	username       string
	hostname       string
	agent          string
	vault          string
	selectedNumber int
}

func initialModel() model {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	username := "unknown"
	if current, err := user.Current(); err == nil {
		username = current.Username
	}

	return model{
		viewType: "All hosts",
		mode:     "NORMAL",
		username: username,
		hostname: hostname,
		agent:    "-",
		vault:    "-",
	}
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
