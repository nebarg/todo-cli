package dashboard

import (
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

const clearContent = "- [x] Loose done\n\n- [ ] Loose open\n\n# docs\n\n- [x] Doc done\n\n# auth\n\n- [x] Auth done\n\n- [ ] Auth open\n\n# Branches\n\n## feature/x\n\n- [x] Branch done\n"

func clearModel(t *testing.T) (*model, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(clearContent), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	return m, path
}

func press(m *model, key string) *model {
	msg := tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
	switch key {
	case "esc":
		msg = tea.KeyPressMsg{Code: tea.KeyEsc}
	case "enter":
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		msg = tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	updated, _ := m.Update(msg)
	return updated.(*model)
}

func TestClearDoneFollowsWhereYouAre(t *testing.T) {
	for _, item := range []struct {
		name   string
		setup  func(m *model)
		prompt string
		gone   []string
		kept   []string
	}{
		{"General", func(m *model) {}, "Remove 3 done tasks from General?", []string{"Loose done", "Doc done", "Auth done", "# docs"}, []string{"Branch done", "# auth"}},
		{"category", func(m *model) { m.general.open = categoryGroup("auth") }, "Remove 1 done task from @auth?", []string{"Auth done"}, []string{"Loose done", "Doc done"}},
		{"Branches", func(m *model) { m.focus = branchPane }, "Remove 1 done task from Branches?", []string{"Branch done", "# Branches"}, []string{"Loose done"}},
		{"all tasks", func(m *model) { m.openAllTasks() }, "Remove 4 done tasks from all tasks?", []string{"Loose done", "Doc done", "Auth done", "Branch done"}, []string{"Loose open", "Auth open"}},
	} {
		t.Run(item.name, func(t *testing.T) {
			m, path := clearModel(t)
			item.setup(m)
			m = press(m, "X")
			if !isOpen[*clearConfirmation](m) {
				t.Fatalf("X did not ask for confirmation: %q", m.status)
			}
			if dialog := ansi.Strip(m.View().Content); !strings.Contains(dialog, item.prompt) {
				t.Fatalf("dialog lacks %q: %s", item.prompt, dialog)
			}
			if readFile(t, path) != clearContent {
				t.Fatal("asking for confirmation changed the file")
			}
			m = press(m, "y")
			content := readFile(t, path)
			for _, gone := range item.gone {
				if strings.Contains(content, gone+"\n") {
					t.Errorf("%q was not removed: %s", gone, content)
				}
			}
			for _, kept := range item.kept {
				if !strings.Contains(content, kept+"\n") {
					t.Errorf("%q was removed: %s", kept, content)
				}
			}
			if isOpen[*clearConfirmation](m) || !strings.HasPrefix(m.status, "Removed ") {
				t.Fatalf("status after clearing = %q", m.status)
			}
		})
	}
}

func TestClearingATaskKeepsAnotherTasksSubtasksInOrder(t *testing.T) {
	m, path := modelWithTasks(t, "- [x] A\n  - [ ] docs\n- [ ] B\n  - [ ] tests\n  - [ ] docs\n")
	m = press(press(m, "X"), "y")
	if got, want := readFile(t, path), "- [ ] B\n  - [ ] tests\n  - [ ] docs\n"; got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
	if got := rowTitles(m); got != "B,tests,docs" {
		t.Fatalf("rows after the clear = %q, want B,tests,docs", got)
	}
}

func TestClearDoneNamesHeadingsItEmpties(t *testing.T) {
	m, _ := clearModel(t)
	m.openAllTasks()
	m = press(m, "X")
	dialog := strings.Join(strings.Fields(strings.ReplaceAll(ansi.Strip(confirmation(t, m).render(m.theme)), "│", " ")), " ")
	if !strings.Contains(dialog, `The empty "docs" category and the empty "feature/x" branch will be removed too.`) || !strings.Contains(dialog, "y remove") {
		t.Fatalf("dialog = %s", dialog)
	}
	for _, size := range [][2]int{{56, 16}, {120, 30}} {
		m.width, m.height = size[0], size[1]
		if view := m.View().Content; lipgloss.Width(view) != size[0] || lipgloss.Height(view) != size[1] {
			t.Errorf("dialog overflows a %dx%d terminal", size[0], size[1])
		}
	}
}

func TestClearDoneOnlyRemovesOnY(t *testing.T) {
	for _, key := range []string{"esc", "n", "enter", "X"} {
		t.Run(key, func(t *testing.T) {
			m, path := clearModel(t)
			m = press(m, "X")
			updated, _ := m.Update(tea.KeyPressMsg{Code: map[string]rune{"esc": tea.KeyEsc, "n": 'n', "enter": tea.KeyEnter, "X": 'X'}[key], Text: map[string]string{"n": "n", "X": "X"}[key]})
			m = updated.(*model)
			if isOpen[*clearConfirmation](m) || readFile(t, path) != clearContent {
				t.Fatalf("%s did not cancel cleanly", key)
			}
		})
	}
}

func TestUndoClearRestoresTheFile(t *testing.T) {
	m, path := clearModel(t)
	m = press(press(m, "X"), "y")
	if hints := m.footerHints(); len(hints) == 0 || hints[0] != (ui.KeyHint{Key: "u", Label: "undo"}) {
		t.Fatalf("footer does not offer undo first: %v", hints)
	}
	if help := ansi.Strip(renderHelp(m.theme)); !strings.Contains(help, "X / u clear done / undo") {
		t.Fatalf("help does not list undo: %s", help)
	}
	m = press(m, "u")
	if readFile(t, path) != clearContent || m.status != "Restored 3 tasks" {
		t.Fatalf("undo left %q with status %q", readFile(t, path), m.status)
	}
	if m.lastRemoval != nil {
		t.Fatal("undo can be repeated")
	}

	m = press(press(m, "X"), "y")
	if err := os.WriteFile(path, []byte("- [ ] Written elsewhere\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m = press(m, "u")
	if readFile(t, path) != "- [ ] Written elsewhere\n" || !strings.Contains(m.status, "cannot be undone") {
		t.Fatalf("undo over a changed file = %q, status %q", readFile(t, path), m.status)
	}
}

func TestLaterEditsDropUndoClear(t *testing.T) {
	m, _ := clearModel(t)
	m.openAllTasks()
	m = press(press(m, "X"), "y")
	m = press(m, "d")
	if m.status != "" {
		t.Fatalf("toggle failed: %q", m.status)
	}
	if m.lastRemoval != nil {
		t.Fatal("undo clear survived another edit")
	}
	for _, hint := range m.footerHints() {
		if hint.Key == "u" {
			t.Fatal("footer still offers undo clear")
		}
	}
}

func TestClearHintOnlyWithDoneTasks(t *testing.T) {
	m, _ := clearModel(t)
	if !strings.Contains(ansi.Strip(m.renderFooter(200)), "X clear 3 done") {
		t.Fatalf("footer lacks the clear hint: %q", ansi.Strip(m.renderFooter(200)))
	}
	m = press(press(m, "X"), "y")
	if footer := ansi.Strip(m.renderFooter(200)); strings.Contains(footer, "X clear") {
		t.Fatalf("footer offers clearing with nothing done: %q", footer)
	}
	m = press(m, "X")
	if isOpen[*clearConfirmation](m) || m.status != "No done tasks to clear" {
		t.Fatalf("X with nothing done = %q", m.status)
	}
	m.focus = sourcePane
	m = press(m, "X")
	if isOpen[*clearConfirmation](m) || m.status != "File TODOs are read only" {
		t.Fatalf("X on file TODOs = %q", m.status)
	}
}

const missingContent = "- [x] Loose done\n\n# Branches\n\n## feature/gone\n\n- [ ] Gone open\n\n- [x] Gone done\n\n## feature/live\n\n- [ ] Live open\n\n- [x] Live done\n"

func missingBranchModel(t *testing.T) (*model, string) {
	t.Helper()
	dir := t.TempDir()
	repo := projecttest.Repo(t, dir, "main", "feature/live")
	path := filepath.Join(dir, "todo.md")
	if err := os.WriteFile(path, []byte(missingContent), 0644); err != nil {
		t.Fatal(err)
	}
	m, err := newModel(path, repo, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	m.focus = branchPane
	return m, path
}

func TestClearInsideMissingBranchOnlyClearsDoneTasks(t *testing.T) {
	m, path := missingBranchModel(t)
	m.branch.open = branchGroup("feature/gone")
	if footer := ansi.Strip(m.renderFooter(200)); !strings.Contains(footer, "X clear 1 done") {
		t.Fatalf("footer = %q", footer)
	}
	m = press(m, "X")
	if dialog := ansi.Strip(confirmation(t, m).render(m.theme)); !strings.Contains(dialog, "Remove 1 done task from "+branchIcon+" feature/gone?") || strings.Contains(dialog, "Git") {
		t.Fatalf("dialog = %s", dialog)
	}
	m = press(m, "y")
	want := "- [x] Loose done\n\n# Branches\n\n## feature/gone\n\n- [ ] Gone open\n\n## feature/live\n\n- [ ] Live open\n\n- [x] Live done\n"
	if got := readFile(t, path); got != want || m.status != "Removed 1 done task" || m.branch.open.name != "feature/gone" {
		t.Fatalf("file = %q, status %q, open %q", got, m.status, m.branch.open.name)
	}
}

func TestClearingBranchesKeepsTasksOfBranchesNotInGit(t *testing.T) {
	m, path := missingBranchModel(t)
	if footer := ansi.Strip(m.renderFooter(200)); !strings.Contains(footer, "X clear 2 done") {
		t.Fatalf("footer = %q", footer)
	}
	m = press(m, "X")
	if dialog := ansi.Strip(confirmation(t, m).render(m.theme)); !strings.Contains(dialog, "Remove 2 done tasks from Branches?") || strings.Contains(dialog, "Git") {
		t.Fatalf("dialog = %s", dialog)
	}
	m = press(m, "y")
	want := "- [x] Loose done\n\n# Branches\n\n## feature/gone\n\n- [ ] Gone open\n\n## feature/live\n\n- [ ] Live open\n"
	if got := readFile(t, path); got != want || m.status != "Removed 2 done tasks" {
		t.Fatalf("file = %q, status %q", got, m.status)
	}
}

func TestIndexMarksMissingBranches(t *testing.T) {
	m, _ := missingBranchModel(t)
	m.openAllTasks()
	view := m.all.view(m.theme, m.tasks.all, m.branchMissing, 100, 20)
	gone := lipgloss.NewStyle().Foreground(m.theme.ColorError).Render(ui.Column("⚠ feature/gone", 24))
	if !strings.Contains(view, gone) || !strings.Contains(ansi.Strip(view), branchIcon+" feature/live") {
		t.Fatalf("index does not mark the missing branch:\n%s", view)
	}
}

func TestEmptiedGroupsReadAsASentence(t *testing.T) {
	for _, c := range []struct {
		removal store.Removal
		want    string
	}{
		{store.Removal{}, ""},
		{store.Removal{Categories: []string{"docs"}}, `The empty "docs" category will be removed too.`},
		{store.Removal{Categories: []string{"auth", "docs"}}, `The empty "auth" and "docs" categories will be removed too.`},
		{store.Removal{Branches: []string{"a", "b", "c"}}, `The empty "a", "b" and "c" branches will be removed too.`},
		{store.Removal{Categories: []string{"Security and DevSecOps"}, Branches: []string{"feature/x"}}, `The empty "Security and DevSecOps" category and the empty "feature/x" branch will be removed too.`},
	} {
		if got := emptiedGroups(c.removal); got != c.want {
			t.Errorf("emptiedGroups(%+v) = %q, want %q", c.removal, got, c.want)
		}
	}
}

func TestClearSummary(t *testing.T) {
	for _, item := range []struct {
		name    string
		targets store.ClearTargets
		want    string
	}{
		{"nothing", store.ClearTargets{}, ""},
		{"one done task", store.ClearTargets{Tasks: make([]store.Task, 1), Done: 1}, "1 done task"},
		{"done tasks", store.ClearTargets{Tasks: make([]store.Task, 3), Done: 3}, "3 done tasks"},
		{"an unknown branch's task", store.ClearTargets{Tasks: make([]store.Task, 1), Branches: []string{"a"}}, "unknown branch a with its 1 task"},
		{"an unknown branch's tasks", store.ClearTargets{Tasks: make([]store.Task, 3), Branches: []string{"a"}}, "unknown branch a with its 3 tasks"},
		{"unknown branches", store.ClearTargets{Tasks: make([]store.Task, 2), Branches: []string{"a", "b"}}, "unknown branches a, b with their 2 tasks"},
		{"both", store.ClearTargets{Tasks: make([]store.Task, 5), Done: 3, Branches: []string{"a", "b"}}, "3 done tasks and unknown branches a, b with their 2 tasks"},
		{"one of each", store.ClearTargets{Tasks: make([]store.Task, 2), Done: 1, Branches: []string{"a"}}, "1 done task and unknown branch a with its 1 task"},
		{"a done subtask", store.ClearTargets{Tasks: make([]store.Task, 1), Done: 1, DoneSubtasks: 1}, "1 done subtask"},
		{"done tasks and subtasks", store.ClearTargets{Tasks: make([]store.Task, 3), Done: 3, DoneSubtasks: 1}, "2 done tasks and 1 done subtask"},
		{"all three", store.ClearTargets{Tasks: make([]store.Task, 4), Done: 2, DoneSubtasks: 1, Branches: []string{"a"}}, "1 done task, 1 done subtask and unknown branch a with its 2 tasks"},
		// The targets picked from a file with a done task and its subtasks, as the store tests check.
		{"a done task with done subtasks", store.ClearTargets{Tasks: make([]store.Task, 3), Done: 3, DoneSubtasks: 2}, "1 done task and 2 done subtasks"},
		{"a done subtask and a missing branch", store.ClearTargets{Tasks: make([]store.Task, 3), Done: 2, DoneSubtasks: 1, Branches: []string{"feature/gone"}},
			"1 done task, 1 done subtask and unknown branch feature/gone with its 1 task"},
	} {
		t.Run(item.name, func(t *testing.T) {
			if got := ClearSummary(item.targets); got != item.want {
				t.Fatalf("ClearSummary() = %q, want %q", got, item.want)
			}
		})
	}
}

func TestSubtaskNote(t *testing.T) {
	for _, item := range []struct {
		subtasks, open int
		want           string
	}{
		{0, 0, ""},
		{1, 1, "1 open subtask goes with its task."},
		{1, 0, "1 subtask goes with its task."},
		{3, 3, "3 open subtasks go with their tasks."},
		{3, 0, "3 subtasks go with their tasks."},
		{3, 1, "3 subtasks go with their tasks, 1 of them open."},
		{2, 1, "2 subtasks go with their tasks, 1 of them open."},
	} {
		if got := subtaskNote(store.ClearTargets{Subtasks: item.subtasks, OpenSubtasks: item.open}); got != item.want {
			t.Errorf("%d subtasks, %d open = %q, want %q", item.subtasks, item.open, got, item.want)
		}
	}
}
