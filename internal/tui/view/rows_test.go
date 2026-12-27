package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/vbobovoz/ssherpa/internal/host"
)

func TestRenderHostRowsNoSpace(t *testing.T) {
	for _, height := range []int{-1, 0} {
		if got := renderHostRows([]host.Host{{Name: "web"}}, columnWidths{}, height, 0); got != "" {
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

func TestHostRowSelection(t *testing.T) {
	hosts := []host.Host{{Name: "web-01"}, {Name: "сервер日本", Port: 2222, Description: "Описание"}}
	for _, width := range []int{60, 79, 80, 99, 100, 120} {
		w := calculateColumnWidths(width, width-4)
		for cursor := range hosts {
			rows := strings.Split(renderHostRows(hosts, w, 2, cursor), "\n")
			if len(rows) != 2 {
				t.Fatalf("width %d: got %d rows", width, len(rows))
			}
			for i, h := range hosts {
				plain := renderHostRow(h, w, false)
				want := plain
				if i == cursor {
					want = selectedRowStyle.Render(ansi.Strip(plain))
				}
				if rows[i] != want || lipgloss.Width(rows[i]) != width-4 {
					t.Errorf("width %d, cursor %d: unexpected style or width on row %d", width, cursor, i)
				}
			}
		}
	}
}

func TestFooterSelection(t *testing.T) {
	for _, tc := range []struct {
		count, cursor int
		want          string
	}{
		{0, 0, "0/0"}, {6, 0, "1/6"}, {6, 2, "3/6"}, {6, 5, "6/6"},
	} {
		got := RenderFooter(FooterData{Width: 80, HostsCount: tc.count, Cursor: tc.cursor})
		if !strings.Contains(ansi.Strip(got), tc.want) {
			t.Errorf("missing counter %q in %q", tc.want, got)
		}
	}
}

func TestScrolledBody(t *testing.T) {
	data := BodyData{Width: 60, Height: 8, Title: "Hosts", Hosts: []host.Host{{Name: "first"}, {Name: "second"}, {Name: "third"}, {Name: "last"}}, Cursor: 3, Offset: 2}
	got := RenderBody(data)
	plain := ansi.Strip(got)
	if !strings.Contains(plain, " 3–4 of 4 ─╮") || strings.Contains(plain, "second") || !strings.Contains(plain, "third") {
		t.Fatalf("unexpected viewport:\n%s", plain)
	}
	w := calculateColumnWidths(60, 56)
	if !strings.Contains(got, renderHostRow(data.Hosts[3], w, true)) {
		t.Error("last row is not selected")
	}
	if width, height := lipgloss.Size(got); width != 60 || height != 8 {
		t.Errorf("size %dx%d", width, height)
	}
	data.Height = 12
	if strings.Contains(ansi.Strip(RenderBody(data)), " of 4") {
		t.Error("unexpected range when all rows fit")
	}
}
