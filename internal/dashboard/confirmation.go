package dashboard

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/store"
	"github.com/nebarg/todo-cli/internal/ui"
)

// removalConfirmation is a planned clear or delete waiting for the user to
// confirm it. Its text is plain and names things from the file, so it is
// cleaned as ui.CleanDisplay does when drawn.
type removalConfirmation struct {
	removal store.Removal
	title   string   // the question
	notes   []string // what goes with the tasks, where a blank note is left out
	action  string   // what y does, such as "delete"
	done    string   // the status that reports it once it is applied
}

// removalConfirmedMsg is a clear or delete the user confirmed, with the
// status that reports it.
type removalConfirmedMsg struct {
	removal store.Removal
	status  string
}

// update confirms on y; any other key cancels, so a stray key never deletes
// anything.
func (c *removalConfirmation) update(msg tea.Msg) (overlay, tea.Msg, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	switch {
	case !ok:
		return c, nil, nil
	case key.String() == "y":
		return nil, removalConfirmedMsg{c.removal, c.done}, nil
	}
	return nil, nil, nil
}

func (c *removalConfirmation) view(theme ui.Theme, _, _ int) string {
	const width = 48
	lines := []string{theme.TitleStyle.Render(ansi.Wrap(ui.CleanDisplay(c.title), width, ""))}
	for _, note := range c.notes {
		if note != "" {
			lines = append(lines, theme.MutedStyle.Render(ansi.Wrap(ui.CleanDisplay(note), width, "")))
		}
	}
	lines = append(lines, "", theme.RenderHints([]ui.KeyHint{{Key: "y", Label: c.action}, {Key: "esc", Label: "cancel"}}))
	return theme.Dialog(ui.RoleError).Padding(0, 2).Render(ui.OnBackground(strings.Join(lines, "\n"), theme.Color(ui.RoleModal)))
}
