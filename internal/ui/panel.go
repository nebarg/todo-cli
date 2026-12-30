package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Breadcrumb shows where a panel is, with the last part highlighted and a
// muted suffix such as a count after it. The parts are plain text, cleaned as
// CleanDisplay does.
func (t Theme) Breadcrumb(parts []string, suffix string, width int) string {
	last := len(parts) - 1
	var line strings.Builder
	for _, part := range parts[:last] {
		line.WriteString(t.MutedStyle.Render(CleanDisplay(part) + " › "))
	}
	line.WriteString(t.TitleStyle.Render(CleanDisplay(parts[last])))
	if suffix != "" {
		line.WriteString(t.MutedStyle.Render("  " + suffix))
	}
	return ansi.Truncate(line.String(), width, "…")
}

// ContentWidth is how many cells fit across a panel of width.
func ContentWidth(width int) int { return max(1, width-4) }

// ContentHeight is how many lines fit inside a panel of height, leaving
// room for its status bar when it has one.
func ContentHeight(height int, status string) int {
	lines := height - 2
	if status != "" {
		lines--
	}
	return max(1, lines)
}

// Panel draws lines in a bordered box, with status in a bar along the
// bottom when it isn't empty.
func (t Theme) Panel(width, height int, lines []string, status string) string {
	if status != "" {
		contentHeight := ContentHeight(height, status)
		lines = lines[:min(len(lines), contentHeight)]
		for len(lines) < contentHeight {
			lines = append(lines, "")
		}
		innerWidth := ContentWidth(width)
		status = ansi.Truncate(status, max(1, innerWidth-2), "…")
		lines = append(lines, lipgloss.NewStyle().Background(t.Color(RoleBar)).Width(innerWidth).Padding(0, 1).Render(OnBackground(status, t.Color(RoleBar))))
	}
	return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 1).
		Border(lipgloss.RoundedBorder()).BorderForeground(t.Color(RoleBorder)).
		Render(strings.Join(lines, "\n"))
}

// Dialog is the box a dialog is drawn in, with its border in border's colour.
// Text with styles of its own needs OnBackground to keep the box's colour.
func (t Theme) Dialog(border Role) lipgloss.Style {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(t.Color(border)).
		BorderBackground(t.Color(RoleModal)).Background(t.Color(RoleModal))
}
