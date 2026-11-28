package ui

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestSelectedUsesReverseVideoWithoutColor(t *testing.T) {
	style := lipgloss.NewStyle().Bold(true)
	colored := DefaultAppearance().Theme(Terminal{})
	if s := colored.Selected(style); s.GetBackground() != colored.Color(RoleSelection) || s.GetReverse() || !s.GetBold() {
		t.Fatalf("with colour, Selected has background %v, reverse %v, bold %v", s.GetBackground(), s.GetReverse(), s.GetBold())
	}
	plain := DefaultAppearance().Theme(Terminal{NoColor: true})
	for name, s := range map[string]lipgloss.Style{"Selected": plain.Selected(style), "SelectedStyle": plain.SelectedStyle, "SelectedDoneStyle": plain.SelectedDoneStyle} {
		if !s.GetReverse() {
			t.Errorf("without colour, %s isn't in reverse video", name)
		}
	}
}

// distinctAppearance has a different colour for every part of the screen
// and background, and icons unlike the defaults.
func distinctAppearance() Appearance {
	var a Appearance
	for r := range a.Colors {
		a.Colors[r] = ColorPair{
			Light: color.RGBA{R: uint8(r + 1), A: 0xff},
			Dark:  color.RGBA{G: uint8(r + 1), A: 0xff},
		}
	}
	a.Icons = Icons{IconGit: "g", IconBranch: "b", IconDone: "d", IconPriorityHigh: "p", IconPriorityMedium: "q", IconPriorityLow: "s", IconNoPriority: "n", IconGroup: "r", IconDetails: "e", IconWarning: "w", IconNoLevel: "l"}
	return a
}

func TestThemeTakesEachColourForItsBackground(t *testing.T) {
	a := distinctAppearance()
	for _, dark := range []bool{false, true} {
		theme := a.Theme(Terminal{Light: !dark})
		for r := range RoleCount {
			want := a.Colors[r].Light
			if dark {
				want = a.Colors[r].Dark
			}
			if got := theme.Color(r); got != want {
				t.Errorf("dark %v: %s = %v, want %v", dark, r, got, want)
			}
		}
	}
}

func TestBackgroundOverridesWhatTheTerminalReports(t *testing.T) {
	for _, c := range []struct {
		background               Background
		terminalLight, wantLight bool
	}{
		{BackgroundAuto, false, false},
		{BackgroundAuto, true, true},
		{BackgroundLight, false, true},
		{BackgroundLight, true, true},
		{BackgroundDark, false, false},
		{BackgroundDark, true, false},
	} {
		a := distinctAppearance()
		a.Background = c.background
		want := a.Colors[RoleText].Dark
		if c.wantLight {
			want = a.Colors[RoleText].Light
		}
		if got := a.Theme(Terminal{Light: c.terminalLight}).Color(RoleText); got != want {
			t.Errorf("background %d on a terminal reporting light %v: text = %v, want %v", c.background, c.terminalLight, got, want)
		}
	}
}

func TestThemeBuildsItsStylesAndIconsFromTheAppearance(t *testing.T) {
	a := distinctAppearance()
	theme := a.Theme(Terminal{})
	for _, c := range []struct {
		name      string
		got, want color.Color
	}{
		{"title", theme.TitleStyle.GetForeground(), a.Colors[RoleFocus].Dark},
		{"muted", theme.MutedStyle.GetForeground(), a.Colors[RoleMuted].Dark},
		{"selected done text", theme.SelectedDoneStyle.GetForeground(), a.Colors[RoleSelectionMuted].Dark},
		{"selected done background", theme.SelectedDoneStyle.GetBackground(), a.Colors[RoleSelection].Dark},
		{"status bar warning", theme.StatusBarStyle.GetForeground(), a.Colors[RoleError].Dark},
		{"status bar background", theme.StatusBarStyle.GetBackground(), a.Colors[RoleBar].Dark},
		{"key", theme.KeyStyle.GetForeground(), a.Colors[RoleFocus].Dark},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if theme.icons != a.Icons {
		t.Errorf("icons = %q, want %q", theme.icons, a.Icons)
	}
}

// TestEveryRoleIsDescribed checks the role table gives every role a key, a
// description and default colours, as one it leaves out isn't a compile
// error but a role with none.
func TestEveryRoleIsDescribed(t *testing.T) {
	keys := map[string]Role{}
	for r := range RoleCount {
		if pair := DefaultAppearance().Colors[r]; r.String() == "" || r.About() == "" || pair.Light == nil || pair.Dark == nil {
			t.Errorf("role %d has key %q, about %q and default colours %+v", int(r), r, r.About(), pair)
		}
		if other, ok := keys[r.String()]; ok {
			t.Errorf("roles %d and %d share the key %q", int(other), int(r), r)
		}
		keys[r.String()] = r
	}
}
