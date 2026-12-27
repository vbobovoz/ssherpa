package view

import "testing"

func TestBorderWithTitle(t *testing.T) {
	base := frameStyle.GetBorderStyle()
	tests := []struct {
		name    string
		title   string
		width   int
		wantTop string
	}{
		{name: "regular title", title: "Hosts", width: 10, wantTop: "─ Hosts ──"},
		{name: "empty title", title: "", width: 10, wantTop: base.Top},
		{name: "long title", title: "Very long title", width: 5, wantTop: base.Top},
		{name: "unicode title", title: "Хосты", width: 12, wantTop: "─ Хосты ────"},
		{name: "zero width", title: "Hosts", width: 0, wantTop: base.Top},
		{name: "exact prefix width", title: "Hosts", width: 8, wantTop: base.Top},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := base
			want.Top = tt.wantTop

			got := borderWithTitle(tt.title, "", tt.width)
			if got != want {
				t.Errorf("borderWithTitle(%q, %d) = %+v, want %+v", tt.title, tt.width, got, want)
			}
		})
	}
}
