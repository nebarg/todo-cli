package dashboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"
	"github.com/nebarg/todo-cli/internal/project"
)

// escape is a sequence that retitles the terminal window if it is drawn as it is.
const escape = "\x1b]0;pwned\x07"

const controlTodo = "- [ ] Loose" + escape + "\n\n" +
	"# cat" + escape + "\n\n" +
	"- [x] Done" + escape + "\n  Details" + escape + "\n\n" +
	"# Branches\n\n" +
	"## br" + escape + "\n\n" +
	"- [x] Branch done" + escape + "\n"

const controlReadme = "## TODOs\n\n- Plain" + escape + "\n\n### heading" + escape + "\n\n- Under" + escape + "\n  Details" + escape + "\n"

func controlModel(t *testing.T) *model {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"todo.md": controlTodo, "README.md": controlReadme} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := newModel(filepath.Join(dir, "todo.md"), project.Repo{}, testFiles())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestControlCharactersInFilesNeverReachTheTerminal(t *testing.T) {
	openCategory := func(m *model) { m.general.open = categoryGroup("cat" + escape) }
	openBranch := func(m *model) { m.focus, m.branch.open = branchPane, branchGroup("br"+escape) }
	for _, item := range []struct {
		name string
		show func(m *model) *model
	}{
		{"General", func(m *model) *model { return m }},
		{"a category", func(m *model) *model { openCategory(m); return m }},
		{"a task's details", func(m *model) *model {
			openCategory(m)
			pressKey(t, m, "right")
			return m
		}},
		{"the README.md group", func(m *model) *model {
			m.general.open = group{kind: rowReadme, name: readmeGroup}
			return m
		}},
		{"a README heading", func(m *model) *model {
			m.general.open = group{kind: rowReadmeHeading, name: "heading" + escape}
			return m
		}},
		{"a README task's details", func(m *model) *model {
			m.general.open = group{kind: rowReadmeHeading, name: "heading" + escape}
			pressKey(t, m, "right")
			return m
		}},
		{"Branches", func(m *model) *model { m.focus = branchPane; return m }},
		{"a branch", func(m *model) *model { openBranch(m); return m }},
		{"deleting a category", func(m *model) *model { return press(m, "backspace") }},
		{"deleting a task", func(m *model) *model { openCategory(m); return press(m, "backspace") }},
		{"deleting a branch", func(m *model) *model {
			m.focus = branchPane
			return press(m, "backspace")
		}},
		{"clearing a category", func(m *model) *model { openCategory(m); return press(m, "X") }},
		{"clearing a branch", func(m *model) *model { openBranch(m); return press(m, "X") }},
		{"the status after deleting a task", func(m *model) *model {
			openCategory(m)
			return press(press(m, "backspace"), "y")
		}},
		{"the status after deleting a category", func(m *model) *model {
			return press(press(m, "backspace"), "y")
		}},
		{"the status after clearing", func(m *model) *model {
			openBranch(m)
			return press(press(m, "X"), "y")
		}},
	} {
		t.Run(item.name, func(t *testing.T) {
			m := item.show(controlModel(t))
			screens := []string{m.View().Content}
			// The compositor that draws a dialog over the screen may swallow
			// what it can't place, so the dialog is checked as it is drawn too.
			if d, ok := m.overlay.(dialog); ok {
				screens = append(screens, d.view(m.theme, 100, 30))
			}
			for _, screen := range screens {
				if strings.Contains(screen, escape) || strings.Contains(screen, "\x1b]") {
					t.Fatalf("the escape sequence reached the screen:\n%q", screen)
				}
			}
		})
	}
}

func TestCategorySuggestionsLeaveOutNamesWithControlCharacters(t *testing.T) {
	input := textinput.New()
	input.Focus()
	suggestCategories(&input, []string{"cat" + escape, "cats"})
	input.SetValue("cat")
	if got := input.View(); strings.Contains(got, escape) || input.CurrentSuggestion() != "cats" {
		t.Fatalf("input shows %q, suggesting %q, want only cats", got, input.CurrentSuggestion())
	}
}
