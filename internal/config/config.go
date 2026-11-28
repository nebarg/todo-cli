// Package config reads the user's config file, which sets the colours and
// icons todo and todo-scan draw with. Like Ghostty's, it is lines of
// key = value, with # starting a comment line.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/ui"
	"github.com/nebarg/todo-cli/internal/xdg"
)

// Path is where the config file is: todo/config in $XDG_CONFIG_HOME, or in
// ~/.config without it. It is "" when neither can be found, as there is
// then no config file.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil && os.Getenv("XDG_CONFIG_HOME") == "" {
		return ""
	}
	return filepath.Join(xdg.ConfigHome(home), "todo", "config")
}

// Load reads the config file at path into the default appearance. Without
// a path, or a file there, it is the default appearance. It reports every
// line it can't use, so one run shows all there is to fix.
func Load(path string) (ui.Appearance, error) {
	if path == "" {
		return ui.DefaultAppearance(), nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return ui.DefaultAppearance(), nil
	}
	if err != nil {
		return ui.Appearance{}, fmt.Errorf("config: %w", err)
	}
	return parse(path, string(data))
}

// iconSetting is an icon key's value, kept until the icon set is known so
// the two can be given in either order.
type iconSetting struct {
	key   iconKey
	value string
}

// settings are what a config file has set so far.
type settings struct {
	colors  ui.Palette
	iconSet string
	icons   []iconSetting // the icons set, each at most once
}

// parse reads the config file called name, whose contents are data.
func parse(name, data string) (ui.Appearance, error) {
	defaults := ui.DefaultAppearance()
	s := settings{colors: defaults.Colors, iconSet: defaultIconSet}
	var errs []error
	for i, line := range strings.Split(strings.TrimPrefix(data, "\uFEFF"), "\n") {
		if err := s.apply(line, defaults.Colors); err != nil {
			errs = append(errs, fmt.Errorf("%s:%d: %w", name, i+1, err))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return ui.Appearance{}, err
	}
	icons, _ := findIconSet(s.iconSet)
	for _, icon := range s.icons {
		*icon.key.field(&icons) = icon.value
	}
	return ui.Appearance{Colors: s.colors, Icons: icons}, nil
}

// apply reads one line of the config file. A setting given again replaces
// the earlier one, and one with no value goes back to the default.
func (s *settings) apply(line string, defaults ui.Palette) error {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}
	name, value, ok := strings.Cut(line, "=")
	if !ok {
		return fmt.Errorf("%q isn't key = value", line)
	}
	name, value = strings.TrimSpace(name), unquote(strings.TrimSpace(value))
	if i := slices.IndexFunc(colorKeys, func(k colorKey) bool { return k.name == name }); i >= 0 {
		key := colorKeys[i]
		pair, err := parsePair(value, *key.field(&defaults))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		*key.field(&s.colors) = pair
		return nil
	}
	if i := slices.IndexFunc(iconKeys, func(k iconKey) bool { return k.name == name }); i >= 0 {
		s.icons = slices.DeleteFunc(s.icons, func(icon iconSetting) bool { return icon.key.name == name })
		if value == "" {
			return nil
		}
		if err := checkIcon(value); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		s.icons = append(s.icons, iconSetting{key: iconKeys[i], value: value})
		return nil
	}
	if name == iconsKey {
		value = cmp.Or(value, defaultIconSet)
		if _, ok := findIconSet(value); !ok {
			return fmt.Errorf("icons: %q isn't an icon set: want nerd, unicode or ascii", value)
		}
		s.iconSet = value
		return nil
	}
	return fmt.Errorf("unknown key %q", name)
}

// unquote takes the double quotes from around a value, which lets an icon
// be a character that would otherwise be trimmed or read as a comment.
func unquote(value string) string {
	if len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}
	return value
}

// parsePair reads a colour setting: one colour for both backgrounds, or
// light:COLOUR,dark:COLOUR, either of which may be left out to keep its
// default. An empty value is the default.
func parsePair(value string, def ui.ColorPair) (ui.ColorPair, error) {
	if value == "" {
		return def, nil
	}
	if !strings.Contains(value, ":") {
		c, err := parseColor(value)
		return ui.ColorPair{Light: c, Dark: c}, err
	}
	pair := def
	var seen []string
	for part := range strings.SplitSeq(value, ",") {
		side, colour, _ := strings.Cut(part, ":")
		side, colour = strings.TrimSpace(side), strings.TrimSpace(colour)
		if side != "light" && side != "dark" {
			return def, fmt.Errorf("%q isn't light:COLOUR or dark:COLOUR", strings.TrimSpace(part))
		}
		if slices.Contains(seen, side) {
			return def, fmt.Errorf("%s is given twice", side)
		}
		seen = append(seen, side)
		c, err := parseColor(colour)
		if err != nil {
			return def, err
		}
		if side == "light" {
			pair.Light = c
		} else {
			pair.Dark = c
		}
	}
	return pair, nil
}

// parseColor reads #RRGGBB or an ANSI colour from 0 to 255. lipgloss reads
// anything else as no colour, or a large number as RGB, so it is checked
// here first.
func parseColor(value string) (color.Color, error) {
	if hex, ok := strings.CutPrefix(value, "#"); ok && len(hex) == 6 && strings.Trim(strings.ToLower(hex), "0123456789abcdef") == "" {
		return lipgloss.Color(value), nil
	}
	if n, err := strconv.ParseUint(value, 10, 8); err == nil {
		return lipgloss.Color(strconv.FormatUint(n, 10)), nil
	}
	return nil, fmt.Errorf("%q isn't a colour: want #RRGGBB, or an ANSI colour from 0 to 255", value)
}

// checkIcon reports why value can't be an icon. Each icon must be one cell
// wide, so marks sharing a column line up, and plain text, so it can't
// carry a terminal escape.
func checkIcon(value string) error {
	if !utf8.ValidString(value) || strings.ContainsFunc(value, unicode.IsControl) {
		return fmt.Errorf("%q has characters that can't be drawn", value)
	}
	if width := ansi.StringWidth(value); width != 1 {
		return fmt.Errorf("%q is %d cells wide; an icon must be 1", value, width)
	}
	return nil
}
