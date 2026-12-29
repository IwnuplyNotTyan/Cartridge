package ui

import (
	"fmt"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/exp/charmtone"

	"cartridge/internal/i18n"
)

// View: layout and rendering of the browser columns.
const (
	PaneConsoles Pane = iota
	PaneGames
	PaneMeta
)

func (m Model) helpView() string { return m.help.View(m.keys) }

func (m Model) helpHeight() int {
	if !m.showHelp {
		return 0
	}
	return max(lipgloss.Height(m.helpView()), 1)
}

// searchHeight reserves one row for the live search input line.
func (m Model) searchHeight() int {
	if m.searching {
		return 1
	}
	return 0
}

// renderSearch draws the one-line search input above the info bar:
// "/query▊", or a dim hint while empty.
func (m Model) renderSearch() string {
	w := m.contentW()
	text := "/" + string(m.searchBuf) + "▊"
	if len(m.searchBuf) == 0 {
		text += " " + infoStyle.Render(i18n.T("search.hint"))
	}
	return fit(text, w)
}

// contentW/H is the drawable area inside the outer window gap.
func (m Model) contentW() int {
	w := m.width
	if w <= 0 {
		w = 120
	}
	return max(w-2*appGap, 20)
}

func (m Model) contentH() int {
	h := m.height
	if h <= 0 {
		h = 30
	}
	return max(h-2*appGap, 10)
}

func (m Model) bodyH() int {
	return max(m.contentH()-1-m.helpHeight()-m.searchHeight(), 5) // single info-bar line, no slack
}

// Column breakpoints on content width: three panes fit comfortably,
// two panes share the space, one pane takes it all.
const (
	threeColMin = 90
	twoColMin   = 56
)

// visiblePanes returns the panes to draw for the current width and focus.
// Half screens keep consoles+games on the left side and games+metadata
// once a game is in play (games/meta focus); tiny screens show only the
// focused pane. The focused pane is always visible.
func (m Model) visiblePanes() []Pane {
	w := m.contentW()
	if w >= threeColMin {
		return []Pane{PaneConsoles, PaneGames, PaneMeta}
	}
	if w >= twoColMin {
		if m.focus == PaneConsoles {
			return []Pane{PaneConsoles, PaneGames}
		}
		return []Pane{PaneGames, PaneMeta}
	}
	return []Pane{m.focus}
}

// layout splits the content area into column inner widths (no borders,
// columns are separated by divider lines). Hidden panes get width 0.
// Widths account for column padding, so joined rows never overflow.
func (m Model) layout() (cw, gw, mw int) {
	w := m.contentW()
	vis := m.visiblePanes()
	if len(vis) == 3 {
		cw = clamp(w*30/100, 30, 40)
		mw = clamp(w*30/100, 28, 44)
		gw = max(w-cw-mw-2-4, 20) // 2 dividers + padding
		return cw, gw, mw
	}
	if len(vis) == 2 {
		first := clamp(w*38/100, 24, 40)
		second := max(w-first-4, 18) // 1 divider + column padding
		if vis[0] == PaneConsoles {
			return first, second, 0
		}
		return 0, first, second
	}
	// Single pane: keep room for the column padding around it.
	switch vis[0] {
	case PaneConsoles:
		return max(w-1, 10), 0, 0
	case PaneGames:
		return 0, max(w-2, 10), 0
	default:
		return 0, 0, max(w-1, 10)
	}
}

