package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/vbobovoz/ssherpa/internal/host"
)

func TestRenderHostRowsNoSpace(t *testing.T) {
	for _, height := range []int{-1, 0} {
		if got := renderHostRows([]host.Host{{Name: "web"}}, columnWidths{}, height); got != "" {
			t.Errorf("height %d: got %q", height, got)
		}
	}
}

func TestRenderBodyRows(t *testing.T) {
	for _, width := range []int{60, 80, 100} {
		data := BodyData{Width: width, Height: 8, Title: "Hosts"}
		if got := RenderBody(data); !strings.Contains(got, "No connections yet") {
			t.Errorf("width %d: missing empty state", width)
		}
		data.Hosts = []host.Host{{Name: "web-01"}, {Name: "db-02"}, {Name: "cache-03"}}
		for height := 6; height <= 9; height++ {
			data.Height = height
			got := RenderBody(data)
			if w, h := lipgloss.Size(got); w != width || h != height {
				t.Errorf("want %dx%d, got %dx%d", width, height, w, h)
			}
			for i, server := range data.Hosts {
				if strings.Contains(got, server.Name) != (i < height-6) {
					t.Errorf("%dx%d: unexpected visibility of %s", width, height, server.Name)
				}
			}
		}
	}
}
