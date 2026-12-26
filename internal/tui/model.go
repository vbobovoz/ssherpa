package tui

import (
	"os"
	"os/user"

	tea "charm.land/bubbletea/v2"
)

const appName = "ssherpa"

type Model struct {
	version     string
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

func New(version string) Model {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	username := "unknown"
	if current, err := user.Current(); err == nil {
		username = current.Username
	}

	return Model{
		version:  version,
		viewType: "All hosts",
		mode:     "NORMAL",
		username: username,
		hostname: hostname,
		agent:    "-",
		vault:    "-",
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
