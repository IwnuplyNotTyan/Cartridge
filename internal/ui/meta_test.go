package ui

import (
	"fmt"
	"strings"
	"testing"
)

// TestMetaScrollKeepsCursorVisiblePastPoster reproduces the metadata pane
// getting stuck behind the poster: the poster occupies several rows, and
// scrolling by its row index instead of its line count left the cursor
// below the visible area.
func TestMetaScrollKeepsCursorVisiblePastPoster(t *testing.T) {
	m := sizedModel(t, New(sampleGames(), "/x", "/tmp/lib.json"))
	m.focus = PaneMeta
	rows := []metaRow{
		{kind: "title", lines: []string{"Game"}, copy: "Game"},
		{kind: "poster", lines: make([]string, 12), copy: "/x/poster.png"},
		{sep: true},
	}
	for i := 0; i < 40; i++ {
		value := fmt.Sprintf("value%02d", i)
		rows = append(rows, metaRow{
			kind:  "kv",
			label: fmt.Sprintf("field%02d", i),
			lines: []string{value},
			copy:  value,
		})
	}
	m.metaRows = rows
	m.metaCur = len(rows) - 1
	// The legacy viewport only stores the offset; give it enough content
	// so its clamp does not hide the bug.
	m.meta.SetContent(strings.Repeat("x\n", m.bodyH()+len(rows)+12))
	m.metaFollowCursor(nil, 0)

	view := m.View().Content
	if !strings.Contains(view, "value39") {
		t.Fatalf("cursor row must stay visible after a tall poster\n%s", view)
	}
}
