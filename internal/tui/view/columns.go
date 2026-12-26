package view

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	tablePadding = 2
	columnGap    = 2
	portWidth    = 8
)

type columnWidths struct {
	name        int
	address     int
	user        int
	port        int
	group       int
	description int
}

func calculateColumnWidths(terminalWidth, contentWidth int) columnWidths {
	count := 4
	if terminalWidth >= 80 {
		count++
	}
	if terminalWidth >= 100 {
		count++
	}

	free := contentWidth - 2*tablePadding - (count-1)*columnGap - portWidth
	w := columnWidths{port: portWidth}

	switch count {
	case 6:
		w.name = free * 20 / 100
		w.address = free * 22 / 100
		w.user = free * 15 / 100
		w.group = free * 18 / 100
		w.description = free - w.name - w.address - w.user - w.group
	case 5:
		w.name = free * 30 / 100
		w.address = free * 30 / 100
		w.user = free * 20 / 100
		w.group = free - w.name - w.address - w.user
	case 4:
		w.name = free * 30 / 100
		w.address = free * 40 / 100
		w.user = free - w.name - w.address
	}
	return w
}

func renderColumnHeader(title string, width int) string {
	return columnHeaderStyle.Width(width).Render(title)
}

func renderColumnHeaders(w columnWidths) string {
	cells := []string{
		renderColumnHeader("NAME", w.name),
		renderColumnHeader("ADDRESS", w.address),
		renderColumnHeader("USER", w.user),
		renderColumnHeader("PORT", w.port),
	}
	if w.group > 0 {
		cells = append(cells, renderColumnHeader("GROUP", w.group))
	}
	if w.description > 0 {
		cells = append(cells, renderColumnHeader("DESCRIPTION", w.description))
	}
	row := strings.Join(cells, strings.Repeat(" ", columnGap))
	return lipgloss.NewStyle().Padding(1, tablePadding, 0, tablePadding).Render(row)
}
