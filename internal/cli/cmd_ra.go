package cli

import (
	"context"
	"crypto/md5" // #nosec G501 -- RetroAchievements identifies ROMs by MD5.
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cartridge/internal/mods"
	"cartridge/internal/ra"

	"github.com/spf13/cobra"
)

func newRACmd() *cobra.Command {
	cmd := &cobra.Command{Use: "achievements <game>", Aliases: []string{"ra"}, Short: "Show RetroAchievements for a library game", Args: cobra.ExactArgs(1)}
	cmd.Flags().Bool("sync", false, "refresh from RetroAchievements")
	cmd.Flags().Bool("json", false, "output JSON")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		a, err := loadApp(cmd)
		if err != nil {
			return err
		}
		g, err := findOneGame(a.games, args[0])
		if err != nil {
			return err
		}
		dir := os.Getenv("XDG_CACHE_HOME")
		if dir == "" {
			h, _ := os.UserHomeDir()
			dir = filepath.Join(h, ".cache")
		}
		dir = filepath.Join(dir, "cartridge", "ra")
		c := ra.Client{Username: a.cfg.RA.Username, APIKey: a.cfg.RA.APIKey, CacheDir: dir, TTL: 24 * time.Hour}
		refresh, _ := cmd.Flags().GetBool("sync")
		id := a.cfg.RA.Games[g.ID]
		if id == 0 {
			if consoleID := ra.ConsoleID(g.ConsoleID, a.cfg.RA.Consoles); consoleID > 0 {
				romBytes, readErr := mods.ReadROMBytes(g.Path, g.Inner)
				if readErr != nil {
					return readErr
				}
				hash := fmt.Sprintf("%x", md5.Sum(romBytes)) // #nosec G401 -- MD5 is required by the RA ROM hash protocol.
				id, err = c.FindMD5(context.Background(), consoleID, hash, g.Title)
				if err != nil {
					return err
				}
				if id > 0 {
					a.cfg.RA.Games[g.ID] = id
				}
			}
		}
		if id <= 0 {
			if ra.ConsoleID(g.ConsoleID, a.cfg.RA.Consoles) <= 0 {
				return fmt.Errorf("no RetroAchievements GameID mapped for %q; add ra.consoles[%q] with the RA system ID (GBA is 5), or set ra.games[%q]", g.Title, g.ConsoleID, g.ID)
			}
			if a.cfg.RA.APIKey == "" {
				return fmt.Errorf("no RA_API_KEY is configured; cannot search RA games for %q", g.Title)
			}
			return fmt.Errorf("no RA game matched %q by ROM MD5 or title in system %d; set ra.games[%q] manually", g.Title, ra.ConsoleID(g.ConsoleID, a.cfg.RA.Consoles), g.ID)
		}
		if err := c.StoreMapping(g.ID, id); err != nil {
			return err
		}
		s, err := c.Get(context.Background(), id, refresh)
		if err != nil {
			return err
		}
		if out, _ := cmd.Flags().GetBool("json"); out {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(s)
		}
		items := make([]ra.Achievement, 0, len(s.Game.Achievements))
		for _, v := range s.Game.Achievements {
			items = append(items, v)
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Title < items[j].Title })
		unlocked, points := 0, 0
		for _, v := range items {
			if v.DateEarned != "" {
				unlocked++
				points += v.Points
			}
		}
		progress := 0
		if len(items) > 0 {
			progress = unlocked * 100 / len(items)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "RetroAchievements — %s\n", s.Game.Title)
		fmt.Fprintf(cmd.OutOrStdout(), "Progress: %d/%d (%d%%) • %d points • Updated %s\n\n", unlocked, len(items), progress, points, s.UpdatedAt.Format(time.RFC3339))
		fmt.Fprintf(cmd.OutOrStdout(), "%-12s %-6s %-38s %s\n", "STATUS", "POINTS", "ACHIEVEMENT", "DESCRIPTION")
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n", strings.Repeat("─", 100))
		for _, v := range items {
			status := "Locked"
			if v.DateEarned != "" {
				status = "Unlocked"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%-12s %-6d %-38.38s %s\n", status, v.Points, strings.TrimSpace(v.Title), strings.TrimSpace(v.Description))
		}
		return nil
	}
	return cmd
}
