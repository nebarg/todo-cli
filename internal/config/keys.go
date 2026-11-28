package config

import (
	"slices"

	"github.com/nebarg/todo-cli/internal/ui"
)

// roleNamed is the colour role a key sets, as ui.Role's String names it.
func roleNamed(key string) (ui.Role, bool) {
	for r := range ui.RoleCount {
		if r.String() == key {
			return r, true
		}
	}
	return 0, false
}

// iconKey is a setting for one icon, overriding the icon set's.
type iconKey struct {
	name  string
	about string
	field func(*ui.Icons) *string
}

var iconKeys = []iconKey{
	{"icon-git", "Before the current branch in the header", func(i *ui.Icons) *string { return &i.Git }},
	{"icon-branch", "Before a branch name", func(i *ui.Icons) *string { return &i.Branch }},
	{"icon-done", "A done task", func(i *ui.Icons) *string { return &i.Done }},
	{"icon-priority", "An open task with a priority, in its priority's colour", func(i *ui.Icons) *string { return &i.Priority }},
	{"icon-no-priority", "An open task without a priority", func(i *ui.Icons) *string { return &i.NoPriority }},
	{"icon-group", "A category, branch or heading that holds tasks", func(i *ui.Icons) *string { return &i.Group }},
	{"icon-details", "After a task that has details", func(i *ui.Icons) *string { return &i.Details }},
	{"icon-warning", "A branch Git doesn't have", func(i *ui.Icons) *string { return &i.Warning }},
	{"icon-no-level", "A TODO comment without a todo-system level", func(i *ui.Icons) *string { return &i.NoLevel }},
}

// iconsKey picks one of iconSets.
const iconsKey = "icons"

// defaultIconSet is the icon set without an icons setting: the default
// appearance's, which needs a Nerd Font.
const defaultIconSet = "nerd"

// iconSet is a set of icons an icons setting picks by name.
type iconSet struct {
	name  string
	icons ui.Icons
}

// iconSets are the icon sets, in the order the defaults list them.
var iconSets = []iconSet{
	{defaultIconSet, ui.DefaultAppearance().Icons},
	{"unicode", ui.Icons{Git: "◆", Branch: "⎇", Done: "✓", Priority: "●", NoPriority: "○", Group: "▸", Details: "›", Warning: "⚠", NoLevel: "·"}},
	{"ascii", ui.Icons{Git: "*", Branch: "~", Done: "x", Priority: "*", NoPriority: "o", Group: ">", Details: ">", Warning: "!", NoLevel: "."}},
}

// findIconSet is the icon set called name.
func findIconSet(name string) (ui.Icons, bool) {
	i := slices.IndexFunc(iconSets, func(s iconSet) bool { return s.name == name })
	if i < 0 {
		return ui.Icons{}, false
	}
	return iconSets[i].icons, true
}
