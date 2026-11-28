package config

import "github.com/nebarg/todo-cli/internal/ui"

// roleNamed is the colour role a key sets, as ui.Role's String names it.
func roleNamed(key string) (ui.Role, bool) {
	for r := range ui.RoleCount {
		if r.String() == key {
			return r, true
		}
	}
	return 0, false
}

// iconNamed is the icon a key sets, as ui.Icon's String names it.
func iconNamed(key string) (ui.Icon, bool) {
	for i := range ui.IconCount {
		if i.String() == key {
			return i, true
		}
	}
	return 0, false
}

// iconsKey picks a set of icons by name, as ui.IconSet reads it.
const iconsKey = "icons"

// backgroundKey picks the background the colours are for, by one of the
// names in backgrounds.
const backgroundKey = "background"

// defaultBackground is backgroundKey's value without a setting: whatever
// background the terminal reports.
const defaultBackground = "auto"

var backgrounds = map[string]ui.Background{
	defaultBackground: ui.BackgroundAuto,
	"light":           ui.BackgroundLight,
	"dark":            ui.BackgroundDark,
}
