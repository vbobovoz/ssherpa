package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"strings"
	"testing"
)

func TestStartup(t *testing.T) {
	for _, slow := range []bool{false, true} {
		m := New("v1.2.3")
		step := func(msg tea.Msg) tea.Cmd {
			next, cmd := m.Update(msg)
			m = next.(Model)
			return cmd
		}
		step(tea.WindowSizeMsg{Width: 80, Height: 24})
		if m.View().Content != "" {
			t.Fatal("unexpected initial content")
		}
		if slow {
			if step(splashDelayMsg{}) == nil {
				t.Fatal("missing frame timer")
			}
			first := m.View().Content
			if !strings.Contains(first, "Loading...") || !strings.Contains(first, "v1.2.3") {
				t.Fatal("missing splash")
			}
			if step(splashFrameMsg{}) == nil || first == m.View().Content {
				t.Fatal("animation stopped")
			}
			step(tea.WindowSizeMsg{Width: 60, Height: 15})
			if w, h := lipgloss.Size(m.View().Content); w != 60 || h != 15 {
				t.Fatalf("resize: %dx%d", w, h)
			}
		}
		step(identityMsg{username: "alice", hostname: "local"})
		content := m.View().Content
		if !strings.Contains(content, "Hosts") || !strings.Contains(content, "alice") {
			t.Fatal("missing host screen")
		}
		for _, msg := range []tea.Msg{splashDelayMsg{}, splashFrameMsg{}} {
			if step(msg) != nil || content != m.View().Content {
				t.Fatal("stale timer changed ready screen")
			}
		}
	}
}

func TestQuitDuringStartup(t *testing.T) {
	m := New("dev")
	for _, state := range []startupState{waiting, showingSplash} {
		m.startup = state
		for _, key := range []tea.KeyPressMsg{{Code: 'q'}, {Code: 'c', Mod: tea.ModCtrl}} {
			_, cmd := m.Update(key)
			if cmd == nil {
				t.Fatal("missing quit command")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatal("expected quit")
			}
		}
	}
}
