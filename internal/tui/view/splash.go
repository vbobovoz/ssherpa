package view

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
)

type SplashData struct {
	Frame            int
	Width, Height    int
	AppName, Version string
}

const landscape = `    ·              ✦                  ·
           ✧                       ☾
      ✦                 ·      ✧
               ·                        ✦
  ✧                /\       ✦       ·
        ·         /  \          /\
           /\    /    \        /  \     ✧
     /\   /  \  /      \  /\  /    \   /\
    /  \ /    \/        \/  \/      \ /  \
___/    V                            V    \___`

var spinner = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
var stars = regexp.MustCompile(`[✦✧·]`)
var mountains = renderMountains()

func renderMountains() string {
	mintStyle := lipgloss.NewStyle().Foreground(mint)
	peaks := regexp.MustCompile(`[/\\_V☾]+`)
	return peaks.ReplaceAllStringFunc(landscape, func(part string) string {
		return mintStyle.Render(part)
	})
}

func renderLandscape(frame int) []string {
	index := 0
	art := stars.ReplaceAllStringFunc(mountains, func(star string) string {
		phase := (frame/4 + index*7) % 13
		index++
		if phase == 0 {
			return valueStyle.Render(star)
		}
		if phase == 1 || phase == 12 {
			return labelStyle.Render(star)
		}
		switch star {
		case "✦":
			return valueStyle.Render(star)
		case "✧":
			return labelStyle.Render(star)
		default:
			return versionStyle.Render(star)
		}
	})
	return strings.Split(art, "\n")
}

func RenderSplash(data SplashData) string {
	if data.Width <= 0 || data.Height <= 0 {
		return ""
	}
	rule := separatorStyle.Render("─────────")
	title := rule + "  " + appNameStyle.Render(">_") + " " + valueStyle.Render(data.AppName) + "  " + rule
	version := versionStyle.Render(data.Version)
	status := appNameStyle.Render(string(spinner[data.Frame%len(spinner)])) + "  " + splashStatusStyle.Render("Loading...")
	caption := taglineStyle.PaddingLeft(0).Italic(true).Render(tagline)

	sky := renderLandscape(data.Frame)
	skip := min(2, max(0, len(sky)+7-data.Height))

	rows := append(sky[:2], sky[2+skip:]...)
	art := lipgloss.JoinVertical(lipgloss.Left, rows...)
	block := lipgloss.JoinVertical(lipgloss.Center, art, "", title, version, "", caption, "", status)
	if lipgloss.Width(block) > data.Width || lipgloss.Height(block) > data.Height {
		block = lipgloss.JoinVertical(lipgloss.Center, valueStyle.Render(data.AppName), version, status)
		block = lipgloss.NewStyle().MaxWidth(data.Width).MaxHeight(data.Height).Render(block)
	}
	return lipgloss.Place(data.Width, data.Height, lipgloss.Center, lipgloss.Center, block)
}
