package tui

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestCalculateLayout(t *testing.T) {
	for _, size := range [][2]int{{0, 0}, {59, 20}, {80, 14}, {60, 15}, {80, 24}, {120, 30}} {
		m := New("dev")
		m.width, m.height = size[0], size[1]
		got := m.calculateLayout()
		if m.width < 60 || m.height < 15 {
			if got != (layout{}) {
				t.Errorf("%v: expected empty layout", size)
			}
			continue
		}
		if lipgloss.Height(got.header)+got.bodyHeight+lipgloss.Height(got.footer) != m.height {
			t.Errorf("%v: layout does not fill terminal", size)
		}
		if want := got.bodyHeight - 6; got.rowsHeight != want || got.rowsHeight <= 0 {
			t.Errorf("%v: got %d rows, want %d", size, got.rowsHeight, want)
		}
	}
}
