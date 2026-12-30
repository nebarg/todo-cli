package dashboard

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/project"
)

const subtaskTasks = "- [ ] Ship login !high\n" +
	"  - [ ] Write the form\n" +
	"  - [x] Add the route\n" +
	"- [ ] Other !low\n" +
	"- [x] Old task\n" +
	"  - [ ] Left open\n\n" +
	"# auth\n\n" +
	"- [ ] Auth task\n" +
	"  - [ ] Auth sub\n"

// rowTitles is the task rows General shows, in order.
func rowTitles(m *model) string {
	var titles []string
	for _, row := range m.rows(generalPane) {
		if row.kind == rowTask {
			titles = append(titles, row.todo.Text)
		}
	}
	return strings.Join(titles, ",")
}

func TestSubtasksShowUnderTheirTask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(subtaskTasks), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	if got := rowTitles(m); got != "Ship login,Write the form,Add the route,Other,Old task,Left open" {
		t.Fatalf("subtasks are not under their tasks: %q", got)
	}
	render := func() string {
		return m.renderNavigationPane(m.rows(generalPane), m.general.cursor, generalPane, 60, 20)
	}
	want := `▸ auth +0/1 │\n│ +│\n│ ▲ Ship login +│\n│   ○ Write the form +│\n│   ✓ Add the route +│\n│ ▼ Other +│\n│ ✓ Old task +│\n│   ○ Left open +│`
	if view := ansi.Strip(render()); !regexp.MustCompile(want).MatchString(view) {
		t.Fatalf("subtasks are not indented under their tasks:\n%s", view)
	}
	muted := func(text string) bool { return strings.Contains(render(), m.theme.Inline(text, m.theme.MutedStyle)) }
	if !muted("Left open") || muted("Write the form") {
		t.Fatal("only the subtasks of a done task should be greyed out")
	}
	// Counts leave out subtasks.
	if tabs := ansi.Strip(m.renderTabs()); !strings.Contains(tabs, "General 1/4") {
		t.Fatalf("General's count includes subtasks: %q", tabs)
	}
	m.general.cursor = 1
	if status := ansi.Strip(m.panelStatus()); status != "Open  ·  High priority  ·  1 of 2 subtasks done" {
		t.Fatalf("task status = %q", status)
	}

	// Done on the task leaves it, and its subtasks, where they are, greying
	// out the open one without ticking it.
	m = press(m, "d")
	wantFile := strings.Replace(subtaskTasks, "- [ ] Ship login !high", "- [x] Ship login !high", 1)
	if got := readFile(t, path); got != wantFile {
		t.Fatalf("after d on the task:\n%q\nwant\n%q", got, wantFile)
	}
	if got := rowTitles(m); got != "Ship login,Write the form,Add the route,Other,Old task,Left open" || m.general.cursor != 1 {
		t.Fatalf("done task moved: %q, cursor %d", got, m.general.cursor)
	}
	if !muted("Write the form") {
		t.Fatal("the open subtask of a task just marked done is not greyed out")
	}

	// A subtask has done, priority and edit, but keeps its task's category,
	// and no subtasks of its own.
	m.general.cursor = 2
	if status := ansi.Strip(m.panelStatus()); status != "Open  ·  No priority" {
		t.Fatalf("subtask status = %q", status)
	}
	m = press(m, "d")
	wantFile = strings.Replace(wantFile, "  - [ ] Write the form", "  - [x] Write the form", 1)
	if got := readFile(t, path); got != wantFile || m.general.cursor != 2 {
		t.Fatalf("after d on the subtask:\n%q\nwant\n%q", got, wantFile)
	}
	if hints := ansi.Strip(m.theme.RenderHints(m.footerHints())); strings.Contains(hints, "category") {
		t.Fatalf("a subtask's hints offer c: %q", hints)
	}
	m = press(m, "c")
	if m.status != subtaskStaysPut || isOpen[*categoryPrompt](m) {
		t.Fatalf("c on a subtask was not refused: %q", m.status)
	}
	m = press(m, "e")
	f := form(t, m)
	if plain := ansi.Strip(f.render(m.theme, 70, 20)); !strings.Contains(plain, "General › Task › Edit subtask") || strings.Contains(plain, "Ship login") || strings.Contains(plain, "Category") || !strings.Contains(plain, "Details") {
		t.Fatalf("subtask form:\n%s", plain)
	}
	f.title.SetValue("Write the forms")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl})
	wantFile = strings.Replace(wantFile, "  - [x] Write the form", "  - [x] Write the forms", 1)
	if got := readFile(t, path); got != wantFile {
		t.Fatalf("after editing the subtask:\n%q\nwant\n%q", got, wantFile)
	}
	if selected, ok := m.selectedTask(); !ok || selected.Text != "Write the forms" || !selected.Subtask {
		t.Fatalf("edited subtask not selected: %+v", selected)
	}

	// Deleting a task names its subtasks, which go with it.
	m.general.cursor = 1
	m = press(m, "backspace")
	if dialog := deleteDialog(t, m); !strings.Contains(dialog, `Delete "Ship login"? Its 2 subtasks go too.`) {
		t.Fatalf("delete dialog = %q", dialog)
	}
	m = press(m, "esc")
	m.general.cursor = 2
	m = press(m, "backspace")
	if dialog := deleteDialog(t, m); !strings.Contains(dialog, `Delete "Write the forms"?`) || strings.Contains(dialog, "go too") {
		t.Fatalf("delete dialog = %q", dialog)
	}
	m = press(m, "esc")
	m.general.cursor = 3
	m = press(m, "backspace")
	if dialog := deleteDialog(t, m); !strings.Contains(dialog, `Delete "Add the route"?`) || strings.Contains(dialog, "go too") {
		t.Fatalf("delete dialog = %q", dialog)
	}
	m = press(m, "y")
	wantFile = strings.Replace(wantFile, "  - [x] Add the route\n", "", 1)
	if got := readFile(t, path); got != wantFile {
		t.Fatalf("after deleting the subtask:\n%q\nwant\n%q", got, wantFile)
	}

	// A reload moves a done task to the end with its subtasks.
	m = press(m, "r")
	if got := rowTitles(m); got != "Other,Ship login,Write the forms,Old task,Left open" {
		t.Fatalf("after reload: %q", got)
	}

	// All tasks lists subtasks under their task too.
	m = press(m, "i")
	if got := indexTitles(m.all.sorted(m.tasks.all)); got != "Other,Auth task,Auth sub,Ship login,Write the forms,Old task,Left open" {
		t.Fatalf("All tasks order = %q", got)
	}
	if view := ansi.Strip(m.all.view(m.theme, m.tasks.all, m.branchMissing, 80, 20)); !strings.Contains(view, "All tasks  2/4") || !regexp.MustCompile(`\n│   ○ Auth sub `).MatchString(view) {
		t.Fatalf("All tasks view:\n%s", view)
	}
}