// View implements tea.Model.
// Hovering the settings row swaps the games+metadata panes for the
// settings panel; Enter moves the focus inside, Esc steps back out.
func (m Model) View() tea.View {
	v := m.ui.View(m.width, m.height, m.bloomView())
	v.AltScreen = true
	// Tooltips open on pointer movement; cell motion only reports movement
	// while a mouse button is held in many terminals.
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

// bloomView keeps the existing layout calculations but makes each visible
// pane a Bloom node, so inactive panes can be dimmed independently.
func (m Model) bloomView() bloom.Child {
	if !m.ready || m.runView {
		return bloom.Text(m.renderView()).NoWrap()
	}
	bottom := []bloom.Child{m.bloomBody()}
	if m.searching {
		bottom = append(bottom, bloom.Text(m.renderSearch()).Truncate())
	}
	if m.showHelp {
		bottom = append(bottom, bloom.Text(m.renderHelp()).NoWrap())
	}
	bottom = append(bottom, bloom.Text(m.renderInfo()).Truncate())
	return bloom.Box(appStyle, bloom.Column(bottom...))
}

// bloomBody lays out the browser columns. The consoles column is the main
// navigation and never dims; games and metadata dim when they are not
// focused. With the settings entry selected, the panel replaces the right
// side and stays dim until the focus moves inside it.
func (m Model) bloomBody() bloom.Child {
	if m.onSettingsRow() {
		return m.bloomSettingsBody()
	}
	cw, gw, mw := m.layout()
	parts := make([]bloom.Child, 0, 5)
	add := func(p Pane, w int, pane bloom.Child) {
		if len(parts) > 0 {
			parts = append(parts, m.bloomSep())
		}
		span := w + 1
		if p == PaneGames {
			span++ // games have left and right padding
		}
		if m.paneDimmed(p) {
			pane = bloom.Transition(1, pane, fx.Dim{Amount: 0.45})
		}
		parts = append(parts, bloom.Fixed(span, pane))
	}
	if cw > 0 {
		add(PaneConsoles, cw, bloom.Text(m.renderConsoles(cw)).NoWrap())
	}
	if gw > 0 {
		add(PaneGames, gw, m.bloomGamesPane(gw))
	}
	if mw > 0 {
		if len(parts) > 0 {
			parts = append(parts, m.bloomSep())
		}
		meta := m.bloomMetaPane(mw)
		if m.paneDimmed(PaneMeta) {
			meta = bloom.Transition(1, meta, fx.Dim{Amount: 0.45})
		}
		parts = append(parts, bloom.Fixed(mw+1, meta))
	}
	return bloom.Fixed(m.bodyH(), bloom.Row(parts...))
}

// paneDimmed reports whether a pane drawn out of focus gets the bloom dim
// backdrop. The consoles column is the app's main navigation and always
// stays readable, so it never dims.
func (m Model) paneDimmed(p Pane) bool {
	return p != PaneConsoles && m.focus != p
}

// bloomSettingsBody mirrors renderView's settings branch: the consoles stay
// on the left and the settings panel takes the games+metadata space (or the
// whole body on tiny screens). While the panel is only previewed from the
// settings row, bloom dims it; entering it (settActive) draws it bright.
func (m Model) bloomSettingsBody() bloom.Child {
	cw, gw, mw := m.layout()
	sw := gw + mw
	if gw > 0 && mw > 0 {
		sw++ // the panel spans both panes and absorbs one divider
	}
	panel := func(w int, content string) bloom.Child {
		var node bloom.Child = bloom.Text(content).NoWrap()
		if m.settingsDimmed() {
			node = bloom.Transition(1, node, fx.Dim{Amount: 0.45})
		}
		return bloom.Fixed(w, node)
	}
	if cw > 0 && sw > 0 {
		return bloom.Fixed(m.bodyH(), bloom.Row(
			bloom.Fixed(cw+1, bloom.Text(m.renderConsoles(cw)).NoWrap()),
			m.bloomSep(),
			panel(sw+1, m.column(m.renderSettingsLines(sw), sw, 1, 0)),
		))
	}
	// Too narrow for two panes: settings take the whole body.
	w := m.contentW()
	return bloom.Fixed(m.bodyH(), bloom.Row(panel(w, strings.Join(m.renderSettingsLines(w), "\n"))))
}

// settingsDimmed reports whether the settings panel is only previewed from
// the settings row; entering the panel (settActive) draws it bright.
func (m Model) settingsDimmed() bool {
	return !m.settActive
}

// bloomSep draws one column divider spanning the body height.
func (m Model) bloomSep() bloom.Child {
	return bloom.Fixed(1, bloom.Text(sepStyle.Render(strings.TrimSuffix(strings.Repeat("│\n", m.bodyH()), "\n"))).NoWrap())
}

// bloomMetaPane gives every metadata row its own hit target. Truncate keeps
// the pane to one line per field and Bloom unfolds the complete value in a
// tooltip on hover.
func (m Model) bloomMetaPane(w int) bloom.Child {
	rows := make([]bloom.Child, 0, len(m.metaRows))
	for i, r := range m.metaRows {
		if r.sep {
			rows = append(rows, bloom.Fixed(1, nil))
			continue
		}
		if r.kind == "poster" {
			rows = append(rows, bloom.Text("  "+strings.Join(r.lines, "\n  ")).NoWrap().NoTooltip())
			continue
		}
		value := strings.Join(r.lines, " ")
		if r.copy != "" && (r.kind == "kv" || r.kind == "cheats" || r.kind == "mods" || r.kind == "arts") {
			value = r.copy
		}
		if r.kind == "title" || r.kind == "hash" {
			value = r.copy
		}
		line := value
		keyed := false
		switch r.kind {
		case "title":
			line = metaVal.Render(value)
		case "ra-achievement":
			mark := "✗ "
			if strings.HasPrefix(value, "✓ ") {
				mark = "✓ "
			}
			line = lipgloss.NewStyle().Foreground(lipgloss.Color(r.label)).Render(mark) + metaVal.Render(strings.TrimPrefix(strings.TrimPrefix(value, "✓ "), "✗ "))
		case "ra-summary":
			if n := strings.Index(value, "Achievements"); n >= 0 {
				end := n + len("Achievements")
				line = lipgloss.NewStyle().Foreground(dimText).Render(value[:end]) + metaVal.Render(value[end:])
			} else {
				line = metaVal.Render(value)
			}
		case "ra-sync", "ra-heading":
			line = metaKey.Render(value)
		case "id":
			line = metaKey.Render(r.label) + metaID.Render(value)
			keyed = true
		case "hash":
			line = dim(value)
		case "kv", "recipe", "core", "cheats", "mods", "arts", "art":
			line = metaKey.Render(r.label) + metaVal.Render(value)
			keyed = true
		default:
			if r.label != "" {
				line = r.label + ": " + value
			}
		}
		if i == m.metaCur && m.focus == PaneMeta {
			line = "│ " + line
		} else {
			line = "  " + line
		}
		tip := r.copy
		if r.kind == "ra-achievement" {
			tip = strings.TrimPrefix(strings.TrimPrefix(value, "✓ "), "✗ ")
		}
		if tip == "" {
			tip = value
		}
		if keyed {
			prefix := "  "
			if i == m.metaCur && m.focus == PaneMeta {
				prefix = "│ "
			}
			keyNode := bloom.Text(prefix + metaKey.Render(r.label)).NoWrap().HoverStyle(lipgloss.NewStyle().Background(tone(charmtone.Char))).Tooltip(tip)
			valueNode := bloom.Text(valueStyleFor(r, value)).Truncate().Tooltip(tip)
			rows = append(rows, bloom.Row(keyNode, bloom.Fill(valueNode)))
			continue
		}
		rows = append(rows, bloom.Text(line).Truncate().Tooltip(tip))
	}
	content := bloom.Column(rows...)
	title := bloom.Text(titleFor(i18n.T("pane.meta"), m.focus == PaneMeta, w)).Truncate()
	return bloom.Column(title, bloom.Fill(bloom.Scroll(content, m.bloomMetaOffset())))
}

func valueStyleFor(r metaRow, value string) string {
	if r.kind == "id" {
		return metaID.Render(value)
	}
	return metaVal.Render(value)
}

// bloomGamesPane draws the games column from the plain renderGames layout,
// replacing game rows with bloom nodes. The hovered row gets the mouse-only
// launch/favorite chips; every other row keeps the exact plain text so the
// selection mark, star and sticky title stay unchanged.
func (m Model) bloomGamesPane(w int) bloom.Child {
	lines := strings.Split(m.renderGames(w), "\n")
	start, end := m.gamesWindow()
	rows := make([]bloom.Child, 0, len(lines))
	for i, line := range lines {
		idx := start + i - 1
		if i == 0 || idx < start || idx >= end {
			rows = append(rows, bloom.Text(line).NoWrap())
			continue
		}
		row := m.shelf[idx]
		if row.kind != shelfGame {
			rows = append(rows, bloom.Text(line).NoWrap())
			continue
		}
		rows = append(rows, m.bloomGameRow(w, row.game, line))
	}
	return bloom.Column(rows...)
}

// bloomGameRow gives one game row a stable ID and a hover handler. While
// the pointer is on it, the row is rebuilt as [pad|title|▶|gap|★|pad] so the
// chips sit at the right edge; otherwise the plain line is shown untouched.
func (m Model) bloomGameRow(w, game int, plain string) bloom.Child {
	g := m.filtered[game]
	rowID := "game:" + g.ID
	hover := on.Hover(func(over bool) tea.Cmd {
		return func() tea.Msg { return gameHoverMsg{id: g.ID, over: over} }
	})
	if m.hoverGameID != g.ID {
		return bloom.Text(plain).NoWrap().ID(bloom.ID(rowID)).On(hover)
	}

	leftW := w - gameBtnsW
	left := fit("  "+truncate(g.Title, max(leftW-2, 1)), leftW)
	if game == m.gameCur {
		left = styledRow(left)
	}
	favOn := m.favorites.Has(g.ID)
	favGlyph, favTip := gameBtnStarOff, i18n.T("games.tip.favorite")
	if favOn {
		favGlyph, favTip = gameBtnStarOn, i18n.T("games.tip.unfavorite")
	}
	gap := lipgloss.NewStyle()
	if game == m.gameCur {
		gap = selStyle
	}
	pad := bloom.Text(" ").NoWrap()
	return bloom.Row(
		pad,
		bloom.Text(left).NoWrap(),
		gameChip(gameBtnLaunch, false, i18n.T("games.tip.launch"), "launch:"+g.ID),
		bloom.Text(" ").Style(gap),
		gameChip(favGlyph, favOn, favTip, "favorite:"+g.ID),
		pad,
	).ID(bloom.ID(rowID)).On(hover)
}

// gameChip is one borderless 3-cell game row button: the glyph with a cell
// of air on each side, a dark chip background, and a lighter hover style.
func gameChip(glyph string, star bool, tip, id string) bloom.TextNode {
	style := gameBtnStyle
	if star {
		style = gameBtnStarStyle
	}
	return bloom.Text(" " + glyph + " ").Style(style).HoverStyle(gameBtnHoverStyle).Tooltip(tip).ID(bloom.ID(id))
}

// bloomMetaOffset is the first visible metadata line. metaFollowCursor
// already keeps this offset in Bloom's line units (a poster spans several
// lines), so it is passed to Scroll as-is: collapsing it to a row index
// made the pane lag behind a tall poster and lose the cursor below it.
func (m Model) bloomMetaOffset() int {
	return max(m.meta.YOffset(), 0)
}

func (m Model) renderView() string {
	if !m.ready {
		return i18n.T("ui.waiting")
	}
	var body string
	cw, gw, mw := m.layout()
	sep := sepStyle.Render(strings.TrimSuffix(strings.Repeat("│\n", m.bodyH()), "\n"))
	if m.runView {
		// The log screen replaces the columns while a game runs.
		body = m.renderRun()
	} else if m.onSettingsRow() {
		sw := gw + mw
		if gw > 0 && mw > 0 {
			sw++ // absorb one divider: the panel spans both panes
		}
		if cw > 0 && sw > 0 {
			body = lipgloss.JoinHorizontal(lipgloss.Top,
				m.renderConsoles(cw), sep, m.column(m.renderSettingsLines(sw), sw, 1, 0))
		} else {
			// Too narrow for two panes: settings take the whole body.
			body = strings.Join(m.renderSettingsLines(m.contentW()), "\n")
		}
	} else {
		parts := make([]string, 0, 5)
		if cw > 0 {
			if len(parts) > 0 {
				parts = append(parts, sep)
			}
			parts = append(parts, m.renderConsoles(cw))
		}
		if gw > 0 {
			if len(parts) > 0 {
				parts = append(parts, sep)
			}
			parts = append(parts, m.renderGames(gw))
		}
		if mw > 0 {
			if len(parts) > 0 {
				parts = append(parts, sep)
			}
			parts = append(parts, m.renderMetaPane(mw))
		}
		body = lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	}
	var content string
	parts := []string{body}
	if m.searching {
		parts = append(parts, m.renderSearch())
	}
	if m.showHelp {
		parts = append(parts, m.renderHelp())
	}
	parts = append(parts, m.renderInfo())
	content = lipgloss.JoinVertical(lipgloss.Left, parts...)
	return appStyle.Render(content)
}

// column pads plain and pre-styled lines to exactly bodyH rows.
// Lines arrive already fitted to width; padL/padR add air around dividers.
func (m Model) column(lines []string, w, padL, padR int) string {
	_ = w
	l, r := strings.Repeat(" ", padL), strings.Repeat(" ", padR)
	for len(lines) < m.bodyH() {
		lines = append(lines, "")
	}
	for i := range lines {
		lines[i] = l + lines[i] + r
	}
	return strings.Join(lines[:m.bodyH()], "\n")
}

// styledRow highlights a pre-fitted plain row and marks it selected.
func styledRow(plain string) string {
	if len(plain) < 2 {
		return plain
	}
	return curStyle.Render("> ") + selStyle.Render(plain[2:])
}

// barRow marks a pre-fitted plain row with a left accent line instead of "> ".
func barRow(plain string) string {
	if len(plain) < 2 {
		return plain
	}
	return curStyle.Render("│ ") + plain[2:]
}

// styledBarRow highlights a pre-fitted plain row and marks it with a left
// accent line instead of "> ".
func styledBarRow(plain string) string {
	if len(plain) < 2 {
		return plain
	}
	return curStyle.Render("│ ") + selStyle.Render(plain[2:])
}

func (m Model) renderConsoles(w int) string {
	lines := []string{titleFor(i18n.T("pane.consoles"), m.focus == PaneConsoles && !m.settActive, w)}
	// Display order: Home without a count, a --- rule, consoles with
	// counts, another --- rule, the settings entry. Rules are display
	// only; consCur == len(rows) addresses the settings entry.
	// Items come from consoleItems() so the mouse handler maps the
	// same rows (see mouse.go).
	items := m.consoleItems()
	cur := m.consoleCurPos(items)
	visible := max(m.bodyH()-1, 1)
	start := clamp(cur-visible/2, 0, max(len(items)-visible, 0))
	for _, it := range items[start:min(start+visible, len(items))] {
		if it.sep {
			lines = append(lines, sepStyle.Render(fit(strings.Repeat("─", w), w)))
			continue
		}
		if it.hint {
			lines = append(lines, infoStyle.Italic(true).Render(fit("  "+truncate(i18n.T("consoles.empty"), w-2), w)))
			continue
		}
		var plain string
		if it.row == -1 {
			plain = fit("  "+truncate(i18n.T("row.settings"), w-2), w)
			if m.onSettingsRow() {
				plain = styledRow(plain)
			}
		} else {
			r := m.rows[it.row]
			if it.row == 0 {
				// Home is a mode, not a console: no game count.
				plain = fit("  "+truncate(r.Name, w-2), w)
			} else {
				count := fmt.Sprintf("%d", r.Count)
				nameW := max(w-2-1-len(count), 4)
				name := truncate(r.Name, nameW)
				plain = fit("  "+name+strings.Repeat(" ", max(nameW-lipgloss.Width(name)+1, 1))+count, w)
			}
			if it.row == m.consCur {
				plain = styledRow(plain)
			}
		}
		lines = append(lines, plain)
	}
	return m.column(lines, w, 0, 1)
}

// Bookkeeping for the mouse-only game row chips: each chip is three
// cells (" ▶ "), the two chips sit at the right edge with one cell
// between them.
const (
	gameBtnW       = 3
	gameBtnGap     = 1
	gameBtnsW      = gameBtnW*2 + gameBtnGap
	gameBtnLaunch  = "▶"
	gameBtnStarOn  = "★"
	gameBtnStarOff = "☆"
)

func (m Model) renderGames(w int) string {
	title := i18n.T("games.title.all", len(m.filtered))
	if m.consCur < len(m.rows) && m.rows[m.consCur].ID != "all" {
		title = i18n.T("games.title.filter", m.rows[m.consCur].Short, len(m.filtered))
	}
	lines := []string{}
	if len(m.filtered) == 0 {
		if q := strings.TrimSpace(m.activeQuery()); q != "" {
			title = i18n.T("games.title.search", q, len(m.filtered))
		}
		lines = append(lines, titleFor(truncate(title, w), m.focus == PaneGames, w))
		empty := i18n.T("games.empty")
		if strings.TrimSpace(m.activeQuery()) != "" {
			empty = i18n.T("games.empty.search")
		}
		lines = append(lines, infoStyle.Render(fit(empty, w)))
		return m.column(lines, w, 1, 1)
	}
	start, end := m.gamesWindow()
	// The pane title sticks to the topmost visible section with a 2-row
	// delay, so it does not flicker on every boundary; the search filter
	// wins while querying. Flat category lists keep the plain title.
	if q := strings.TrimSpace(m.activeQuery()); q != "" {
		title = i18n.T("games.title.search", q, len(m.filtered))
	} else if label, ok := m.topSection(start, end); ok {
		title = label
	}
	lines = append(lines, titleFor(truncate(title, w), m.focus == PaneGames, w))
	for i := start; i < end; i++ {
		row := m.shelf[i]
		switch row.kind {
		case shelfBlank:
			lines = append(lines, "")
		case shelfHeader:
			lines = append(lines, titleDim.Render(fit(truncate(row.label, w), w)))
		case shelfHint:
			lines = append(lines, infoStyle.Render(fit("  "+truncate(row.label, w-2), w)))
		default:
			g := m.filtered[row.game]
			mark := ""
			if m.favorites.Has(g.ID) {
				mark = " ★"
			}
			plain := fit("  "+truncate(g.Title, w-2-lipgloss.Width(mark))+mark, w)
			if row.game == m.gameCur {
				plain = styledRow(plain)
			}
			lines = append(lines, plain)
		}
	}
	return m.column(lines, w, 1, 1)
}

func (m Model) renderMetaPane(w int) string {
	lines := []string{titleFor(i18n.T("pane.meta"), m.focus == PaneMeta, w)}
	lines = append(lines, strings.Split(m.meta.View(), "\n")...)
	return m.column(lines, w, 1, 0)
}

func dim(s string) string { return infoStyle.Render(s) }

// renderHelp is the bubbles full-help strip right above the bottom bar.
func (m Model) renderHelp() string {
	if !m.showHelp {
		return ""
	}
	return m.help.FullHelpView(m.keys.FullHelp())
}

func (m Model) renderInfo() string {
	w := m.contentW()
	// Full bar with shrinking text budgets while it overflows.
	romB, titleB, statusB := 40, 32, 40
	for {
		left, right := m.barHalves(romB, titleB, statusB)
		if lipgloss.Width(left)+lipgloss.Width(right)+1 <= w {
			return barJoin(w, left, right)
		}
		if romB <= 8 && titleB <= 8 && statusB <= 8 {
			break
		}
		romB, titleB, statusB = max(romB/2, 8), max(titleB/2, 8), max(statusB/2, 8)
	}

	// Compact bar for narrow screens: the middle stats are dropped,
	// the context is truncated to whatever is left.
	brand := brandBadge.Render(" cartridge ")
	helpTxt := i18n.T("bar.help")
	ctxBudget := w - lipgloss.Width(brand) - lipgloss.Width(helpTxt) - 1
	var right string
	if ctxBudget > 4 {
		if m.status != "" {
			right = barStyle.Render(truncate(m.status, ctxBudget))
		} else if g := m.selected(); g != nil {
			sid := g.ShortID()
			if tb := ctxBudget - lipgloss.Width(sid) - 3 - 2; tb >= 4 {
				right = barStyle.Render(sid+" • ") + titleBadge.Render(" "+truncate(g.Title, tb)+" ")
			} else if ctxBudget >= lipgloss.Width(sid) {
				right = barStyle.Render(truncate(sid, ctxBudget))
			}
		}
	}
	help := helpBadge.Render(helpTxt)
	if lipgloss.Width(brand)+1+lipgloss.Width(right)+lipgloss.Width(help) > w {
		// Extreme: even the help badge must shrink to fit.
		help = helpBadge.Render(truncate(helpTxt, max(w-lipgloss.Width(brand)-1-lipgloss.Width(right), 0)))
	}
	return barJoin(w, brand, right+help)
}

// barHalves builds the styled bar halves with shrinking text budgets:
// brand + stats on the left, context + help hint on the right.
func (m Model) barHalves(romB, titleB, statusB int) (string, string) {
	// Весь бар залит серым (barStyle): бейджи остаются цветными модулями,
	// а текст и пустое пространство между ними — на сером фоне.
	left := brandBadge.Render(" cartridge ") +
		barStyle.Render("  "+i18n.T("bar.stats",
			len(m.games), pluralWord(len(m.games), "word.rom"),
			len(m.rows)-1, pluralWord(len(m.rows)-1, "word.console"),
			truncate(m.romDir, romB)))

	var context string
	if m.status != "" {
		context = barStyle.Render(truncate(m.status, statusB))
	} else if g := m.selected(); g != nil {
		context = barStyle.Render(g.ShortID()+" • ") +
			titleBadge.Render(" "+truncate(g.Title, titleB)+" ")
	}
	right := context + helpBadge.Render(i18n.T("bar.help"))
	return left, right
}

// barJoin glues the halves with a grey gap, exactly w cells wide.
func barJoin(w int, left, right string) string {
	gap := max(w-lipgloss.Width(left)-lipgloss.Width(right), 1)
	bar := left + barStyle.Render(strings.Repeat(" ", gap)) + right
	// Добиваем бар серым до полной ширины, чтобы не осталось незакрашенных хвостов.
	if pad := w - lipgloss.Width(bar); pad > 0 {
		bar += barStyle.Render(strings.Repeat(" ", pad))
	}
	return bar
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
