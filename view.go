package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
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

	header := m.renderHeader()
	footer := m.renderFooter()

	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)
	bodyHeight := max(0, m.height-headerHeight-footerHeight)

	spacer := lipgloss.NewStyle().Height(bodyHeight).Render("")

	result := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		spacer,
		footer,
	)

	v := tea.NewView(result)
	v.AltScreen = true

	return v
}

func (m model) renderHeader() string {
	return joinSpaceBetween(
		m.width,
		m.renderHeaderLeft(),
		m.renderHeaderRight(),
	)
}

func (m model) renderHeaderLeft() string {
	appInfo := appNameStyle.Render(appName) + " " + versionStyle.Render(version)
	hosts := labelStyle.Render("Hosts:") + " " + valueStyle.Render(strconv.Itoa(m.hostsCount))
	groups := labelStyle.Render("Groups:") + " " + valueStyle.Render(strconv.Itoa(m.groupsCount))
	view := labelStyle.Render("View:") + "  " + valueStyle.Render(m.viewType)

	result := lipgloss.JoinVertical(
		lipgloss.Left,
		appInfo,
		"",
		hosts+strings.Repeat(" ", indentSize)+groups,
		view,
	)

	return blockStyleTopLeft.Render(result)
}

func renderShortcut(key, description string) string {
	return keysStyle.Render("<"+key+">") + " " + valueStyle.Render(description)
}

func (m model) renderHeaderRight() string {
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

func (m model) renderFooter() string {
	return lipgloss.JoinVertical(lipgloss.Left, m.renderStatusLine(), m.renderCommandLine())
}

func (m model) renderStatusLine() string {
	mode := modeStyle.Render(m.mode)
	identity := usernameStyle.Render(m.username) + "@" + hostnameStyle.Render(m.hostname)
	agent := agentVaultStyle.Render("Agent: " + m.agent)
	vault := agentVaultStyle.Render("Vault: " + m.vault)
	separator := separatorStyle.Render("│")
	counter := blockStyleBottomRight.Render(fmt.Sprintf("%d/%d", m.selectedNumber, m.hostsCount))

	// Tighten the gaps before hiding the optional indicators.
	available := m.width - lipgloss.Width(counter) - 1
	for _, size := range []int{indentSize, 1} {
		gap := strings.Repeat(" ", size)
		left := strings.Join([]string{mode, identity, separator, agent, separator, vault}, gap)
		if lipgloss.Width(left) <= available {
			return joinSpaceBetween(m.width, left, counter)
		}
	}

	limit := max(1, available-lipgloss.Width(mode)-1)
	left := mode + " " + lipgloss.NewStyle().MaxWidth(limit).Render(identity)
	return joinSpaceBetween(m.width, left, counter)
}

func (m model) renderCommandLine() string {
	return taglineStyle.Render(tagline)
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
