package ui

func (m Model) renderRATab(w int) []string {
	lines := []string{sectionStrip("RetroAchievements", w), ""}
	fields := []string{"Username", "Web API key"}
	values := []string{m.raConfig.Username, maskedKey(m.raConfig.APIKey)}
	if m.settEditing {
		values[m.settCur] = string(m.settBuf)
		if m.settCur == 1 {
			values[m.settCur] = "••••••••"
		}
	}
	for i := range fields {
		row := fields[i] + ": " + displayOrDash(values[i])
		if m.settEditing && m.settCur == i {
			value := string(m.settBuf)
			if i == 1 {
				value = "••••••••"
			}
			lines = append(lines, styledRow(editLine("  ", fields[i], value, w)))
		} else if m.settCur == i {
			lines = append(lines, styledRow(fit("  "+truncate(row, w-2), w)))
		} else {
			lines = append(lines, idlePathRow(labelOf(row), valueOf(row), w))
		}
	}
	lines = append(lines, "", infoStyle.Render(fit(truncate("Enter to edit • API key is stored in config.json", w), w)))
	lines = append(lines, infoStyle.Render(fit(truncate("Environment variables RA_USERNAME / RA_API_KEY override these values", w), w)))
	return lines
}
