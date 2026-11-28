package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Role is a part of the screen with a colour of its own, which the config
// file can set.
type Role int

// The roles, in the order the config file lists them.
const (
	RoleText Role = iota
	RoleStrong
	RoleMuted
	RoleBorder
	RoleFocus
	RoleSelection
	RoleSelectionMuted
	RoleBar
	RoleModal
	RoleField
	RoleCode
	RoleBranch
	RoleCategory
	RoleGit
	RoleError
	RolePriorityHigh
	RolePriorityMedium
	RolePriorityLow
	// RoleCount is how many roles there are, rather than a role.
	RoleCount
)

// roles describes each role: its key in the config file, what it colours,
// and its colours without one.
var roles = [RoleCount]struct {
	key, about string
	colors     ColorPair
}{
	RoleText:           {"text", "Body text", hexPair("#1F2933", "#DCE4EF")},
	RoleStrong:         {"strong", "Task titles", hexPair("#111827", "#FFFFFF")},
	RoleMuted:          {"muted", "Secondary text, and done tasks", hexPair("#5B6778", "#8190A5")},
	RoleBorder:         {"border", "Panel borders", hexPair("#A0AEC0", "#526177")},
	RoleFocus:          {"focus", "Titles, keys and the borders of forms", hexPair("#B7791F", "#F4D35E")},
	RoleSelection:      {"selection", "The selected row's background", hexPair("#C3DAFE", "#2457A6")},
	RoleSelectionMuted: {"selection-muted", "Done and greyed-out text on the selected row", hexPair("#4A5568", "#B6C2D3")},
	RoleBar:            {"bar", "The header's and status bars' background", hexPair("#E2E8F0", "#17253A")},
	RoleModal:          {"modal", "The background of forms and help", hexPair("#F7FAFC", "#111E2F")},
	RoleField:          {"field", "Text fields, and the background of inline code", hexPair("#E6ECF3", "#1D2C42")},
	RoleCode:           {"code", "Inline code", hexPair("#B02A73", "#F5A3C7")},
	RoleBranch:         {"branch", "Branch names, and \"Done\"", hexPair("#2F855A", "#80C99B")},
	RoleCategory:       {"category", "Category names", hexPair("#6B46C1", "#B7A4EB")},
	RoleGit:            {"git", "The Git icon", hexPair("#C2410C", "#F05032")},
	RoleError:          {"error", "Errors, and branches Git doesn't have", hexPair("#C53030", "#F07777")},
	RolePriorityHigh:   {"priority-high", "High priority, and todo-system levels of zeros", hexPair("#C53030", "#F07777")},
	RolePriorityMedium: {"priority-medium", "Medium priority, and the other todo-system levels", hexPair("#B7791F", "#F4D35E")},
	RolePriorityLow:    {"priority-low", "Low priority", hexPair("#0E7490", "#7DCFDF")},
}

// String is r's key in the config file, such as "priority-high".
func (r Role) String() string { return roles[r].key }

// About says what r colours, as the config file's comment on it does.
func (r Role) About() string { return roles[r].about }

// Palette has a colour for each role, for a light and a dark background.
type Palette [RoleCount]ColorPair

// ColorPair is a colour for a light terminal background and one for a dark.
type ColorPair struct {
	Light, Dark color.Color
}

// hexPair is the pair of colours given in hex, such as "#1F2933".
func hexPair(light, dark string) ColorPair {
	return ColorPair{Light: lipgloss.Color(light), Dark: lipgloss.Color(dark)}
}

// defaultPalette is each role's colours without a config file.
func defaultPalette() Palette {
	var p Palette
	for r := range RoleCount {
		p[r] = roles[r].colors
	}
	return p
}
