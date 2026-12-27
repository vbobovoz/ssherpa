package tui

import (
	"charm.land/lipgloss/v2"

	"github.com/vbobovoz/ssherpa/internal/tui/view"
)

type layout struct {
	header     string
	footer     string
	bodyHeight int
	rowsHeight int
}

func (m Model) terminalTooSmall() bool {
	return m.width < 60 || m.height < 15
}

func (m Model) calculateLayout() layout {
	if m.terminalTooSmall() {
		return layout{}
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
		Width:      m.width,
		Mode:       m.mode,
		Username:   m.username,
		Hostname:   m.hostname,
		Agent:      m.agent,
		Vault:      m.vault,
		Cursor:     m.cursor,
		HostsCount: len(m.hosts),
	})

	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)
	bodyHeight := max(0, m.height-headerHeight-footerHeight)

	return layout{
		header:     header,
		footer:     footer,
		bodyHeight: bodyHeight,
		rowsHeight: view.AvailableRows(m.width, bodyHeight),
	}
}
