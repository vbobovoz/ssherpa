package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestCalculateColumnWidths(t *testing.T) {
	for _, tc := range []struct {
		terminal, content int
		want              columnWidths
	}{
		{60, 56, columnWidths{11, 15, 12, 8, 0, 0}},
		{79, 75, columnWidths{17, 22, 18, 8, 0, 0}},
		{80, 76, columnWidths{16, 16, 11, 8, 13, 0}},
		{99, 95, columnWidths{22, 22, 15, 8, 16, 0}},
		{100, 96, columnWidths{14, 16, 11, 8, 13, 20}},
		{120, 116, columnWidths{18, 20, 14, 8, 16, 26}},
	} {
		got := calculateColumnWidths(tc.terminal, tc.content)
		if got != tc.want {
			t.Errorf("terminal %d: got %+v, want %+v", tc.terminal, got, tc.want)
		}
	}
}

func TestBodyLayout(t *testing.T) {
	for _, size := range []BodyData{
		{Width: 60, Height: 8, Title: "Hosts"},
		{Width: 79, Height: 13, Title: "Hosts"},
		{Width: 80, Height: 13, Title: "Hosts"},
		{Width: 99, Height: 18, Title: "Hosts"},
		{Width: 100, Height: 18, Title: "Hosts"},
		{Width: 120, Height: 23, Title: "Hosts"},
	} {
		body := RenderBody(size)
		if w, h := lipgloss.Width(body), lipgloss.Height(body); w != size.Width || h != size.Height {
			t.Errorf("%+v: got %dx%d", size, w, h)
			continue
		}
		lines := strings.Split(body, "\n")
		header := lines[3]
		for _, label := range []string{"NAME", "ADDRESS", "USER", "PORT"} {
			if !strings.Contains(header, label) {
				t.Errorf("%+v: missing %s in header", size, label)
			}
		}
		if strings.Contains(header, "GROUP") != (size.Width >= 80) ||
			strings.Contains(header, "DESCRIPTION") != (size.Width >= 100) {
			t.Errorf("%+v: unexpected optional columns in %q", size, header)
		}
		if !strings.Contains(body, "No connections yet") || !strings.Contains(body, "Press 'a' to add a host") {
			t.Errorf("%+v: missing empty state", size)
		}
	}
}
