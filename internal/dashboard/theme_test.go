package dashboard

import (
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/filesui"
	"github.com/nebarg/todo-cli/internal/project"
	"github.com/nebarg/todo-cli/internal/project/projecttest"
	"github.com/nebarg/todo-cli/internal/scan"
	"github.com/nebarg/todo-cli/internal/store"
	"github.com/nebarg/todo-cli/internal/ui"
)

// The default theme's Nerd Font icons, which tests expect in the views.
var (
	branchIcon = ui.DefaultAppearance().Theme(ui.Terminal{}).Icon(ui.IconBranch)
	gitIcon    = ui.DefaultAppearance().Theme(ui.Terminal{}).Icon(ui.IconGit)
)

func TestThemeFollowsTerminalBackground(t *testing.T) {
	appearance := ui.DefaultAppearance()
	m := &model{appearance: appearance, theme: appearance.Theme(ui.Terminal{})}
	dark := m.theme.Color(ui.RoleText)
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	if m.theme.Color(ui.RoleText) == dark || m.theme.Color(ui.RoleStrong) == color.Color(lipgloss.Color("#FFFFFF")) {
		t.Fatal("light background kept the dark palette")
	}
	if got := priorityStyle(m.theme, store.PriorityHigh).GetForeground(); got != m.theme.Color(ui.RolePriorityHigh) {
		t.Fatalf("priority style did not use the light palette: %v", got)
	}
	m.Update(tea.BackgroundColorMsg{Color: color.Black})
	if m.theme.Color(ui.RoleText) != dark {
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
	dark, light := ui.DefaultAppearance().Theme(ui.Terminal{}), ui.DefaultAppearance().Theme(ui.Terminal{Light: true})
	checkStyles := func(theme ui.Theme) {
		t.Helper()
		for _, c := range []struct {
			name      string
			got, want color.Color
		}{
			{"title text", f.title.Styles().Focused.Text.GetForeground(), theme.Color(ui.RoleStrong)},
			{"title field", f.title.Styles().Focused.Base.GetBackground(), theme.Color(ui.RoleField)},
			{"title cursor", f.title.Styles().Cursor.Color, theme.Color(ui.RoleFocus)},
			{"details blurred text", f.details.Styles().Blurred.Text.GetForeground(), theme.Color(ui.RoleText)},
			{"scope text", f.scope.Styles().Focused.Text.GetForeground(), theme.Color(ui.RoleStrong)},
			{"scope placeholder", f.scope.Styles().Focused.Placeholder.GetForeground(), theme.Color(ui.RoleMuted)},
			{"scope cursor", f.scope.Styles().Cursor.Color, theme.Color(ui.RoleFocus)},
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
		return strings.TrimSuffix(strings.TrimPrefix(ansi.NewStyle().BackgroundColor(theme.Color(ui.RoleField)).String(), "\x1b["), "m")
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
	custom := ui.Icons{ui.IconGit: "¤", ui.IconBranch: "§", ui.IconDone: "√", ui.IconPriorityHigh: "△", ui.IconPriorityMedium: "◈", ui.IconPriorityLow: "▽", ui.IconNoPriority: "◌",
		ui.IconGroup: "»", ui.IconDetails: "†", ui.IconWarning: "‼", ui.IconNoLevel: "∙"}
	appearance := ui.DefaultAppearance()
	defaults := appearance.Icons
	appearance.Icons = custom
	m.setTheme(appearance.Theme(ui.Terminal{}))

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

	for i, icon := range custom {
		if !strings.Contains(drawn, icon) {
			t.Errorf("the %s icon %q isn't drawn", ui.Icon(i), icon)
		}
	}
	// The default Details and NoLevel glyphs, › and ·, also separate
	// breadcrumbs and statuses, so only the others must be gone.
	for i, icon := range defaults {
		if ui.Icon(i) != ui.IconDetails && ui.Icon(i) != ui.IconNoLevel && strings.Contains(drawn, icon) {
			t.Errorf("default icon %q is drawn instead of the theme's:\n%s", icon, drawn)
		}
	}
}

func TestASetBackgroundOutlastsTheTerminals(t *testing.T) {
	appearance := ui.DefaultAppearance()
	appearance.Background = ui.BackgroundDark
	dashboard, err := New(filepath.Join(t.TempDir(), "todo.md"), project.Repo{}, testFiles(), appearance)
	if err != nil {
		t.Fatal(err)
	}
	m := dashboard.(*model)
	m.Update(tea.BackgroundColorMsg{Color: color.White})
	if got, want := m.theme.Color(ui.RoleText), appearance.Colors[ui.RoleText].Dark; got != want {
		t.Fatalf("with background = dark, a light terminal gave text %v, want %v", got, want)
	}
}

func TestAppearanceOutlastsABackgroundChange(t *testing.T) {
	appearance := ui.DefaultAppearance()
	appearance.Colors[ui.RolePriorityHigh] = ui.ColorPair{Light: lipgloss.Color("#010203"), Dark: lipgloss.Color("#040506")}
	appearance.Icons[ui.IconDone] = "√"
	dashboard, err := New(filepath.Join(t.TempDir(), "todo.md"), project.Repo{}, testFiles(), appearance)
	if err != nil {
		t.Fatal(err)
	}
	m := dashboard.(*model)
	if m.theme.Color(ui.RolePriorityHigh) != appearance.Colors[ui.RolePriorityHigh].Dark || m.theme.Icon(ui.IconDone) != "√" {
		t.Fatalf("before the terminal reports its background, the theme = %v %q", m.theme.Color(ui.RolePriorityHigh), m.theme.Icon(ui.IconDone))
	}
	for _, c := range []struct {
		background color.Color
		want       color.Color
	}{{color.White, appearance.Colors[ui.RolePriorityHigh].Light}, {color.Black, appearance.Colors[ui.RolePriorityHigh].Dark}} {
		m.Update(tea.BackgroundColorMsg{Color: c.background})
		if m.theme.Color(ui.RolePriorityHigh) != c.want || m.theme.Icon(ui.IconDone) != "√" {
			t.Errorf("on %v, the theme = %v %q, want %v √", c.background, m.theme.Color(ui.RolePriorityHigh), m.theme.Icon(ui.IconDone), c.want)
		}
	}
}

// reverseVideo matches an escape that turns reverse video on, alone or with
// other attributes.
var reverseVideo = regexp.MustCompile(`\x1b\[(?:[0-9]*;)*7(?:;[0-9]*)*m`)

// withoutColor is s as a terminal without colour draws it: Bubble Tea drops
// the colours but keeps attributes such as reverse video.
func withoutColor(t *testing.T, s string) string {
	t.Helper()
	var b strings.Builder
	w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.Ascii}
	if _, err := w.WriteString(s); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestPrioritiesReadApartWithoutColor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte("- [ ] urgent !high\n- [ ] soon !medium\n- [ ] later !low\n- [ ] whenever\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.Ascii})
	lines := strings.Split(ansi.Strip(withoutColor(t, m.View().Content)), "\n")
	marks := map[string]string{} // each mark drawn, and the task it marks
	for _, task := range []string{"urgent", "soon", "later", "whenever"} {
		for _, line := range lines {
			if words := strings.Fields(strings.Trim(line, "│ ")); len(words) == 2 && words[1] == task {
				if other, ok := marks[words[0]]; ok {
					t.Errorf("%q and %q are both marked %q", other, task, words[0])
				}
				marks[words[0]] = task
			}
		}
	}
	if len(marks) != 4 {
		t.Fatalf("found marks %q in:\n%s", marks, strings.Join(lines, "\n"))
	}
}

func TestSelectionShowsWithoutColor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte("- [ ] first\n- [ ] second\n\n# docs\n\n- [ ] doc task\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name                 string
		show                 func(m *model)
		selected, unselected string
	}{
		{"a group row", func(m *model) { m.general.cursor = 0 }, "docs", "first"},
		{"a task row", func(m *model) { m.general.cursor = 2 }, "second", "first"},
		{"All tasks", func(m *model) { m.openAllTasks(); m.all.cursor = 1 }, "second", "first"},
		{"the Files tab", func(m *model) { m.focus = sourcePane }, "one", "two"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, err := newModel(path, project.Repo{}, testFiles())
			if err != nil {
				t.Fatal(err)
			}
			m.Update(tea.ColorProfileMsg{Profile: colorprofile.Ascii})
			m.files.Update(filesui.ScannedMsg{Matches: []scan.Match{{Path: "a.go", Line: 1, Note: "one"}, {Path: "b.go", Line: 1, Note: "two"}}})
			c.show(m)
			lines := strings.Split(withoutColor(t, m.View().Content), "\n")
			lineWith := func(text string) string {
				for _, line := range lines {
					if strings.Contains(ansi.Strip(line), text) {
						return line
					}
				}
				t.Fatalf("no line shows %q:\n%s", text, strings.Join(lines, "\n"))
				return ""
			}
			if line := lineWith(c.selected); !reverseVideo.MatchString(line) {
				t.Errorf("the selected row isn't in reverse video: %q", line)
			}
			if line := lineWith(c.unselected); reverseVideo.MatchString(line) {
				t.Errorf("an unselected row is in reverse video: %q", line)
			}
			if c.name != "All tasks" && !reverseVideo.MatchString(lines[0]) {
				t.Errorf("the open tab isn't in reverse video: %q", lines[0])
			}
		})
	}
}
