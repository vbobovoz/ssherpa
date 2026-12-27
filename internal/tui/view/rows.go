package view

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/vbobovoz/ssherpa/internal/host"
)

func renderCell(value string, width int, style lipgloss.Style) string {
	if width < 1 {
		return ""
	}

	result := ansi.Truncate(value, width, "…")
	return style.Width(width).Render(result)
}

func renderHostRow(h host.Host, w columnWidths) string {
	cells := []string{
		renderCell(h.Name, w.name, rowNameStyle),
		renderCell(h.Address, w.address, rowAddressStyle),
		renderCell(h.User, w.user, rowUserStyle),
		renderCell(strconv.Itoa(int(h.Port)), w.port, rowPortStyle),
	}

	if w.group > 0 {
		cells = append(cells, renderCell(h.Group, w.group, rowGroupStyle))
	}
	if w.description > 0 {
		cells = append(cells, renderCell(h.Description, w.description, rowDescriptionStyle))
	}

	row := strings.Join(cells, strings.Repeat(" ", columnGap))
	return lipgloss.NewStyle().Padding(0, tablePadding).Render(row)
}

func renderHostRows(hosts []host.Host, widths columnWidths, height int) string {
	visibleCount := min(len(hosts), height)
	if visibleCount <= 0 {
		return ""
	}

	rows := make([]string, 0, visibleCount)
	for _, h := range hosts[:visibleCount] {
		rows = append(rows, renderHostRow(h, widths))
	}
	return strings.Join(rows, "\n")
}
