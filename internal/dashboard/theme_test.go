package dashboard

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/project"
	"github.com/nebarg/todo-cli/internal/project/projecttest"
	"github.com/nebarg/todo-cli/internal/store"
	"github.com/nebarg/todo-cli/internal/ui"
)

// The default theme's Nerd Font icons, which tests expect in the views.
var (
	branchIcon = ui.DefaultAppearance().Theme(true).Icons.Branch
	gitIcon    = ui.DefaultAppearance().Theme(true).Icons.Git
)

func TestThemeFollowsTerminalBackground(t *testing.T) {
	appearance := ui.DefaultAppearance()
	m := &model{appearance: appearance, theme: appearance.Theme(true)}
	dark := m.theme.ColorText
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	if m.theme.ColorText == dark || m.theme.ColorStrong == color.Color(lipgloss.Color("#FFFFFF")) {
		t.Fatal("light background kept the dark palette")
	}
	if got := priorityStyle(m.theme, store.PriorityHigh).GetForeground(); got != m.theme.ColorPriorityHigh {
		t.Fatalf("priority style did not use the light palette: %v", got)
	}
	m.Update(tea.BackgroundColorMsg{Color: color.Black})
	if m.theme.ColorText != dark {
		t.Fatal("dark background did not restore the dark palette")
	}
}

func TestTaskFormRestylesWhenTheBackgroundChanges(t *testing.T) {
	m, err := newModel(filepath.Join(t.TempDir(), "todo.md"), project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 80, 24
	pressKey(t, m, "a")
	f := form(t, m)
	dark, light := ui.DefaultAppearance().Theme(true), ui.DefaultAppearance().Theme(false)
	checkStyles := func(theme ui.Theme) {
		t.Helper()
		for _, c := range []struct {
			name      string
			got, want color.Color
		}{
			{"title text", f.title.Styles().Focused.Text.GetForeground(), theme.ColorStrong},
			{"title field", f.title.Styles().Focused.Base.GetBackground(), theme.ColorField},
			{"title cursor", f.title.Styles().Cursor.Color, theme.ColorFocus},
			{"details blurred text", f.details.Styles().Blurred.Text.GetForeground(), theme.ColorText},
			{"scope text", f.scope.Styles().Focused.Text.GetForeground(), theme.ColorStrong},
			{"scope placeholder", f.scope.Styles().Focused.Placeholder.GetForeground(), theme.ColorMuted},
			{"scope cursor", f.scope.Styles().Cursor.Color, theme.ColorFocus},
		} {
			if c.got != c.want {
				t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
			}
		}
	}
	checkStyles(dark)

	m.Update(tea.BackgroundColorMsg{Color: color.White})
	checkStyles(light)
	// The field colour is one parameter of the escape sequences the form draws with.
	field := func(theme ui.Theme) string {
		return strings.TrimSuffix(strings.TrimPrefix(ansi.NewStyle().BackgroundColor(theme.ColorField).String(), "\x1b["), "m")
	}
	if view := m.View().Content; !strings.Contains(view, field(light)) || strings.Contains(view, field(dark)) {
		t.Fatalf("the open form is not drawn on the light field colour: %q", view)
	}

	m.Update(tea.BackgroundColorMsg{Color: color.Black})
	checkStyles(dark)
}

func TestViewsDrawTheThemesIcons(t *testing.T) {
	dir := t.TempDir()
	repo := projecttest.Repo(t, dir, "main", "feature/live")
	path := filepath.Join(dir, "todo.md")
	content := "- [ ] Plain\n- [x] Finished\n- [ ] Urgent !high\n\n  Some details.\n\n# Work\n\n- [ ] Work task\n\n" +
		"# Branches\n\n## feature/gone\n\n- [ ] Gone task\n\n## feature/live\n\n- [ ] Live task\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, repo, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	runCmd(t, m, m.checkBranches())
	custom := ui.Icons{Git: "¤", Branch: "§", Done: "√", Priority: "◉", NoPriority: "◌", Group: "»", Details: "†", Warning: "‼", NoLevel: "∙"}
	theme := ui.DefaultAppearance().Theme(true)
	defaults := theme.Icons
	theme.Icons = custom
	m.setTheme(theme)

	views := []string{
		m.renderHeader(100),
		m.renderNavigationPane(m.rows(generalPane), 0, generalPane, 60, 20),
		m.renderNavigationPane(m.rows(branchPane), 0, branchPane, 60, 20),
		(&allTasksView{sort: sortPriority}).view(m.theme, m.tasks.all, m.branchMissing, 100, 20),
		renderHelp(m.theme),
		readmeRow(m.theme, navigationRow{readme: store.ReadmeTask{Text: "No level"}}, 2).Render(m.theme, 40, false),
	}
	m.focus = branchPane
	m = press(m, "enter") // opens feature/gone, which Git doesn't have
	views = append(views, m.renderNavigationPane(m.rows(branchPane), 0, branchPane, 60, 20), m.panelStatus())
	m = press(m, "e")
	views = append(views, ansi.Strip(m.View().Content))
	drawn := ansi.Strip(strings.Join(views, "\n"))

	for name, icon := range map[string]string{"Git": custom.Git, "Branch": custom.Branch, "Done": custom.Done, "Priority": custom.Priority,
		"NoPriority": custom.NoPriority, "Group": custom.Group, "Details": custom.Details, "Warning": custom.Warning, "NoLevel": custom.NoLevel} {
		if !strings.Contains(drawn, icon) {
			t.Errorf("the %s icon %q isn't drawn", name, icon)
		}
	}
	// The default Details and NoLevel glyphs, › and ·, also separate
	// breadcrumbs and statuses, so only the others must be gone.
	for _, icon := range []string{defaults.Git, defaults.Branch, defaults.Done, defaults.Priority, defaults.NoPriority, defaults.Group, defaults.Warning} {
		if strings.Contains(drawn, icon) {
			t.Errorf("default icon %q is drawn instead of the theme's:\n%s", icon, drawn)
		}
	}
}

func TestAppearanceOutlastsABackgroundChange(t *testing.T) {
	appearance := ui.DefaultAppearance()
	appearance.Colors.PriorityHigh = ui.ColorPair{Light: lipgloss.Color("#010203"), Dark: lipgloss.Color("#040506")}
	appearance.Icons.Done = "√"
	dashboard, err := New(filepath.Join(t.TempDir(), "todo.md"), project.Repo{}, testFiles(), appearance)
	if err != nil {
		t.Fatal(err)
	}
	m := dashboard.(*model)
	if m.theme.ColorPriorityHigh != appearance.Colors.PriorityHigh.Dark || m.theme.Icons != appearance.Icons {
		t.Fatalf("before the terminal reports its background, the theme = %v %+v", m.theme.ColorPriorityHigh, m.theme.Icons)
	}
	for _, c := range []struct {
		background color.Color
		want       color.Color
	}{{color.White, appearance.Colors.PriorityHigh.Light}, {color.Black, appearance.Colors.PriorityHigh.Dark}} {
		m.Update(tea.BackgroundColorMsg{Color: c.background})
		if m.theme.ColorPriorityHigh != c.want || m.theme.Icons != appearance.Icons {
			t.Errorf("on %v, the theme = %v %+v, want %v %+v", c.background, m.theme.ColorPriorityHigh, m.theme.Icons, c.want, appearance.Icons)
		}
	}
}
