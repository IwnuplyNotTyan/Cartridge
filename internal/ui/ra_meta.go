package ui

import (
	"context"
	"crypto/md5" // #nosec G501 -- RetroAchievements identifies ROMs by MD5.
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"cartridge/internal/mods"
	"cartridge/internal/ra"
	"cartridge/internal/rom"

	tea "charm.land/bubbletea/v2"
)

func raCacheDir() string {
	d := os.Getenv("XDG_CACHE_HOME")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".cache")
	}
	return filepath.Join(d, "cartridge", "ra")
}

func (m Model) raRows(g rom.Game, width int) []metaRow {
	id := m.raConfig.Games[g.ID]
	c := ra.Client{Username: m.raConfig.Username, APIKey: m.raConfig.APIKey, CacheDir: raCacheDir(), TTL: 24 * time.Hour}
	if id <= 0 {
		id = c.CachedMapping(g.ID)
	}
	rows := []metaRow{{sep: true}}
	if id <= 0 {
		rows = append(rows, metaRow{kind: "ra-summary", lines: []string{"▸ Achievements 0/0 • 0 Points"}, copy: "Show or hide RetroAchievements"})
		if m.raConfig.Username != "" && m.raConfig.APIKey != "" && ra.ConsoleID(g.ConsoleID, m.raConfig.Consoles) > 0 {
			rows = append(rows, metaRow{kind: "ra-sync", lines: wrapSoft("↻ Sync achievements", width), copy: "Sync achievements with RetroAchievements"})
		}
		return rows
	}
	s, ok := c.Cached(id)
	items := make([]ra.Achievement, 0)
	points, unlocked := 0, 0
	if ok {
		items = make([]ra.Achievement, 0, len(s.Game.Achievements))
		for _, a := range s.Game.Achievements {
			items = append(items, a)
			if a.DateEarned != "" {
				unlocked++
				points += a.Points
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Title < items[j].Title })
	}
	rows = append(rows, metaRow{kind: "ra-summary", lines: wrapSoft(fmt.Sprintf("%sAchievements %d/%d • %d Points", map[bool]string{true: "▾ ", false: "▸ "}[m.raOpen], unlocked, len(items), points), width), copy: "Show or hide RetroAchievements"})
	if !ok && !m.raOpen && m.raConfig.Username != "" && m.raConfig.APIKey != "" {
		rows = append(rows, metaRow{kind: "ra-sync", lines: wrapSoft("↻ Sync achievements", width), copy: "Sync achievements with RetroAchievements"})
	}
	if m.raOpen {
		if ok {
			rows = append(rows, metaRow{kind: "ra-sync", lines: wrapSoft("↻ Rescan", width), copy: "Rescan RetroAchievements"})
		} else if m.raConfig.Username != "" && m.raConfig.APIKey != "" {
			rows = append(rows, metaRow{kind: "ra-sync", lines: wrapSoft("↻ Sync achievements", width), copy: "Sync achievements with RetroAchievements"})
		}
		for _, a := range items {
			mark, color := "✗ ", "#e05a5a"
			if a.DateEarned != "" {
				mark, color = "✓ ", "#63c174"
			}
			text := mark + a.Title
			rows = append(rows, metaRow{kind: "ra-achievement", lines: wrapSoft(text, width), copy: a.Title, label: color})
		}
		if !ok && (m.raConfig.Username == "" || m.raConfig.APIKey == "") {
			rows = append(rows, metaRow{lines: []string{"No achievement data cached"}})
		}
	}
	return rows
}

func percent(n, total int) int {
	if total == 0 {
		return 0
	}
	return n * 100 / total
}

func (m *Model) syncRA(g rom.Game) tea.Cmd {
	id := m.raConfig.Games[g.ID]
	c := ra.Client{Username: m.raConfig.Username, APIKey: m.raConfig.APIKey, CacheDir: raCacheDir(), TTL: 24 * time.Hour}
	if id <= 0 {
		id = c.CachedMapping(g.ID)
	}
	return func() tea.Msg {
		var err error
		if id <= 0 {
			consoleID := ra.ConsoleID(g.ConsoleID, m.raConfig.Consoles)
			if consoleID <= 0 {
				return raSyncDoneMsg{gameID: g.ID, err: fmt.Errorf("set ra.consoles[%q] to the RA console ID", g.ConsoleID)}
			}
			romBytes, readErr := mods.ReadROMBytes(g.Path, g.Inner)
			if readErr != nil {
				return raSyncDoneMsg{gameID: g.ID, err: readErr}
			}
			id, err = c.FindMD5(context.Background(), consoleID, fmt.Sprintf("%x", md5.Sum(romBytes)), g.Title) // #nosec G401 -- MD5 is required by the RA ROM hash protocol.
			if err != nil {
				return raSyncDoneMsg{gameID: g.ID, err: err}
			}
			if id <= 0 {
				return raSyncDoneMsg{gameID: g.ID, err: fmt.Errorf("no RA game matched %q by ROM hash or title", g.Title)}
			}
			if err = c.StoreMapping(g.ID, id); err != nil {
				return raSyncDoneMsg{gameID: g.ID, err: err}
			}
		}
		s, err := c.Get(context.Background(), id, true)
		return raSyncDoneMsg{gameID: g.ID, snapshot: s, err: err}
	}
}