func TestATaskAndASubtaskAlikeKeepTheirPlaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte("- [ ] x\n- [ ] Q\n- [ ] P\n  - [ ] x\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	// p moves P, with its subtask, to the top of the file, above the task
	// that reads the same as the subtask.
	m.general.cursor = 2
	m = press(m, "p")
	if got, want := readFile(t, path), "- [ ] P !high\n  - [ ] x\n- [ ] x\n- [ ] Q\n"; got != want {
		t.Fatalf("after p:\n%q\nwant\n%q", got, want)
	}
	if got := rowTitles(m); got != "x,Q,P,x" || !m.rows(generalPane)[3].todo.Subtask {
		t.Fatalf("rows after p = %q", got)
	}
}

func TestAddingASubtaskFromATasksDetails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte("# auth\n\n- [ ] Ship login\n  - [x] Add the route\n- [x] Done task\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m = press(m, "enter")
	pressKey(t, m, "right")
	if hints := ansi.Strip(m.theme.RenderHints(m.footerHints())); m.focus != detailPane || !strings.Contains(hints, "a add subtask") {
		t.Fatalf("details hints = %q", hints)
	}
	m = press(m, "a")
	f := form(t, m)
	if plain := ansi.Strip(f.render(m.theme, 70, 20)); !strings.Contains(plain, "General › @auth › Task › New subtask") || strings.Contains(plain, "Ship login") || strings.Contains(plain, "Category") || !strings.Contains(plain, "Details") {
		t.Fatalf("new subtask form:\n%s", plain)
	}
	f.title.SetValue("Write the form !high")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl})
	want := "# auth\n\n- [ ] Ship login\n  - [x] Add the route\n  - [ ] Write the form !high\n- [x] Done task\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("after adding a subtask:\n%q\nwant\n%q", got, want)
	}
	// The list shows the new subtask, selected, above its done sibling.
	if selected, ok := m.selectedTask(); m.focus != generalPane || !ok || selected.Text != "Write the form" || !selected.Subtask {
		t.Fatalf("new subtask not selected in the list: focus %v, %+v", m.focus, selected)
	}
	if got := rowTitles(m); got != "Ship login,Write the form,Add the route,Done task" {
		t.Fatalf("rows = %q", got)
	}

	// From a subtask's details, a adds to the same task.
	pressKey(t, m, "right")
	m = press(m, "a")
	f = form(t, m)
	if plain := ansi.Strip(f.render(m.theme, 70, 20)); !strings.Contains(plain, "General › @auth › Task › New subtask") {
		t.Fatalf("new subtask form from a subtask:\n%s", plain)
	}
	f.title.SetValue("Test it")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl})
	want = strings.Replace(want, "  - [ ] Write the form !high\n", "  - [ ] Write the form !high\n  - [ ] Test it\n", 1)
	if got := readFile(t, path); got != want {
		t.Fatalf("after adding a second subtask:\n%q\nwant\n%q", got, want)
	}
	if selected, ok := m.selectedTask(); !ok || selected.Text != "Test it" {
		t.Fatalf("second subtask not selected: %+v", selected)
	}
}

