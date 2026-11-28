// Package ui holds the look shared by the dashboard and the file scanner:
// the theme, panels, key hints and list rows.
package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Theme is an Appearance made for a dark or light terminal background: its
// colours for that background, and the styles built from them. Each model
// keeps its own, and draws with it.
type Theme struct {
	// The palette, each colour named for what it draws.
	ColorText           color.Color
	ColorStrong         color.Color
	ColorMuted          color.Color
	ColorBorder         color.Color
	ColorFocus          color.Color
	ColorSelection      color.Color
	ColorSelectionMuted color.Color // done and greyed-out text on the selection
	ColorBar            color.Color
	ColorModal          color.Color
	ColorField          color.Color
	ColorCode           color.Color
	ColorBranch         color.Color
	ColorCategory       color.Color
	ColorGit            color.Color
	ColorError          color.Color // errors, and branches Git doesn't have
	ColorPriorityHigh   color.Color // also todo-system levels of zeros
	ColorPriorityMedium color.Color // also the other todo-system levels
	ColorPriorityLow    color.Color

	Icons Icons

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

// Icons are the glyphs that mark rows and names. Each is one cell wide, so
// marks that share a column line up.
type Icons struct {
	Git        string // before the repository's branch in the header
	Branch     string // before a branch name
	Done       string // a done task
	Priority   string // an open task with a priority, in its priority's colour
	NoPriority string // an open task without a priority
	Group      string // a category, branch or heading that holds tasks
	Details    string // after a task that has details; unlike "…", it isn't a cut-off title
	Warning    string // a branch Git doesn't have
	NoLevel    string // a TODO comment without a todo-system level
}

// nerdIcons need a Nerd Font for the Git and branch icons.
var nerdIcons = Icons{
	Git:        "\ue702", // the Git logo
	Branch:     "\uf418", // the Octicons branch
	Done:       "✓",
	Priority:   "●",
	NoPriority: "○",
	Group:      "▸",
	Details:    "›",
	Warning:    "⚠",
	NoLevel:    "·",
}

// Appearance is how the dashboard and the file scanner look on either
// terminal background: the colours and the icons.
type Appearance struct {
	Colors Palette
	Icons  Icons
}

// Palette has a colour for each part of the screen, for a light and a dark
// background. Theme's colour fields say what each is for.
type Palette struct {
	Text           ColorPair
	Strong         ColorPair
	Muted          ColorPair
	Border         ColorPair
	Focus          ColorPair
	Selection      ColorPair
	SelectionMuted ColorPair
	Bar            ColorPair
	Modal          ColorPair
	Field          ColorPair
	Code           ColorPair
	Branch         ColorPair
	Category       ColorPair
	Git            ColorPair
	Error          ColorPair
	PriorityHigh   ColorPair
	PriorityMedium ColorPair
	PriorityLow    ColorPair
}

// ColorPair is a colour for a light terminal background and one for a dark.
type ColorPair struct {
	Light, Dark color.Color
}

// hexPair is the pair of colours given in hex, such as "#1F2933".
func hexPair(light, dark string) ColorPair {
	return ColorPair{Light: lipgloss.Color(light), Dark: lipgloss.Color(dark)}
}

// DefaultAppearance is the look without any choices of the user's.
func DefaultAppearance() Appearance {
	return Appearance{
		Colors: Palette{
			Text:           hexPair("#1F2933", "#DCE4EF"),
			Strong:         hexPair("#111827", "#FFFFFF"),
			Muted:          hexPair("#5B6778", "#8190A5"),
			Border:         hexPair("#A0AEC0", "#526177"),
			Focus:          hexPair("#B7791F", "#F4D35E"),
			Selection:      hexPair("#C3DAFE", "#2457A6"),
			SelectionMuted: hexPair("#4A5568", "#B6C2D3"),
			Bar:            hexPair("#E2E8F0", "#17253A"),
			Modal:          hexPair("#F7FAFC", "#111E2F"),
			Field:          hexPair("#E6ECF3", "#1D2C42"),
			Code:           hexPair("#B02A73", "#F5A3C7"),
			Branch:         hexPair("#2F855A", "#80C99B"),
			Category:       hexPair("#6B46C1", "#B7A4EB"),
			Git:            hexPair("#C2410C", "#F05032"),
			Error:          hexPair("#C53030", "#F07777"),
			PriorityHigh:   hexPair("#C53030", "#F07777"),
			PriorityMedium: hexPair("#B7791F", "#F4D35E"),
			PriorityLow:    hexPair("#0E7490", "#7DCFDF"),
		},
		Icons: nerdIcons,
	}
}

// Theme is a's theme for the terminal it is drawn on.
func (a Appearance) Theme(term Terminal) Theme {
	pick := func(c ColorPair) color.Color {
		if term.Light {
			return c.Light
		}
		return c.Dark
	}
	p := a.Colors
	t := Theme{
		ColorText:           pick(p.Text),
		ColorStrong:         pick(p.Strong),
		ColorMuted:          pick(p.Muted),
		ColorBorder:         pick(p.Border),
		ColorFocus:          pick(p.Focus),
		ColorSelection:      pick(p.Selection),
		ColorSelectionMuted: pick(p.SelectionMuted),
		ColorBar:            pick(p.Bar),
		ColorModal:          pick(p.Modal),
		ColorField:          pick(p.Field),
		ColorCode:           pick(p.Code),
		ColorBranch:         pick(p.Branch),
		ColorCategory:       pick(p.Category),
		ColorGit:            pick(p.Git),
		ColorError:          pick(p.Error),
		ColorPriorityHigh:   pick(p.PriorityHigh),
		ColorPriorityMedium: pick(p.PriorityMedium),
		ColorPriorityLow:    pick(p.PriorityLow),
		Icons:               a.Icons,
		noColor:             term.NoColor,
	}
	t.TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(t.ColorFocus)
	t.TaskTitleStyle = lipgloss.NewStyle().Foreground(t.ColorStrong)
	t.MutedStyle = lipgloss.NewStyle().Foreground(t.ColorMuted)
	t.SelectedStyle = t.Selected(lipgloss.NewStyle().Foreground(t.ColorStrong))
	t.SelectedDoneStyle = t.Selected(lipgloss.NewStyle().Foreground(t.ColorSelectionMuted))
	t.StatusBarStyle = lipgloss.NewStyle().Foreground(t.ColorError).Background(t.ColorBar)
	t.StatusStyle = lipgloss.NewStyle().Foreground(t.ColorStrong)
	t.KeyStyle = lipgloss.NewStyle().Bold(true).Foreground(t.ColorFocus)
	return t
}

// Selected draws style as the selected row is: on the selection colour, or in
// reverse video on a terminal that draws no colour, where the selection
// would otherwise look like every other row.
func (t Theme) Selected(style lipgloss.Style) lipgloss.Style {
	if t.noColor {
		return style.Reverse(true)
	}
	return style.Background(t.ColorSelection)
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
