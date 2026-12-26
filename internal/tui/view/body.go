package view

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type BodyData struct {
	Width  int
	Height int
	Title  string
}

func RenderBody(data BodyData) string {
	frameWidth, frameHeight := frameStyle.GetFrameSize()

	contentWidth := data.Width - frameWidth
	contentHeight := data.Height - frameHeight

	border := borderWithTitle(data.Title, contentWidth)
	widths := calculateColumnWidths(data.Width, contentWidth)
	headers := renderColumnHeaders(widths)
	emptyHeight := max(0, contentHeight-lipgloss.Height(headers))
	content := lipgloss.JoinVertical(lipgloss.Left, headers, renderEmptyState(contentWidth, emptyHeight))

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
		content,
	)
}

func borderWithTitle(title string, width int) lipgloss.Border {
	border := frameStyle.GetBorderStyle()
	prefix := border.Top + " " + title + " "
	prefixWidth := lipgloss.Width(prefix)

	if title == "" || prefixWidth >= width {
		return border
	}

	remainingWidth := width - prefixWidth

	border.Top = prefix + strings.Repeat(border.Top, remainingWidth)

	return border
}
