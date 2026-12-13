package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"cartridge/internal/emulate"
	"cartridge/internal/favorites"
	"cartridge/internal/i18n"
	"cartridge/internal/playtime"
)

// gameBodyY is the body row (0 is the pane title) of the named game in the
// current games window.
func gameBodyY(t *testing.T, m Model, title string) int {
	t.Helper()
	start, end := m.gamesWindow()
	for i := start; i < end; i++ {
		r := m.shelf[i]
		if r.kind == shelfGame && m.filtered[r.game].Title == title {
			return 1 + i - start
		}
	}
	t.Fatalf("game %q is not visible\nshelf: %+v", title, m.shelf)
	return 0
}

// gameCellX is the terminal X of a cell inside the games pane content.
func gameCellX(m Model, contentX int) int {
	cw, _, _ := m.layout()
	return appGap + cw + 4 + contentX
}

func hoverModel(t *testing.T, opts ...Option) Model {
	t.Helper()
	i18n.Set(i18n.En)
	return sizedModel(t, New(sampleGames(), "/x", "/tmp/lib.json", opts...))
}

func TestGameHoverTracksPointer(t *testing.T) {
	m := hoverModel(t)

	out, _ := m.Update(gameHoverMsg{id: "aaa111", over: true})
	m = out.(Model)
	if m.hoverGameID != "aaa111" {
		t.Fatalf("hover enter must store the game, got %q", m.hoverGameID)
	}

	// Leave events for other rows (moving between rows) must not clear it.
	out, _ = m.Update(gameHoverMsg{id: "bbb222", over: false})
	m = out.(Model)
	if m.hoverGameID != "aaa111" {
		t.Fatalf("foreign leave must keep the hover, got %q", m.hoverGameID)
	}

	out, _ = m.Update(gameHoverMsg{id: "aaa111", over: false})
	m = out.(Model)
	if m.hoverGameID != "" {
		t.Fatalf("leave must clear the hover, got %q", m.hoverGameID)
	}
}

func TestGameHoverButtonsRenderOnlyOnHoveredRow(t *testing.T) {
	m := hoverModel(t)
	view := m.View().Content
	for _, glyph := range []string{"▶", "☆"} {
		if strings.Contains(view, glyph) {
			t.Fatalf("%q must not render before hover\n%s", glyph, view)
		}
	}

	m.hoverGameID = "aaa111"
	view = m.View().Content
	if !strings.Contains(view, "▶") || !strings.Contains(view, "☆") {
		t.Fatalf("hovered row must show launch and favorite buttons\n%s", view)
	}
	if strings.Count(view, "▶") != 1 || strings.Count(view, "☆") != 1 {
		t.Fatalf("buttons must show on one row only\n%s", view)
	}

	// Hovering another row moves the buttons; the title stays readable.
	m.hoverGameID = "bbb222"
	view = m.View().Content
	if !strings.Contains(view, "Kirby Mirror") {
		t.Fatalf("hovered title must render\n%s", view)
	}
	if strings.Count(view, "▶") != 1 || strings.Count(view, "☆") != 1 {
		t.Fatalf("buttons must show on the other row only\n%s", view)
	}
}

func TestGameHoverLaunchButtonStartsRun(t *testing.T) {
	play, err := playtime.Load(filepath.Join(t.TempDir(), "playtime.json"))
	if err != nil {
		t.Fatal(err)
	}
	recipes := []emulate.Recipe{{
		Name: "test-nes", Consoles: []string{"nes"},
		Emulator: "true", Args: []string{"{rom}"},
	}}
	m := hoverModel(t, WithRecipes(recipes), WithPlaytime(play))
	m.hoverGameID = "aaa111"

	_, gw, _ := m.layout()
	leftW := gw - gameBtnsW
	x := gameCellX(m, leftW+1) // middle of the launch chip
	y := gameBodyY(t, m, "Battletoads") + appGap
	out, _ := m.Update(mouseClick(x, y))
	m = out.(Model)
	if !m.runView || m.run == nil {
		t.Fatalf("clicking ▶ must launch the game")
	}
}

func TestGameHoverFavoriteButtonToggles(t *testing.T) {
	fav, err := favorites.Load(filepath.Join(t.TempDir(), "favorites.json"))
	if err != nil {
		t.Fatal(err)
	}
	m := hoverModel(t, WithFavorites(fav))
	m.hoverGameID = "aaa111"

	_, gw, _ := m.layout()
	leftW := gw - gameBtnsW
	x := gameCellX(m, leftW+gameBtnW+gameBtnGap+1) // middle of the star chip
	y := gameBodyY(t, m, "Battletoads") + appGap
	out, _ := m.Update(mouseClick(x, y))
	m = out.(Model)
	if !fav.Has("aaa111") {
		t.Fatalf("clicking ☆ must favorite the game")
	}
	if !strings.Contains(m.status, "added to favorites") {
		t.Fatalf("status = %q", m.status)
	}
	if got := m.selected(); got == nil || got.Title != "Battletoads" {
		t.Fatalf("button click must select the game too, got %+v", got)
	}
}

func TestGameHoverTitleClickStillOnlySelects(t *testing.T) {
	m := hoverModel(t)
	m.hoverGameID = "aaa111"

	_, gw, _ := m.layout()
	x := gameCellX(m, gw/2) // title area, left of the buttons
	y := gameBodyY(t, m, "Battletoads") + appGap
	out, _ := m.Update(mouseClick(x, y))
	m = out.(Model)
	if m.runView {
		t.Fatalf("a title click must not launch")
	}
	if got := m.selected(); got == nil || got.Title != "Battletoads" {
		t.Fatalf("title click must select Battletoads, got %+v", got)
	}
}
