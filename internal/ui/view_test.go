package ui

import "testing"

func TestPaneDimmingPolicy(t *testing.T) {
	tests := []struct {
		name  string
		focus Pane
		pane  Pane
		want  bool
	}{
		{"consoles stay bright with consoles focus", PaneConsoles, PaneConsoles, false},
		{"consoles stay bright with games focus", PaneGames, PaneConsoles, false},
		{"consoles stay bright with meta focus", PaneMeta, PaneConsoles, false},
		{"focused games stay bright", PaneGames, PaneGames, false},
		{"inactive games dim", PaneConsoles, PaneGames, true},
		{"focused meta stays bright", PaneMeta, PaneMeta, false},
		{"inactive meta dims", PaneGames, PaneMeta, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Model{focus: tt.focus}
			if got := m.paneDimmed(tt.pane); got != tt.want {
				t.Fatalf("paneDimmed(%v) with focus %v = %v, want %v", tt.pane, tt.focus, got, tt.want)
			}
		})
	}
}

func TestSettingsDimmedUntilFocused(t *testing.T) {
	m := Model{}
	if !m.settingsDimmed() {
		t.Fatal("settings preview must be dimmed")
	}
	m.settActive = true
	if m.settingsDimmed() {
		t.Fatal("active settings must be bright")
	}
}