func TestSubtaskFormEditsItsDetails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(subtaskTasks), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m.general.cursor = 2
	m = press(m, "e")
	f := form(t, m)
	// The form skips Category, which a subtask doesn't have, both ways round.
	for _, step := range []struct {
		msg  tea.KeyPressMsg
		want int
	}{
		{tea.KeyPressMsg{Code: tea.KeyTab}, detailsField},
		{tea.KeyPressMsg{Code: tea.KeyTab}, titleField},
		{tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, detailsField},
		{tea.KeyPressMsg{Code: tea.KeyUp}, titleField},
		{tea.KeyPressMsg{Code: tea.KeyDown}, detailsField},
	} {
		m.Update(step.msg)
		if f.field != step.want {
			t.Fatalf("after %s the form is on field %d, want %d", step.msg, f.field, step.want)
		}
	}
	if footer := ansi.Strip(f.footer(m.theme, 80)); !strings.Contains(footer, "tab next field") {
		t.Fatalf("subtask form footer = %q", footer)
	}
	f.details.SetValue("Use the shared input.\n- [ ] Stays a note")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModCtrl})
	want := strings.Replace(subtaskTasks, "  - [ ] Write the form\n", "  - [ ] Write the form\n\n    Use the shared input.\n    - [ ] Stays a note\n\n", 1)
	if got := readFile(t, path); got != want {
		t.Fatalf("after saving the subtask's details:\n%q\nwant\n%q", got, want)
	}
	if got := rowTitles(m); got != "Ship login,Write the form,Add the route,Other,Old task,Left open" {
		t.Fatalf("a checkbox in a subtask's details became a task: %q", got)
	}
	pressKey(t, m, "right")
	if details := ansi.Strip(m.renderDetailPane(60, 20)); !strings.Contains(details, "Use the shared input.") || !strings.Contains(details, "Stays a note") {
		t.Fatalf("subtask's details page:\n%s", details)
	}
	m = press(m, "e")
	if got := form(t, m).details.Value(); got != "Use the shared input.\n- [ ] Stays a note" {
		t.Fatalf("reopened form's details = %q", got)
	}
}

func TestClearingDoneTasksTakesTheirSubtasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	original := "- [x] Old task\n  - [ ] Left open\n  - [x] Done under done\n- [ ] Ship login\n  - [x] Add the route\n"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	// A done task's subtasks go with it, so the done one isn't counted again.
	if hints := ansi.Strip(m.theme.RenderHints(m.footerHints())); !strings.Contains(hints, "X clear 2 done") {
		t.Fatalf("hints = %q", hints)
	}
	m = press(m, "X")
	dialog := strings.Join(strings.Fields(strings.ReplaceAll(ansi.Strip(confirmation(t, m).view(m.theme, 0, 0)), "│", " ")), " ")
	if !strings.Contains(dialog, "Remove 1 done task and 1 done subtask from General? 2 subtasks go with their tasks, 1 of them open.") {
		t.Fatalf("clear dialog = %q", dialog)
	}
	m = press(m, "y")
	if got := readFile(t, path); got != "- [ ] Ship login\n" || m.status != "Removed 1 done task and 1 done subtask" {
		t.Fatalf("after clearing: %q, status %q", got, m.status)
	}
	m = press(m, "u")
	if got := readFile(t, path); got != original || m.status != "Restored 2 tasks" {
		t.Fatalf("after undo: %q, status %q", got, m.status)
	}
}

