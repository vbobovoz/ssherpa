package tui

import tea "charm.land/bubbletea/v2"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case identityMsg:
		m.username, m.hostname = msg.username, msg.hostname
		m.startup = ready
	case splashDelayMsg:
		if m.startup == waiting {
			m.startup = showingSplash
			return m, nextFrame()
		}
	case splashFrameMsg:
		if m.startup == showingSplash {
			m.frame++
			return m, nextFrame()
		}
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
