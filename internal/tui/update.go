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
		return m.handleKeyPress(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ensureCursorVisible(m.calculateLayout().rowsHeight)
	}
	return m, nil
}

func (m Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	}

	if m.startup != ready {
		return m, nil
	}

	switch key {
	case "j", "down":
		m.moveDown()
	case "k", "up":
		m.moveUp()
	case "g", "home":
		m.moveFirst()
	case "G", "end":
		m.moveLast()
	default:
		return m, nil
	}
	m.ensureCursorVisible(m.calculateLayout().rowsHeight)
	return m, nil
}
