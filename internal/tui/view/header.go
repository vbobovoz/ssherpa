package view

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

type HeaderData struct {
	Width       int
	AppName     string
	Version     string
	HostsCount  int
	GroupsCount int
	ViewType    string
}

func RenderHeader(data HeaderData) string {
	return joinSpaceBetween(data.Width, renderHeaderLeft(data), renderHeaderRight())
}

func renderHeaderLeft(data HeaderData) string {
	appInfo := appNameStyle.Render(data.AppName) + " " + versionStyle.Render(data.Version)
	hosts := labelStyle.Render("Hosts:") + " " + valueStyle.Render(strconv.Itoa(data.HostsCount))
	groups := labelStyle.Render("Groups:") + " " + valueStyle.Render(strconv.Itoa(data.GroupsCount))
	view := labelStyle.Render("View:") + "  " + valueStyle.Render(data.ViewType)

	result := lipgloss.JoinVertical(
		lipgloss.Left,
		appInfo,
		"",
		hosts+strings.Repeat(" ", indentSize)+groups,
		view,
	)

	return blockStyleTopLeft.Render(result)
}

func renderHeaderRight() string {
	firstColumn := lipgloss.JoinVertical(
		lipgloss.Left,
		renderShortcut("a", "Add"),
		renderShortcut("d", "Delete"),
		renderShortcut("K", "Install key"),
		renderShortcut(":", "Command"),
	)

	secondColumn := lipgloss.JoinVertical(
		lipgloss.Left,
		renderShortcut("e", "Edit"),
		renderShortcut("f", "Files"),
		renderShortcut("/", "Filter"),
		renderShortcut("?", "Help"),
	)

	result := lipgloss.JoinHorizontal(
		lipgloss.Top,
		firstColumn,
		strings.Repeat(" ", indentSize),
		secondColumn,
	)

	return blockStyleTopRight.Render(result)
}
