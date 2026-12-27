package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/vbobovoz/ssherpa/internal/tui/view"
)

func (m Model) View() tea.View {
	if m.width == 0 || m.height == 0 {
		return tea.NewView("")
	}

	if m.terminalTooSmall() {
		message := lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).
			Render("Terminal is too small\nMinimum size: 60x15")
		v := tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, message))
		v.AltScreen = true
		return v
	}

	switch m.startup {
	case waiting:
		v := tea.NewView("")
		v.AltScreen = true
		return v
	case showingSplash:
		v := tea.NewView(view.RenderSplash(view.SplashData{
			Width: m.width, Height: m.height, AppName: appName, Version: m.version, Frame: m.frame,
		}))
		v.AltScreen = true
		return v
	}

	screen := m.calculateLayout()
	body := view.RenderBody(view.BodyData{
		Width:  m.width,
		Height: screen.bodyHeight,
		Title:  "Hosts",
		Hosts:  m.hosts,
		Cursor: m.cursor,
		Offset: m.offset,
	})

	result := lipgloss.JoinVertical(
		lipgloss.Left,
		screen.header,
		body,
		screen.footer,
	)

	v := tea.NewView(result)
	v.AltScreen = true

	return v
}
