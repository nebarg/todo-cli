package ui

import "slices"

// Icon is a glyph that marks rows and names, which the config file can set.
type Icon int

// The icons, in the order the config file lists them.
const (
	IconGit Icon = iota
	IconBranch
	IconDone
	IconPriorityHigh
	IconPriorityMedium
	IconPriorityLow
	IconNoPriority
	IconGroup
	IconDetails
	IconWarning
	IconNoLevel
	// IconCount is how many icons there are, rather than an icon.
	IconCount
)

// DefaultIconSet is the set of icons without a config file, which needs a
// Nerd Font for the Git and branch icons.
const DefaultIconSet = "nerd"

// iconSets are the names of the sets of icons, the default first, in the
// order each icon gives its glyphs.
var iconSets = [...]string{DefaultIconSet, "unicode", "ascii"}

// glyphs are an icon's glyph in each of iconSets.
type glyphs [len(iconSets)]string

// icons describes each icon: its key in the config file, what it marks, and
// its glyph in each set. Each glyph is one cell wide, so marks that share a
// column line up.
var icons = [IconCount]struct {
	key, about string
	glyphs     glyphs
}{
	IconGit:            {"icon-git", "Before the current branch in the header", glyphs{"\ue702", "◇", "*"}}, // the Git logo in a Nerd Font
	IconBranch:         {"icon-branch", "Before a branch name", glyphs{"\uf418", "⎇", "~"}},                 // the Octicons branch in a Nerd Font
	IconDone:           {"icon-done", "A done task", glyphs{"✓", "✓", "x"}},
	IconPriorityHigh:   {"icon-priority-high", "An open task with high priority", glyphs{"▲", "▲", "^"}},
	IconPriorityMedium: {"icon-priority-medium", "An open task with medium priority", glyphs{"◆", "◆", "+"}},
	IconPriorityLow:    {"icon-priority-low", "An open task with low priority", glyphs{"▼", "▼", "-"}},
	IconNoPriority:     {"icon-no-priority", "An open task without a priority", glyphs{"○", "○", "o"}},
	IconGroup:          {"icon-group", "A category, branch or heading that holds tasks", glyphs{"▸", "▸", ">"}},
	IconDetails:        {"icon-details", "After a task that has details", glyphs{"›", "›", ">"}},
	IconWarning:        {"icon-warning", "A branch Git doesn't have", glyphs{"⚠", "⚠", "!"}},
	IconNoLevel:        {"icon-no-level", "A todo comment without a todo-system level", glyphs{"·", "·", "."}},
}

// String is i's key in the config file, such as "icon-done".
func (i Icon) String() string { return icons[i].key }

// About says what i marks, as the config file's comment on it does.
func (i Icon) About() string { return icons[i].about }

// Icons has a glyph for each icon.
type Icons [IconCount]string

// IconSet is the set of icons called name: nerd, unicode or ascii.
func IconSet(name string) (Icons, bool) {
	s := slices.Index(iconSets[:], name)
	if s < 0 {
		return Icons{}, false
	}
	var set Icons
	for i := range IconCount {
		set[i] = icons[i].glyphs[s]
	}
	return set, true
}
