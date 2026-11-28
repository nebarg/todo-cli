package config

import (
	"slices"

	"github.com/nebarg/todo-cli/internal/ui"
)

// colorKey is a setting for one colour of the palette.
type colorKey struct {
	name  string
	about string
	field func(*ui.Palette) *ui.ColorPair
}

var colorKeys = []colorKey{
	{"text", "Body text", func(p *ui.Palette) *ui.ColorPair { return &p.Text }},
	{"strong", "Task titles", func(p *ui.Palette) *ui.ColorPair { return &p.Strong }},
	{"muted", "Secondary text, and done tasks", func(p *ui.Palette) *ui.ColorPair { return &p.Muted }},
	{"border", "Panel borders", func(p *ui.Palette) *ui.ColorPair { return &p.Border }},
	{"focus", "Titles, keys and the borders of forms", func(p *ui.Palette) *ui.ColorPair { return &p.Focus }},
	{"selection", "The selected row's background", func(p *ui.Palette) *ui.ColorPair { return &p.Selection }},
	{"selection-muted", "Done and greyed-out text on the selected row", func(p *ui.Palette) *ui.ColorPair { return &p.SelectionMuted }},
	{"bar", "The header's and status bars' background", func(p *ui.Palette) *ui.ColorPair { return &p.Bar }},
	{"modal", "The background of forms and help", func(p *ui.Palette) *ui.ColorPair { return &p.Modal }},
	{"field", "Text fields, and the background of inline code", func(p *ui.Palette) *ui.ColorPair { return &p.Field }},
	{"code", "Inline code", func(p *ui.Palette) *ui.ColorPair { return &p.Code }},
	{"branch", "Branch names, and \"Done\"", func(p *ui.Palette) *ui.ColorPair { return &p.Branch }},
	{"category", "Category names", func(p *ui.Palette) *ui.ColorPair { return &p.Category }},
	{"git", "The Git icon", func(p *ui.Palette) *ui.ColorPair { return &p.Git }},
	{"error", "Errors, and branches Git doesn't have", func(p *ui.Palette) *ui.ColorPair { return &p.Error }},
	{"priority-high", "High priority, and todo-system levels of zeros", func(p *ui.Palette) *ui.ColorPair { return &p.PriorityHigh }},
	{"priority-medium", "Medium priority, and the other todo-system levels", func(p *ui.Palette) *ui.ColorPair { return &p.PriorityMedium }},
	{"priority-low", "Low priority", func(p *ui.Palette) *ui.ColorPair { return &p.PriorityLow }},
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
