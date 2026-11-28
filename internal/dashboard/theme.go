package dashboard

import "github.com/nebarg/todo-cli/internal/ui"

// branchLabel names a branch with the branch icon before it.
func branchLabel(icons ui.Icons, name string) string {
	return icons.Branch + " " + name
}
