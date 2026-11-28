package dashboard

import "github.com/nebarg/todo-cli/internal/ui"

// branchLabel names a branch with the branch icon before it.
func branchLabel(theme ui.Theme, name string) string {
	return theme.Icon(ui.IconBranch) + " " + name
}
