package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRenderSplash(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {60, 17}, {60, 16}, {60, 15}, {30, 8}} {
		w, h := size[0], size[1]
		got := RenderSplash(SplashData{Width: w, Height: h, AppName: "ssherpa", Version: "v1.2.3"})
		if lipgloss.Width(got) != w || lipgloss.Height(got) != h {
			t.Errorf("%dx%d: got %dx%d", w, h, lipgloss.Width(got), lipgloss.Height(got))
		}
		for _, s := range []string{"ssherpa", "v1.2.3", "Loading..."} {
			if !strings.Contains(got, s) {
				t.Errorf("%dx%d: missing %q", w, h, s)
			}
		}
		if w >= 60 && (!strings.Contains(got, tagline) || !strings.Contains(got, "/\\")) {
			t.Errorf("%dx%d: missing landscape or tagline", w, h)
		}
		if w == 80 {
			t.Log("\n" + got)
		}
	}
}

func TestTwinkle(t *testing.T) {
	first := strings.Join(renderLandscape(0), "\n")
	next := strings.Join(renderLandscape(4), "\n")
	if first == next {
		t.Fatal("stars did not change brightness")
	}
	if lipgloss.Width(first) != lipgloss.Width(next) || lipgloss.Height(first) != lipgloss.Height(next) {
		t.Fatal("landscape moved")
	}
}

func TestSplashPeakAlignment(t *testing.T) {
	for _, height := range []int{15, 16, 24} {
		got := RenderSplash(SplashData{Width: 80, Height: height, AppName: "ssherpa", Version: "dev"})
		lines := strings.Split(got, "\n")
		for i, line := range lines {
			before, _, found := strings.Cut(line, "___/")
			if !found {
				continue
			}
			base := lipgloss.Width(before)
			for offset := range 2 {
				row := lines[i-5+offset]
				prefix, _, ok := strings.Cut(row, "/")
				if !ok || lipgloss.Width(prefix) != base+19-offset {
					t.Fatalf("height %d: misaligned peak at row %d", height, offset)
				}
			}
			break
		}
		if !strings.Contains(got, "___/") {
			t.Fatal("missing mountain base")
		}
	}
}
