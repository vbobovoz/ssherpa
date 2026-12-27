package view

import "charm.land/lipgloss/v2"

var (
	orange = lipgloss.Color("#FF8A3D")
	blue   = lipgloss.Color("#4A90D9")
	mint   = lipgloss.Color("#94F9C3")
	white  = lipgloss.Color("#E6EDF3")
	gray   = lipgloss.Color("#8B949E")
	shadow = lipgloss.Color("#10151D")
)

var (
	appNameStyle = lipgloss.NewStyle().
			Foreground(orange).
			Bold(true)

	versionStyle = lipgloss.NewStyle().
			Foreground(gray)

	labelStyle = lipgloss.NewStyle().
			Foreground(blue)

	valueStyle = lipgloss.NewStyle().
			Foreground(white).
			Bold(true)

	keysStyle = lipgloss.NewStyle().
			Foreground(mint).
			Bold(true)

	blockStyleTopLeft = lipgloss.NewStyle().
				PaddingLeft(1).
				PaddingTop(1)

	blockStyleTopRight = lipgloss.NewStyle().
				PaddingRight(1).
				PaddingTop(1)

	blockStyleBottomRight = lipgloss.NewStyle().
				PaddingRight(1)

	modeStyle = lipgloss.NewStyle().
			Foreground(shadow).
			Background(orange).
			Bold(true).
			Padding(0, 1)

	taglineStyle = lipgloss.NewStyle().
			Foreground(gray).
			PaddingLeft(1)

	footerUsernameStyle = lipgloss.NewStyle().
				Foreground(mint).
				Bold(true)

	footerHostnameStyle = lipgloss.NewStyle().
				Foreground(white)

	separatorStyle = lipgloss.NewStyle().
			Foreground(blue)

	agentVaultStyle = lipgloss.NewStyle().
			Foreground(gray)

	columnHeaderStyle = lipgloss.NewStyle().
				Foreground(mint).
				Bold(true)

	emptyTitleStyle = lipgloss.NewStyle().
			Foreground(white).
			Bold(true)

	emptyDescriptionStyle = lipgloss.NewStyle().
				Foreground(gray)

	frameStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(blue).
			Margin(1)

	splashStatusStyle = lipgloss.NewStyle().
				Foreground(white)

	rowNameStyle = lipgloss.NewStyle().
			Foreground(white).
			Bold(true)

	rowAddressStyle = lipgloss.NewStyle().
			Foreground(blue)

	rowUserStyle = lipgloss.NewStyle().
			Foreground(mint)

	rowPortStyle = lipgloss.NewStyle().
			Foreground(gray)

	rowGroupStyle = lipgloss.NewStyle().
			Foreground(orange)

	rowDescriptionStyle = lipgloss.NewStyle().
				Foreground(gray)

	selectedRowStyle = lipgloss.NewStyle().
				Background(mint).
				Foreground(shadow).
				Bold(true)
)
