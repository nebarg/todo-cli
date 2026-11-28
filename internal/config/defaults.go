package config

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/nebarg/todo-cli/internal/ui"
)

const defaultsHeader = `# todo's config file, read by todo and todo-scan from todo/config in
# $XDG_CONFIG_HOME, or ~/.config/todo/config. Each line is key = value, a
# line starting with # is a comment, and a key with no value is its default.
# Every key is shown here at its default.
#
# A colour is #RRGGBB, or an ANSI colour from 0 to 255, where 0 to 15 follow
# your terminal's theme. Give one for both backgrounds, or
# light:COLOUR,dark:COLOUR for each. todo picks the one for your terminal's
# background as it starts.
`

const backgroundHeader = `
# The background the colours are picked for: auto asks the terminal, and
# light or dark uses that background's colours, whatever the terminal says.
`

const iconsHeader = `
# The icon set: nerd needs a Nerd Font for the Git and branch icons, which
# unicode and ascii don't.
`

const iconOverridesHeader = `
# Each icon below, once uncommented, replaces the set's, whichever set it
# is. An icon is one character, one cell wide; put it in double quotes for
# a space. A glyph some fonts draw two cells wide, such as many emoji, can
# still put the rows out of line.
`

// Defaults is a config file of every setting at its default, explained, with
// the icon overrides commented out so the icon set still applies.
func Defaults() string {
	defaults := ui.DefaultAppearance()
	var b strings.Builder
	b.WriteString(defaultsHeader)
	b.WriteString(backgroundHeader)
	fmt.Fprintf(&b, "%s = %s\n", backgroundKey, defaultBackground)
	for r := range ui.RoleCount {
		fmt.Fprintf(&b, "\n# %s\n%s = %s\n", r.About(), r, formatPair(defaults.Colors[r]))
	}
	b.WriteString(iconsHeader)
	fmt.Fprintf(&b, "%s = %s\n", iconsKey, ui.DefaultIconSet)
	b.WriteString(iconOverridesHeader)
	for i := range ui.IconCount {
		fmt.Fprintf(&b, "\n# %s\n# %s = %s\n", i.About(), i, defaults.Icons[i])
	}
	return b.String()
}

// formatPair writes a colour setting as parsePair reads it.
func formatPair(pair ui.ColorPair) string {
	light, dark := formatColor(pair.Light), formatColor(pair.Dark)
	if light == dark {
		return light
	}
	return "light:" + light + ",dark:" + dark
}

func formatColor(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
}
