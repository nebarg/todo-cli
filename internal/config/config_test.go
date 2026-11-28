package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/nebarg/todo-cli/internal/ui"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, content string) ui.Appearance {
	t.Helper()
	a, err := Load(writeConfig(t, content))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestColourSettings(t *testing.T) {
	def := ui.DefaultAppearance().Colors.PriorityHigh
	red, blue := lipgloss.Color("#FF0000"), lipgloss.Color("#0000FF")
	for _, c := range []struct {
		name, content string
		want          ui.ColorPair
	}{
		{"one colour for both backgrounds", "priority-high = #FF0000", ui.ColorPair{Light: red, Dark: red}},
		{"lower-case hex", "priority-high = #ff0000", ui.ColorPair{Light: red, Dark: red}},
		{"an ANSI colour", "priority-high = 1", ui.ColorPair{Light: lipgloss.Color("1"), Dark: lipgloss.Color("1")}},
		{"the largest ANSI colour", "priority-high = 255", ui.ColorPair{Light: lipgloss.Color("255"), Dark: lipgloss.Color("255")}},
		{"one for each background", "priority-high = light:#FF0000,dark:#0000FF", ui.ColorPair{Light: red, Dark: blue}},
		{"either order, with spaces", "priority-high = dark: #0000FF , light: #FF0000", ui.ColorPair{Light: red, Dark: blue}},
		{"light only keeps the dark default", "priority-high = light:#FF0000", ui.ColorPair{Light: red, Dark: def.Dark}},
		{"dark only keeps the light default", "priority-high = dark:#0000FF", ui.ColorPair{Light: def.Light, Dark: blue}},
		{"quoted", `priority-high = "#FF0000"`, ui.ColorPair{Light: red, Dark: red}},
		{"no spaces round =", "priority-high=#FF0000", ui.ColorPair{Light: red, Dark: red}},
		{"the last setting wins", "priority-high = #0000FF\npriority-high = #FF0000", ui.ColorPair{Light: red, Dark: red}},
		{"no value is the default", "priority-high = #FF0000\npriority-high =", def},
		{"comments, blank lines, CRLF and a BOM", "\uFEFF# a comment\r\n\r\n   # indented\r\npriority-high = #FF0000\r\n", ui.ColorPair{Light: red, Dark: red}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := load(t, c.content).Colors.PriorityHigh; got != c.want {
				t.Errorf("priority-high = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestEveryColourHasAKey(t *testing.T) {
	var content strings.Builder
	for i, key := range colorKeys {
		content.WriteString(key.name + " = " + strconv.Itoa(i) + "\n")
	}
	colors := reflect.ValueOf(load(t, content.String()).Colors)
	if colors.NumField() != len(colorKeys) {
		t.Fatalf("Palette has %d colours but there are %d keys", colors.NumField(), len(colorKeys))
	}
	defaults := reflect.ValueOf(ui.DefaultAppearance().Colors)
	seen := map[ui.ColorPair]string{}
	for i := range colors.NumField() {
		name := colors.Type().Field(i).Name
		pair := colors.Field(i).Interface().(ui.ColorPair)
		if pair == defaults.Field(i).Interface() {
			t.Errorf("no key sets Palette.%s", name)
		}
		if other, ok := seen[pair]; ok {
			t.Errorf("Palette.%s and Palette.%s are set by the same key", name, other)
		}
		seen[pair] = name
	}
}

func TestIconSettings(t *testing.T) {
	sets := map[string]ui.Icons{}
	for _, s := range iconSets {
		sets[s.name] = s.icons
	}
	withDone := func(icons ui.Icons, done string) ui.Icons {
		icons.Done = done
		return icons
	}
	for _, c := range []struct {
		name, content string
		want          ui.Icons
	}{
		{"the default set", "", ui.DefaultAppearance().Icons},
		{"a set", "icons = ascii", sets["ascii"]},
		{"no value is the default set", "icons = ascii\nicons =", sets["nerd"]},
		{"an icon", "icon-done = √", withDone(sets["nerd"], "√")},
		{"an icon before its set", "icon-done = √\nicons = unicode", withDone(sets["unicode"], "√")},
		{"an icon after its set", "icons = unicode\nicon-done = √", withDone(sets["unicode"], "√")},
		{"the last icon wins", "icon-done = √\nicon-done = +", withDone(sets["nerd"], "+")},
		{"no value is the set's icon", "icons = ascii\nicon-done = √\nicon-done =", sets["ascii"]},
		{"an empty quoted value is the set's icon too", "icons = ascii\nicon-done = √\nicon-done = \"\"", sets["ascii"]},
		{"a quoted space", `icon-done = " "`, withDone(sets["nerd"], " ")},
		{"a #", "icon-done = #", withDone(sets["nerd"], "#")},
		{"a combining accent", "icon-done = e\u0301", withDone(sets["nerd"], "e\u0301")},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := load(t, c.content).Icons; got != c.want {
				t.Errorf("icons = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestEveryIconHasAKey(t *testing.T) {
	var content strings.Builder
	for i, key := range iconKeys {
		content.WriteString(key.name + " = " + string(rune('a'+i)) + "\n")
	}
	icons := reflect.ValueOf(load(t, content.String()).Icons)
	if icons.NumField() != len(iconKeys) {
		t.Fatalf("Icons has %d icons but there are %d keys", icons.NumField(), len(iconKeys))
	}
	defaults := reflect.ValueOf(ui.DefaultAppearance().Icons)
	seen := map[string]string{}
	for i := range icons.NumField() {
		name, icon := icons.Type().Field(i).Name, icons.Field(i).String()
		if icon == defaults.Field(i).String() {
			t.Errorf("no key sets Icons.%s", name)
		}
		if other, ok := seen[icon]; ok {
			t.Errorf("Icons.%s and Icons.%s are set by the same key", name, other)
		}
		seen[icon] = name
	}
}

func TestIconSetsAreOneCellWide(t *testing.T) {
	for _, s := range iconSets {
		icons := reflect.ValueOf(s.icons)
		for i := range icons.NumField() {
			if err := checkIcon(icons.Field(i).String()); err != nil {
				t.Errorf("%s set's %s: %v", s.name, icons.Type().Field(i).Name, err)
			}
		}
	}
}

func TestBadSettingsAreReportedWithTheirLine(t *testing.T) {
	for _, c := range []struct {
		name, line, want string
	}{
		{"an unknown key", "priority-hgih = #FF0000", `unknown key "priority-hgih"`},
		{"a line without =", "priority-high #FF0000", `"priority-high #FF0000" isn't key = value`},
		{"a colour name", "text = red", `text: "red" isn't a colour`},
		{"short hex", "text = #12345", `text: "#12345" isn't a colour`},
		{"bad hex digits", "text = #12345G", `text: "#12345G" isn't a colour`},
		{"an ANSI colour past 255", "text = 256", `text: "256" isn't a colour`},
		{"a negative ANSI colour", "text = -1", `text: "-1" isn't a colour`},
		{"a trailing comment", "text = #FF0000 # red", `text: "#FF0000 # red" isn't a colour`},
		{"an unknown side", "text = dim:#FF0000", `text: "dim:#FF0000" isn't light:COLOUR or dark:COLOUR`},
		{"a side given twice", "text = light:#FF0000,light:#0000FF", "text: light is given twice"},
		{"a bad colour for one side", "text = light:#FF0000,dark:blue", `text: "blue" isn't a colour`},
		{"an unknown icon set", "icons = emoji", `icons: "emoji" isn't an icon set`},
		{"an icon two characters long", "icon-done = ok", `icon-done: "ok" is 2 cells wide; an icon must be 1`},
		{"a wide icon", "icon-done = 界", `icon-done: "界" is 2 cells wide`},
		{"a zero-width icon", "icon-done = \u200b", `icon-done: "\u200b" is 0 cells wide`},
		{"an icon with an escape", "icon-done = \x1b[31mx", "icon-done: \"\\x1b[31mx\" has characters that can't be drawn"},
		{"an icon that isn't UTF-8", "icon-done = \xff", "has characters that can't be drawn"},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := writeConfig(t, "# first line\n"+c.line+"\n")
			_, err := Load(path)
			if err == nil || !strings.HasPrefix(err.Error(), path+":2: ") || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Load = %v, want %s:2: ...%s", err, path, c.want)
			}
		})
	}
}

func TestEveryBadLineIsReported(t *testing.T) {
	path := writeConfig(t, "text = red\nicons = ascii\nbogus = 1\n")
	_, err := Load(path)
	want := path + `:1: text: "red" isn't a colour: want #RRGGBB, or an ANSI colour from 0 to 255` + "\n" + path + `:3: unknown key "bogus"`
	if err == nil || err.Error() != want {
		t.Fatalf("Load = %v, want\n%s", err, want)
	}
}

func TestMissingConfigIsTheDefault(t *testing.T) {
	for _, path := range []string{"", filepath.Join(t.TempDir(), "todo", "config")} {
		if a, err := Load(path); err != nil || a != ui.DefaultAppearance() {
			t.Errorf("Load(%q) = %+v, %v, want the default appearance", path, a, err)
		}
	}
}

func TestUnreadableConfigIsAnError(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil || !strings.HasPrefix(err.Error(), "config: ") {
		t.Fatalf("Load of a directory = %v, want a config error", err)
	}
}

func TestDefaultsReadBackAsTheDefaults(t *testing.T) {
	defaults := Defaults()
	if a := load(t, defaults); a != ui.DefaultAppearance() {
		t.Fatalf("the defaults read back as %+v", a)
	}
	for _, key := range colorKeys {
		if !strings.Contains(defaults, "\n"+key.name+" = ") {
			t.Errorf("the defaults don't set %s", key.name)
		}
	}
	for _, key := range iconKeys {
		if !strings.Contains(defaults, "\n# "+key.name+" = ") {
			t.Errorf("the defaults don't show %s, commented out", key.name)
		}
	}
	// Uncommenting the icons line alone must change the icons.
	if a := load(t, strings.Replace(defaults, "icons = nerd", "icons = ascii", 1)); a.Icons != iconSets[2].icons {
		t.Fatalf("with icons = ascii, the defaults' icons = %+v", a.Icons)
	}
}

func TestPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got, want := Path(), filepath.Join("/xdg", "todo", "config"); got != want {
		t.Errorf("Path = %q, want %q", got, want)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/me")
	if got, want := Path(), filepath.Join("/home/me", ".config", "todo", "config"); got != want {
		t.Errorf("Path = %q, want %q", got, want)
	}
}
