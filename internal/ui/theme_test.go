package ui

import (
	"image/color"
	"reflect"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestSelectedUsesReverseVideoWithoutColor(t *testing.T) {
	style := lipgloss.NewStyle().Bold(true)
	colored := DefaultAppearance().Theme(Terminal{})
	if s := colored.Selected(style); s.GetBackground() != colored.ColorSelection || s.GetReverse() || !s.GetBold() {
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
	colors := reflect.ValueOf(&a.Colors).Elem()
	for i := range colors.NumField() {
		colors.Field(i).Set(reflect.ValueOf(ColorPair{
			Light: color.RGBA{R: uint8(i + 1), A: 0xff},
			Dark:  color.RGBA{G: uint8(i + 1), A: 0xff},
		}))
	}
	a.Icons = Icons{Git: "g", Branch: "b", Done: "d", Priority: "p", NoPriority: "n", Group: "r", Details: "e", Warning: "w", NoLevel: "l"}
	return a
}

func TestThemeTakesEachColourForItsBackground(t *testing.T) {
	a := distinctAppearance()
	colors := reflect.ValueOf(a.Colors)
	for _, dark := range []bool{false, true} {
		theme := reflect.ValueOf(a.Theme(Terminal{Light: !dark}))
		for i := range colors.NumField() {
			name := colors.Type().Field(i).Name
			pair := colors.Field(i).Interface().(ColorPair)
			want := pair.Light
			if dark {
				want = pair.Dark
			}
			field := theme.FieldByName("Color" + name)
			if !field.IsValid() {
				t.Fatalf("Theme has no Color%s for Palette.%s", name, name)
			}
			if got := field.Interface(); got != want {
				t.Errorf("dark %v: Color%s = %v, want %v", dark, name, got, want)
			}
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
		{"title", theme.TitleStyle.GetForeground(), a.Colors.Focus.Dark},
		{"muted", theme.MutedStyle.GetForeground(), a.Colors.Muted.Dark},
		{"selected done text", theme.SelectedDoneStyle.GetForeground(), a.Colors.SelectionMuted.Dark},
		{"selected done background", theme.SelectedDoneStyle.GetBackground(), a.Colors.Selection.Dark},
		{"status bar warning", theme.StatusBarStyle.GetForeground(), a.Colors.Error.Dark},
		{"status bar background", theme.StatusBarStyle.GetBackground(), a.Colors.Bar.Dark},
		{"key", theme.KeyStyle.GetForeground(), a.Colors.Focus.Dark},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if theme.Icons != a.Icons {
		t.Errorf("icons = %+v, want %+v", theme.Icons, a.Icons)
	}
}

func TestDefaultAppearanceHasEveryColour(t *testing.T) {
	colors := reflect.ValueOf(DefaultAppearance().Colors)
	for i := range colors.NumField() {
		if pair := colors.Field(i).Interface().(ColorPair); pair.Light == nil || pair.Dark == nil {
			t.Errorf("Palette.%s has no default for both backgrounds: %+v", colors.Type().Field(i).Name, pair)
		}
	}
}
