package tui

import (
	"os"
	"os/user"
	"time"

	tea "charm.land/bubbletea/v2"
)

const appName = "ssherpa"

type startupState uint8

const (
	waiting startupState = iota
	showingSplash
	ready
)

type Model struct {
	startup startupState
	frame   int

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
	return Model{
		version:  version,
		viewType: "All hosts",
		mode:     "NORMAL",
		agent:    "-",
		vault:    "-",
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(loadIdentity, tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
		return splashDelayMsg{}
	}))
}

type identityMsg struct{ username, hostname string }
type splashDelayMsg struct{}
type splashFrameMsg struct{}

func loadIdentity() tea.Msg {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	username := "unknown"
	if current, err := user.Current(); err == nil {
		username = current.Username
	}

	return identityMsg{username: username, hostname: hostname}
}

func nextFrame() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return splashFrameMsg{} })
}
