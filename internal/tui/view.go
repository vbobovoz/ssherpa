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

	if m.width < 60 || m.height < 15 {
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

	header := view.RenderHeader(view.HeaderData{
		Width:       m.width,
		AppName:     appName,
		Version:     m.version,
		HostsCount:  len(m.hosts),
		GroupsCount: countGroups(m.hosts),
		ViewType:    m.viewType,
	})
	footer := view.RenderFooter(view.FooterData{
		Width:          m.width,
		Mode:           m.mode,
		Username:       m.username,
		Hostname:       m.hostname,
		Agent:          m.agent,
		Vault:          m.vault,
		SelectedNumber: m.selectedNumber,
		HostsCount:     len(m.hosts),
	})

	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)
	bodyHeight := max(0, m.height-headerHeight-footerHeight)

	body := view.RenderBody(view.BodyData{
		Width:  m.width,
		Height: bodyHeight,
		Title:  "Hosts",
		Hosts:  m.hosts,
	})

	result := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		body,
		footer,
	)

	v := tea.NewView(result)
	v.AltScreen = true

	return v
}
