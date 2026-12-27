package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/vbobovoz/ssherpa/internal/host"
)

type BodyData struct {
	Width  int
	Height int
	Title  string
	Hosts  []host.Host
	Cursor int
	Offset int
}

type tableLayout struct {
	contentWidth int
	widths       columnWidths
	headers      string
	rowsHeight   int
}

func AvailableRows(width, height int) int {
	return calculateTableLayout(width, height).rowsHeight
}

func calculateTableLayout(width, height int) tableLayout {
	frameWidth, frameHeight := frameStyle.GetFrameSize()
	contentWidth := width - frameWidth
	if contentWidth <= 0 || height <= frameHeight {
		return tableLayout{}
	}
	widths := calculateColumnWidths(width, contentWidth)
	headers := renderColumnHeaders(widths)
	return tableLayout{
		contentWidth: contentWidth,
		widths:       widths,
		headers:      headers,
		rowsHeight:   max(0, height-frameHeight-lipgloss.Height(headers)),
	}
}

func RenderBody(data BodyData) string {
	table := calculateTableLayout(data.Width, data.Height)
	total := len(data.Hosts)
	start := max(0, min(data.Offset, total-table.rowsHeight))
	end := min(total, start+table.rowsHeight)
	rangeLabel := ""
	if table.rowsHeight > 0 && total > table.rowsHeight {
		rangeLabel = fmt.Sprintf("%d–%d of %d", start+1, end, total)
	}
	border := borderWithTitle(data.Title, rangeLabel, table.contentWidth)
	content := table.headers
	if table.rowsHeight > 0 {
		var rows string
		if len(data.Hosts) == 0 {
			rows = renderEmptyState(table.contentWidth, table.rowsHeight)
		} else {
			rows = renderHostRows(data.Hosts[start:end], table.widths, table.rowsHeight, data.Cursor-start)
		}
		content = lipgloss.JoinVertical(lipgloss.Left, table.headers, rows)
	}

	return frameStyle.
		Width(data.Width - frameStyle.GetHorizontalMargins()).
		Height(data.Height - frameStyle.GetVerticalMargins()).
		Border(border).
		Render(content)
}

func renderEmptyState(width, height int) string {
	title := emptyTitleStyle.Render("No connections yet")
	description := emptyDescriptionStyle.Render("Press 'a' to add a host")
	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		description,
	)

	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		lipgloss.NewStyle().MaxHeight(height).Render(content),
	)
}

func borderWithTitle(title, rangeLabel string, width int) lipgloss.Border {
	border := frameStyle.GetBorderStyle()
	prefix := border.Top + " " + title + " "
	prefixWidth := lipgloss.Width(prefix)

	if title == "" || prefixWidth >= width {
		return border
	}

	remainingWidth := width - prefixWidth

	suffix := " " + rangeLabel + " " + border.Top
	if rangeLabel == "" || lipgloss.Width(suffix) >= remainingWidth {
		suffix = ""
	}
	border.Top = prefix + strings.Repeat(border.Top, remainingWidth-lipgloss.Width(suffix)) + suffix

	return border
}
