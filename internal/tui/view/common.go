package view

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const indentSize = 4

func renderShortcut(key, description string) string {
	return keysStyle.Render("<"+key+">") + " " + valueStyle.Render(description)
}

func joinSpaceBetween(width int, left, right string) string {
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	spacerWidth := max(0, width-leftWidth-rightWidth)

	spacer := strings.Repeat(" ", spacerWidth)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		spacer,
		right,
	)
}
