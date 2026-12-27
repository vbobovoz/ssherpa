package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/vbobovoz/ssherpa/internal/host"
)

func TestNavigationKeys(t *testing.T) {
	for _, tc := range []struct {
		name        string
		key         rune
		start, want int
	}{
		{"j", 'j', 1, 2}, {"down", tea.KeyDown, 1, 2},
		{"k", 'k', 1, 0}, {"up", tea.KeyUp, 1, 0},
		{"g", 'g', 2, 0}, {"home", tea.KeyHome, 2, 0},
		{"G", 'G', 0, 2}, {"end", tea.KeyEnd, 0, 2},
		{"first boundary", 'k', 0, 0}, {"last boundary", 'j', 2, 2},
		{"unbound", 'x', 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Model{startup: ready, hosts: make([]host.Host, 3), cursor: tc.start}
			next, cmd := m.Update(tea.KeyPressMsg{Code: tc.key})
			if cmd != nil {
				t.Fatal("unexpected command")
			}
			if got := next.(Model).cursor; got != tc.want {
				t.Fatalf("cursor = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestNavigationWithoutMovement(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state startupState
		count int
	}{
		{"empty", ready, 0}, {"single", ready, 1}, {"waiting", waiting, 3}, {"splash", showingSplash, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Model{startup: tc.state, hosts: make([]host.Host, tc.count)}
			for _, key := range []rune{'j', 'k', 'g', 'G', tea.KeyDown, tea.KeyUp, tea.KeyHome, tea.KeyEnd} {
				next, _ := m.Update(tea.KeyPressMsg{Code: key})
				if got := next.(Model).cursor; got != 0 {
					t.Errorf("key %v: cursor = %d, want 0", key, got)
				}
			}
		})
	}
}

func TestScrollAndResize(t *testing.T) {
	m := New("dev")
	m.startup = ready
	m.hosts = make([]host.Host, 8)
	m.width, m.height = 80, 24
	fixed := m.height - m.calculateLayout().rowsHeight
	resize := func(rows int) tea.Msg { return tea.WindowSizeMsg{Width: 80, Height: fixed + rows} }
	key := func(k rune) tea.Msg { return tea.KeyPressMsg{Code: k} }
	for i, step := range []struct {
		msg            tea.Msg
		cursor, offset int
	}{
		{resize(3), 0, 0}, {key('j'), 1, 0}, {key('j'), 2, 0}, {key('j'), 3, 1},
		{key('k'), 2, 1}, {key('k'), 1, 1}, {key('k'), 0, 0},
		{key('G'), 7, 5}, {resize(2), 7, 6}, {resize(5), 7, 3},
		{tea.WindowSizeMsg{Width: 40, Height: 10}, 7, 0}, {resize(3), 7, 5},
		{resize(10), 7, 0}, {resize(3), 7, 5}, {key('g'), 0, 0},
	} {
		next, _ := m.Update(step.msg)
		m = next.(Model)
		if m.cursor != step.cursor || m.offset != step.offset {
			t.Fatalf("step %d: cursor/offset = %d/%d, want %d/%d", i, m.cursor, m.offset, step.cursor, step.offset)
		}
	}
}
