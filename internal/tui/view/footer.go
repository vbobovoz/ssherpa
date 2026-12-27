package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

const tagline = "Your guide to SSH hosts, right in the terminal."

type FooterData struct {
	Width      int
	Mode       string
	Username   string
	Hostname   string
	Agent      string
	Vault      string
	Cursor     int
	HostsCount int
}

func RenderFooter(data FooterData) string {
	return lipgloss.JoinVertical(lipgloss.Left, renderStatusLine(data), renderCommandLine())
}

func renderStatusLine(data FooterData) string {
	mode := modeStyle.Render(data.Mode)
	identity := footerUsernameStyle.Render(data.Username) + "@" + footerHostnameStyle.Render(data.Hostname)
	agent := agentVaultStyle.Render("Agent: " + data.Agent)
	vault := agentVaultStyle.Render("Vault: " + data.Vault)
	separator := separatorStyle.Render("│")
	selected := min(data.Cursor+1, data.HostsCount)
	counter := blockStyleBottomRight.Render(fmt.Sprintf("%d/%d", selected, data.HostsCount))

	available := data.Width - lipgloss.Width(counter) - 1
	for _, size := range []int{indentSize, 1} {
		gap := strings.Repeat(" ", size)
		left := strings.Join([]string{mode, identity, separator, agent, separator, vault}, gap)
		if lipgloss.Width(left) <= available {
			return joinSpaceBetween(data.Width, left, counter)
		}
	}

	limit := max(1, available-lipgloss.Width(mode)-1)
	left := mode + " " + lipgloss.NewStyle().MaxWidth(limit).Render(identity)
	return joinSpaceBetween(data.Width, left, counter)
}

func renderCommandLine() string {
	return taglineStyle.Render(tagline)
}