func TestDetailsStepBetweenATaskAndItsSubtasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(subtaskTasks), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	step := func(key string) {
		msg := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
		switch key {
		case "shift+up":
			msg = tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift}
		case "shift+down":
			msg = tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}
		}
		updated, _ := m.Update(msg)
		m = updated.(*model)
	}
	selected := func() string {
		task, _ := m.selectedTask()
		return task.Text
	}

	// In the list they do nothing; ↑ and ↓ move there.
	m.general.cursor = 1
	if step("shift+down"); m.focus != generalPane || selected() != "Ship login" {
		t.Fatalf("shift+down in the list moved to %q", selected())
	}

	pressKey(t, m, "right")
	if help := ansi.Strip(renderHelp(m.theme)); !strings.Contains(help, "⇧↑↓ K J   subtasks") {
		t.Fatalf("help lacks the keys:\n%s", help)
	}
	for _, item := range []struct {
		key, want string
		scroll    int // 0 when the details changed, so they start at the top
	}{
		{"shift+up", "Ship login", 2}, // the task is the top of its family
		{"shift+down", "Write the form", 0},
		{"J", "Add the route", 0},
		{"J", "Add the route", 2}, // the last subtask is the bottom; Other is another task
		{"K", "Write the form", 0},
		{"shift+up", "Ship login", 0},
	} {
		m.detailScroll = 2
		if step(item.key); m.focus != detailPane || selected() != item.want || m.detailScroll != item.scroll {
			t.Fatalf("after %s: focus %v, details of %q scrolled %d, want %q scrolled %d", item.key, m.focus, selected(), m.detailScroll, item.want, item.scroll)
		}
	}

	// A task without subtasks stays put.
	m.general.cursor = 4
	for _, key := range []string{"J", "K"} {
		if step(key); selected() != "Other" {
			t.Fatalf("%s on a task without subtasks moved to %q", key, selected())
		}
	}

	// A subtask at the end of the list stays put too.
	m.general.cursor = len(m.rows(generalPane)) - 1
	if step("J"); selected() != "Left open" {
		t.Fatalf("J at the end moved to %q", selected())
	}
}

func TestTaskDetailsListItsSubtasks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todo.md")
	if err := os.WriteFile(path, []byte(subtaskTasks), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	subtasks := func() []string {
		lines := m.taskDetails(60)
		for i, line := range lines {
			if line == m.theme.MutedStyle.Render("┌ Subtasks") {
				return plainLines(lines[i:])
			}
		}
		return nil
	}

	// They show as the list shows them, but not indented.
	m.general.cursor = 1
	if got, want := subtasks(), []string{"┌ Subtasks", "│ ○ Write the form", "│ ✓ Add the route"}; !slices.Equal(got, want) {
		t.Errorf("Ship login's subtasks = %q, want %q", got, want)
	}
	// A done task's subtasks are greyed out, as in the list.
	m.general.cursor = 5
	if got := m.taskDetails(60); !strings.Contains(strings.Join(got, "\n"), m.theme.Inline("Left open", m.theme.MutedStyle)) {
		t.Errorf("Old task's open subtask isn't greyed out: %q", got)
	}
	// A task without any says how to add them; a subtask can't have any.
	m.general.cursor = 4
	if got, want := subtasks(), []string{"┌ Subtasks", "│ No subtasks yet. Press a to add some."}; !slices.Equal(got, want) {
		t.Errorf("Other's subtasks = %q, want %q", got, want)
	}
	m.general.cursor = 2
	if got := subtasks(); got != nil {
		t.Errorf("a subtask lists subtasks: %q", got)
	}

	// A README task lists its subtasks too, but without any has no section,
	// as subtasks are added to the README in an editor.
	readmeDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(readmeDir, "README.md"), []byte("## TODOs\n\n- [ ] Parent\n  - [ ] Sub one\n  - [x] Sub two\n- [ ] Lone\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if m, err = newModel(filepath.Join(readmeDir, "todo.md"), project.Repo{}, testFiles()); err != nil {
		t.Fatal(err)
	}
	pressKey(t, m, "right")
	if got, want := subtasks(), []string{"┌ Subtasks", "│ ○ Sub one", "│ ✓ Sub two"}; !slices.Equal(got, want) {
		t.Errorf("README task's subtasks = %q, want %q", got, want)
	}
	m.general.cursor = slices.IndexFunc(m.rows(generalPane), func(row navigationRow) bool { return row.readme.Text == "Lone" })
	if got := subtasks(); m.general.cursor < 0 || got != nil {
		t.Errorf("README task without subtasks lists %q (cursor %d)", got, m.general.cursor)
	}
}

// plainLines is lines without their styles.
func plainLines(lines []string) []string {
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = ansi.Strip(line)
	}
	return plain
}
