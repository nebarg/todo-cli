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
	for _, key := range colorKeys {
		fmt.Fprintf(&b, "\n# %s\n%s = %s\n", key.about, key.name, formatPair(*key.field(&defaults.Colors)))
	}
	b.WriteString(iconsHeader)
	fmt.Fprintf(&b, "%s = %s\n", iconsKey, defaultIconSet)
	b.WriteString(iconOverridesHeader)
	for _, key := range iconKeys {
		fmt.Fprintf(&b, "\n# %s\n# %s = %s\n", key.about, key.name, *key.field(&defaults.Icons))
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
