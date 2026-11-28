// Package ui holds the look shared by the dashboard and the file scanner:
// the theme, panels, key hints and list rows.
package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Theme is an Appearance made for the terminal it is drawn on: a colour for
// each role, a glyph for each icon, and the styles built from them. Each
// model keeps its own, and draws with it.
type Theme struct {
	colors  [RoleCount]color.Color
	icons   Icons
	noColor bool // the terminal draws no colour, so Selected uses reverse video

	// Styles for the text the views share.
	TitleStyle        lipgloss.Style
	TaskTitleStyle    lipgloss.Style
	MutedStyle        lipgloss.Style
	SelectedStyle     lipgloss.Style
	SelectedDoneStyle lipgloss.Style
	StatusBarStyle    lipgloss.Style
	StatusStyle       lipgloss.Style
	KeyStyle          lipgloss.Style
}

// Appearance is how the dashboard and the file scanner look on either
// terminal background: the colours, the icons, and the background to pick
// the colours for.
type Appearance struct {
	Colors     Palette
	Icons      Icons
	Background Background
}

// Background is the terminal background an Appearance picks its colours
// for: the one the terminal reports, or light or dark whatever it reports.
type Background int

const (
	BackgroundAuto Background = iota
	BackgroundLight
	BackgroundDark
)

// DefaultAppearance is the look without any choices of the user's.
func DefaultAppearance() Appearance {
	icons, _ := IconSet(DefaultIconSet) // which is always there
	return Appearance{Colors: defaultPalette(), Icons: icons}
}

// Theme is a's theme for the terminal it is drawn on.
func (a Appearance) Theme(term Terminal) Theme {
	light := term.Light
	switch a.Background {
	case BackgroundLight:
		light = true
	case BackgroundDark:
		light = false
	}
	pick := lipgloss.LightDark(!light)
	t := Theme{icons: a.Icons, noColor: term.NoColor}
	for r, pair := range a.Colors {
		t.colors[r] = pick(pair.Light, pair.Dark)
	}
	t.TitleStyle = t.Fg(RoleFocus).Bold(true)
	t.TaskTitleStyle = t.Fg(RoleStrong)
	t.MutedStyle = t.Fg(RoleMuted)
	t.SelectedStyle = t.Selected(t.Fg(RoleStrong))
	t.SelectedDoneStyle = t.Selected(t.Fg(RoleSelectionMuted))
	t.StatusBarStyle = t.Fg(RoleError).Background(t.Color(RoleBar))
	t.StatusStyle = t.Fg(RoleStrong)
	t.KeyStyle = t.Fg(RoleFocus).Bold(true)
	return t
}

// Color is the colour t draws r in.
func (t Theme) Color(r Role) color.Color { return t.colors[r] }

// Icon is the glyph t draws i with.
func (t Theme) Icon(i Icon) string { return t.icons[i] }

// Fg is a style that draws text in r's colour.
func (t Theme) Fg(r Role) lipgloss.Style { return lipgloss.NewStyle().Foreground(t.colors[r]) }

// Selected draws style as the selected row is: on the selection colour, or in
// reverse video on a terminal that draws no colour, where the selection
// would otherwise look like every other row.
func (t Theme) Selected(style lipgloss.Style) lipgloss.Style {
	if t.noColor {
		return style.Reverse(true)
	}
	return style.Background(t.Color(RoleSelection))
}

// OnBackground paints s onto bg. Nested styles end with a full reset, which
// would otherwise let the terminal background show through the rest of the
// line, so bg is re-applied after every reset.
func OnBackground(s string, bg color.Color) string {
	seq := ansi.NewStyle().BackgroundColor(bg).String()
	s = strings.ReplaceAll(s, "\x1b[m", "\x1b[m"+seq)
	s = strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+seq)
	return seq + strings.ReplaceAll(s, "\x1b[49m", seq)
}
