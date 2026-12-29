// Package ra provides a small RetroAchievements API client and disk cache.
package ra

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const endpoint = "https://retroachievements.org/API/API_GetGameInfoAndUserProgress.php"

type Achievement struct {
	ID          int    `json:"ID"`
	Title       string `json:"Title"`
	Description string `json:"Description"`
	Points      int    `json:"Points"`
	BadgeName   string `json:"BadgeName"`
	DateEarned  string `json:"DateEarned"`
}
type Game struct {
	ID           int                    `json:"ID"`
	Title        string                 `json:"Title"`
	Achievements map[string]Achievement `json:"Achievements"`
}
type Snapshot struct {
	GameID    int       `json:"game_id"`
	Game      Game      `json:"game"`
	UpdatedAt time.Time `json:"updated_at"`
}
type Client struct {
	Username, APIKey string
	HTTP             *http.Client
	CacheDir         string
	TTL              time.Duration
}

type ListedGame struct {
	ID     int      `json:"ID"`
	Title  string   `json:"Title"`
	Hashes []string `json:"Hashes"`
}

// BuiltinConsoleIDs maps Cartridge's stable console keys to RA system IDs.
// Values follow RetroAchievements' published system list; config overrides win.
var BuiltinConsoleIDs = map[string]int{
	"nes": 7, "snes": 3, "gb": 4, "gbc": 6, "gba": 5, "genesis": 1,
	"gamegear": 15, "mastersystem": 11, "sega32x": 10, "sg-1000": 33,
	"n64": 2, "fds": 81, "atari2600": 25, "atari7800": 51, "atarilynx": 13, "ngp": 14,
	"pcengine": 8, "ds": 18, "psx": 12, "psp": 41, "gamecube": 16,
	"wii": 19, "dreamcast": 40, "wonderswan": 53, "virtualboy": 28,
}

func ConsoleID(localID string, overrides map[string]int) int {
	if id := overrides[localID]; id > 0 {
		return id
	}
	return BuiltinConsoleIDs[localID]
}

func (c Client) mappingPath(localID string) string {
	return filepath.Join(c.CacheDir, "mapping-"+localID+".json")
}

func (c Client) StoreMapping(localID string, gameID int) error {
	if err := os.MkdirAll(c.CacheDir, 0755); err != nil {
		return err
	}
	b, err := json.Marshal(struct {
		GameID int `json:"game_id"`
	}{gameID})
	if err != nil {
		return err
	}
	return os.WriteFile(c.mappingPath(localID), b, 0600)
}

func (c Client) CachedMapping(localID string) int {
	b, err := os.ReadFile(c.mappingPath(localID))
	if err != nil {
		return 0
	}
	var v struct {
		GameID int `json:"game_id"`
	}
	if json.Unmarshal(b, &v) != nil {
		return 0
	}
	return v.GameID
}

func (c Client) FindMD5(ctx context.Context, consoleID int, md5 string, titles ...string) (int, error) {
	if consoleID <= 0 {
		return 0, fmt.Errorf("RA console ID is not configured")
	}
	path := filepath.Join(c.CacheDir, fmt.Sprintf("console-%d.json", consoleID))
	var games []ListedGame
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &games)
	}
	stale := true
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 30*24*time.Hour && len(games) > 0 {
		stale = false
	}
	if stale && c.APIKey != "" {
		httpc := c.HTTP
		if httpc == nil {
			httpc = &http.Client{Timeout: 20 * time.Second}
		}
		q := url.Values{"i": {fmt.Sprint(consoleID)}, "h": {"1"}, "f": {"1"}, "y": {c.APIKey}}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://retroachievements.org/API/API_GetGameList.php?"+q.Encode(), nil)
		req.Header.Set("User-Agent", "Cartridge/0.1 (RetroAchievements Web API client)")
		req.Header.Set("Accept", "application/json")
		resp, err := httpc.Do(req)
		if err != nil {
			if len(games) == 0 {
				return 0, err
			}
		} else {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var fresh []ListedGame
				if err := json.NewDecoder(resp.Body).Decode(&fresh); err == nil {
					games = fresh
					_ = os.MkdirAll(c.CacheDir, 0755)
					b, _ := json.Marshal(games)
					_ = os.WriteFile(path, b, 0600)
				}
			} else if len(games) == 0 {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
				return 0, fmt.Errorf("RA game list: %s: %s", resp.Status, strings.TrimSpace(string(body)))
			}
		}
	}
	md5 = strings.ToLower(strings.TrimSpace(md5))
	for _, g := range games {
		for _, h := range g.Hashes {
			if strings.EqualFold(h, md5) {
				return g.ID, nil
			}
		}
	}
	if len(titles) > 0 {
		for _, g := range games {
			if MatchTitle(g.Title, titles[0]) {
				return g.ID, nil
			}
		}
	}
	return 0, nil
}

func (c Client) cachePath(id int) string {
	return filepath.Join(c.CacheDir, fmt.Sprintf("%d.json", id))
}

func (c Client) Cached(id int) (Snapshot, bool) {
	var s Snapshot
	b, err := os.ReadFile(c.cachePath(id))
	if err != nil || json.Unmarshal(b, &s) != nil || s.GameID != id {
		return Snapshot{}, false
	}
	return s, true
}
func (c Client) Get(ctx context.Context, id int, refresh bool) (Snapshot, error) {
	path := c.cachePath(id)
	var cached Snapshot
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &cached)
	}
	if !refresh && cached.GameID == id && time.Since(cached.UpdatedAt) < c.TTL {
		return cached, nil
	}
	if c.Username == "" || c.APIKey == "" {
		if cached.GameID == id {
			return cached, nil
		}
		return Snapshot{}, fmt.Errorf("configure RA_USERNAME and RA_API_KEY")
	}
	httpc := c.HTTP
	if httpc == nil {
		httpc = &http.Client{Timeout: 12 * time.Second}
	}
	// RA's current Web API expects g (game ID), u (username), and y (API key).
	v := url.Values{"g": {fmt.Sprint(id)}, "u": {c.Username}, "y": {c.APIKey}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+v.Encode(), nil)
	req.Header.Set("User-Agent", "Cartridge/0.1 (RetroAchievements Web API client)")
	req.Header.Set("Accept", "application/json")
	resp, err := httpc.Do(req)
	if err != nil {
		if cached.GameID == id {
			return cached, nil
		}
		return Snapshot{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if cached.GameID == id {
			return cached, nil
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return Snapshot{}, fmt.Errorf("RA API: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	var game Game
	if err := json.NewDecoder(resp.Body).Decode(&game); err != nil {
		return Snapshot{}, err
	}
	s := Snapshot{GameID: id, Game: game, UpdatedAt: time.Now().UTC()}
	if err := os.MkdirAll(c.CacheDir, 0755); err != nil {
		return s, err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	if err := os.WriteFile(path, b, 0600); err != nil {
		return s, err
	}
	return s, nil
}

func MatchTitle(a, b string) bool {
	normalize := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		var out strings.Builder
		for _, r := range s {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				out.WriteRune(r)
			}
		}
		return out.String()
	}
	return normalize(a) != "" && normalize(a) == normalize(b)
}
