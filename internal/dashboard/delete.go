package dashboard

import (
	"fmt"
	"strings"

	"github.com/nebarg/todo-cli/internal/store"
	"github.com/nebarg/todo-cli/internal/ui"
)

// startDelete asks to delete the selected task of todo.md, or every task of
// the selected category or branch, done or not.
func (m *model) startDelete() {
	if m.readmeSelected() {
		m.status = readmeReadOnly
		return
	}
	// The All tasks view lists only tasks, over a General or Branches row
	// that may be a group.
	if row, ok := m.selectedNavigationRow(); ok && !row.isTask() && m.all == nil {
		m.startGroupDelete(row)
		return
	}
	selected, ok := m.selectedTask()
	if !ok {
		if m.activePane() == sourcePane {
			m.status = "File todos are read only"
		} else {
			m.status = "Select a task to delete"
		}
		return
	}
	removal, err := store.PlanRemove(m.file, []store.Task{selected})
	if err != nil {
		m.writeFailed(err)
		return
	}
	_, subtasks := m.selectedSubtasks()
	m.overlay = &removalConfirmation{
		removal: removal,
		title:   fmt.Sprintf("Delete \"%s\"?", selected.Text),
		notes:   []string{goesWithIt(selected, subtasks), emptiedGroups(removal)},
		action:  "delete",
		done:    fmt.Sprintf("Deleted \"%s\"", selected.Text),
	}
	m.status = ""
}

// startGroupDelete asks to delete every task of a category or branch row,
// which takes its heading too once nothing else is under it.
func (m *model) startGroupDelete(row navigationRow) {
	if row.kind == rowReadme {
		m.status = readmeReadOnly
		return
	}
	tasks := rowTasks(m.rowsIn(m.activePane(), group{kind: row.kind, name: row.name}))
	removal, err := store.PlanRemove(m.file, tasks)
	if err != nil {
		m.writeFailed(err)
		return
	}
	kind := "category"
	if row.kind == rowBranch {
		kind = "branch"
	}
	group := fmt.Sprintf("the \"%s\" %s and its %s", row.name, kind, taskCount(len(removal.Tasks)))
	m.overlay = &removalConfirmation{
		removal: removal,
		title:   "Delete " + group + "?",
		notes:   []string{openAndDone(removal.Tasks)},
		action:  "delete",
		done:    "Deleted " + group,
	}
	m.status = ""
}

// goesWithIt names what t takes with it, as in "Its details and 2 subtasks go
// too.", or is "" for a task with neither.
func goesWithIt(t store.Task, subtasks int) string {
	var parts []string
	if strings.TrimSpace(t.Details) != "" {
		parts = append(parts, "details")
	}
	if subtasks > 0 {
		parts = append(parts, ui.Plural(subtasks, "subtask", "subtasks"))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Its " + ui.JoinNames(parts) + " go too."
}

// openAndDone counts tasks as "2 open, 1 done", leaving out a count of none.
func openAndDone(tasks []store.Task) string {
	done := completedCount(tasks)
	var counts []string
	if open := len(tasks) - done; open > 0 {
		counts = append(counts, fmt.Sprintf("%d open", open))
	}
	if done > 0 {
		counts = append(counts, fmt.Sprintf("%d done", done))
	}
	return strings.Join(counts, ", ")
}
