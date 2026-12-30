package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/editor"
	"github.com/nebarg/todo-cli/internal/filesui"
	"github.com/nebarg/todo-cli/internal/scan"
	"github.com/nebarg/todo-cli/internal/ui"
)

func scannedModel(t *testing.T) *model {
	t.Helper()
	m := newModel(t.TempDir(), scan.Exclude{}, nil, ui.DefaultAppearance())
	m.Update(filesui.ScannedMsg{Matches: []scan.Match{
		{Path: "app.go", Line: 6, Note: "fix the race", Level: "0"},
		{Path: "app.go", Line: 3, Note: "retry the request"},
		{Path: "ui.css", Line: 9, Note: "split this", Category: "boundary"},
	}})
	return m
}

func keyPress(k string) tea.KeyPressMsg {
	switch k {
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func TestScreensFitTheTerminal(t *testing.T) {
	m := scannedModel(t)
	for _, size := range [][2]int{{120, 35}, {80, 24}, {56, 16}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, page := range []string{"list", "details"} {
			if page == "details" {
				m.Update(keyPress("j"))
				m.Update(keyPress("right"))
			}
			view := m.View().Content
			if w, h := lipgloss.Width(view), lipgloss.Height(view); w != size[0] || h != size[1] {
				t.Errorf("%s at %dx%d is %dx%d", page, size[0], size[1], w, h)
			}
			lines := strings.Split(ansi.Strip(view), "\n")
			if !strings.HasPrefix(lines[0], " todo-scan ") || !strings.HasSuffix(lines[0], "3 todos ") {
				t.Errorf("%s header at %dx%d = %q", page, size[0], size[1], lines[0])
			}
			footer := lines[len(lines)-1]
			if !strings.HasSuffix(footer, "q quit") || strings.Contains(footer, "r rescan") != (page == "list") {
				t.Errorf("%s footer at %dx%d = %q", page, size[0], size[1], footer)
			}
			if page == "details" {
				m.Update(keyPress("left"))
				m.Update(keyPress("k"))
			}
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 50, Height: 10})
	if view := m.View().Content; !strings.Contains(view, "enlarge your terminal") {
		t.Fatalf("a tiny terminal = %q", view)
	}
}

func TestHeaderShortensTheDirectory(t *testing.T) {
	m := newModel("/srv/"+strings.Repeat("deep/", 20)+"project", scan.Exclude{}, nil, ui.DefaultAppearance())
	header := ansi.Strip(m.renderHeader(60))
	if ansi.StringWidth(header) != 60 || !strings.Contains(header, "…") || !strings.Contains(header, "/project") || !strings.HasSuffix(header, "scanning… ") {
		t.Fatalf("header = %q", header)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	if got := displayDir(filepath.Join(home, "Code", "app")); got != filepath.Join("~", "Code", "app") {
		t.Fatalf("displayDir = %q", got)
	}
}

func TestDisplayDirWritesTheHomeDirectoryAsATilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	if got := displayDir(home); got != "~" {
		t.Fatalf("displayDir(%q) = %q, want ~", home, got)
	}
}

func TestKeys(t *testing.T) {
	m := scannedModel(t)
	for _, k := range []string{"q", "ctrl+c"} {
		if _, cmd := m.Update(keyPress(k)); cmd == nil || cmd() != tea.Quit() {
			t.Fatalf("%s did not quit", k)
		}
	}
	m.status = "old"
	_, cmd := m.Update(keyPress("r"))
	if cmd == nil || !m.files.Loading() || m.status != "" {
		t.Fatal("r did not rescan")
	}
	if err := os.Remove(m.dir); err != nil {
		t.Fatal(err)
	}
	_, readErr := os.ReadDir(m.dir)
	m.Update(cmd())
	if want := "Scan failed: " + readErr.Error(); m.status != want {
		t.Fatalf("status = %q, want %q", m.status, want)
	}
	if _, cmd := m.Update(editor.ClosedMsg{Err: fmt.Errorf("exit status 1")}); cmd == nil || m.status != "exit status 1" || !m.files.Loading() {
		t.Fatalf("closing the editor should rescan and report its error: %q", m.status)
	}
	m = scannedModel(t)
	m.Update(keyPress("right"))
	if !strings.Contains(ansi.Strip(m.View().Content), "Files › @boundary") {
		t.Fatalf("right did not reach the browser:\n%s", ansi.Strip(m.View().Content))
	}
}

func TestEditorErrorOutlastsTheRescan(t *testing.T) {
	m := scannedModel(t)
	_, rescan := m.Update(editor.ClosedMsg{Err: fmt.Errorf("exit status 1")})
	m.Update(rescan())
	if m.files.Loading() || m.status != "exit status 1" {
		t.Fatalf("status after the rescan = %q, want the editor's error", m.status)
	}
}

func TestHeaderCountsLevelledTodos(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("// TODO: plain\n// todo0 urgent\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m := newModel(dir, scan.Exclude{}, scan.LevelFilter(true, nil), ui.DefaultAppearance())
	m.Update(m.files.Scan()())
	if header := ansi.Strip(m.renderHeader(80)); !strings.HasSuffix(header, "1 levelled todo ") {
		t.Fatalf("header = %q", header)
	}
}

func TestDetailsStopScrollingAtTheBottomOfTheTerminal(t *testing.T) {
	for _, c := range []struct {
		name   string
		note   string
		resize tea.Msg // nil leaves the terminal at the default size
	}{
		{"the default size", strings.Repeat("word ", 600), nil},
		// The default size has room for this note, so only the smaller terminal needs scrolling.
		{"a resized terminal", strings.Repeat("word ", 150), tea.WindowSizeMsg{Width: 56, Height: 16}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newModel(t.TempDir(), scan.Exclude{}, nil, ui.DefaultAppearance())
			m.Update(filesui.ScannedMsg{Matches: []scan.Match{{Path: "app.go", Line: 6, Note: c.note}}})
			if c.resize != nil {
				m.Update(c.resize)
			}
			m.Update(keyPress("right"))
			for range 100 {
				m.Update(keyPress("j"))
			}
			atBottom := ansi.Strip(m.View().Content)
			m.Update(keyPress("k"))
			if !strings.Contains(atBottom, "Loading preview…") || ansi.Strip(m.View().Content) == atBottom {
				t.Fatalf("one up from the bottom of the details did not scroll them:\n%s", atBottom)
			}
		})
	}
}

func TestTheBrowserFollowsTheTerminalsBackground(t *testing.T) {
	m := scannedModel(t)
	// The panel of the browser is the only thing drawn in the border colour.
	border := func(dark bool) string {
		return ansi.NewStyle().ForegroundColor(ui.DefaultAppearance().Theme(ui.Terminal{Light: !dark}).Color(ui.RoleBorder)).String() + "╭"
	}
	if view := m.View().Content; !strings.Contains(view, border(true)) {
		t.Fatalf("the browser is not drawn in the dark theme at first: %q", view)
	}
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	if view := m.View().Content; !strings.Contains(view, border(false)) || strings.Contains(view, border(true)) {
		t.Fatalf("the browser did not take the light theme: %q", view)
	}
}

func TestTheBrowserDrawsTheSelectionWithoutColor(t *testing.T) {
	m := scannedModel(t)
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.Ascii})
	if !m.theme.SelectedStyle.GetReverse() {
		t.Fatal("without colour, the browser still draws the selection only in colour")
	}
}

func TestAppearanceOutlastsABackgroundChange(t *testing.T) {
	appearance := ui.DefaultAppearance()
	appearance.Colors[ui.RoleBar] = ui.ColorPair{Light: lipgloss.Color("#010203"), Dark: lipgloss.Color("#040506")}
	appearance.Icons[ui.IconGroup] = "»"
	m := newModel(t.TempDir(), scan.Exclude{}, nil, appearance)
	for _, c := range []struct {
		background color.Color
		want       color.Color
	}{{nil, appearance.Colors[ui.RoleBar].Dark}, {color.White, appearance.Colors[ui.RoleBar].Light}, {color.Black, appearance.Colors[ui.RoleBar].Dark}} {
		if c.background != nil {
			m.Update(tea.BackgroundColorMsg{Color: c.background})
		}
		if m.theme.Color(ui.RoleBar) != c.want || m.theme.Icon(ui.IconGroup) != "»" {
			t.Errorf("on %v, the theme = %v %q, want %v »", c.background, m.theme.Color(ui.RoleBar), m.theme.Icon(ui.IconGroup), c.want)
		}
	}
}
