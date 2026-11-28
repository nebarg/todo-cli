package main

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/editor"
	"github.com/nebarg/todo-cli/internal/filesui"
	"github.com/nebarg/todo-cli/internal/scan"
	"github.com/nebarg/todo-cli/internal/ui"
)

// model runs the file TODO browser full screen, with a header naming the
// directory and a footer of keys.
type model struct {
	dir        string
	levelled   bool
	appearance ui.Appearance // the look the theme is made from on either background
	terminal   ui.Terminal   // what the terminal has reported about itself, which the theme is made for
	theme      ui.Theme
	files      filesui.Model
	status     string
	width      int
	height     int
}

// newModel browses dir, drawn with appearance, listing only the TODOs keep
// accepts when it isn't nil.
func newModel(dir string, exclude scan.Exclude, keep func(scan.Match) bool, appearance ui.Appearance) *model {
	m := &model{dir: dir, levelled: keep != nil, appearance: appearance, theme: appearance.Theme(ui.Terminal{}), files: filesui.New(dir, exclude, keep), width: 100, height: 30}
	m.layoutFiles()
	return m
}

// layoutFiles gives the file browser the theme and the size of the body it is
// drawn in: the terminal less a line each for the header and the footer.
func (m *model) layoutFiles() {
	m.files.SetTheme(m.theme)
	m.files.SetSize(m.width, m.height-2)
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.files.Scan(), tea.RequestBackgroundColor) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layoutFiles()
	case tea.BackgroundColorMsg, tea.ColorProfileMsg:
		m.terminal.Update(msg)
		m.theme = m.appearance.Theme(m.terminal)
		m.layoutFiles()
	case filesui.ScannedMsg:
		cmd := m.files.Update(msg)
		m.status = ""
		if err := m.files.Err(); err != nil {
			m.status = "Scan failed: " + err.Error()
		}
		return m, cmd
	case editor.ClosedMsg:
		m.status = ""
		if msg.Err != nil {
			m.status = msg.Err.Error()
		}
		return m, m.files.Scan()
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.Rescan):
			m.status = ""
			return m, m.files.Scan()
		}
		return m, m.files.Update(msg)
	default:
		return m, m.files.Update(msg)
	}
	return m, nil
}

// keyMap is todo-scan's own keys; the file browser takes the others.
type keyMap struct{ Quit, Rescan key.Binding }

var keys = keyMap{
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c")),
	Rescan: key.NewBinding(key.WithKeys("r")),
}

var pinnedHints = []ui.KeyHint{ui.Hint(keys.Quit, "quit")}

func (m *model) View() tea.View {
	width, height := m.width, m.height
	if ui.TooSmall(width, height) {
		v := tea.NewView("todo-scan · enlarge your terminal\nq quit")
		v.AltScreen = true
		return v
	}
	hints := m.files.Hints()
	if !m.files.Details() {
		hints = append(hints, ui.Hint(keys.Rescan, "rescan"))
	}
	content := m.renderHeader(width) + "\n" + m.files.View() + "\n" + m.theme.Footer(m.status, hints, pinnedHints, width)
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

// renderHeader names the app and the directory on the left, shortening
// the directory from the left, and the number of TODOs on the right.
func (m *model) renderHeader(width int) string {
	bar := lipgloss.NewStyle().Background(m.theme.Color(ui.RoleBar))
	title := m.theme.TitleStyle.Background(m.theme.Color(ui.RoleBar)).Render(" todo-scan ")
	count := countTodos(m.files.Total(), m.levelled)
	if m.files.Loading() {
		count = "scanning…"
	}
	count = bar.Foreground(m.theme.Color(ui.RoleMuted)).Render(count + " ")
	room := max(0, width-ansi.StringWidth(title)-ansi.StringWidth(count)-3)
	dir := ui.CleanDisplay(displayDir(m.dir))
	if ansi.StringWidth(dir) > room {
		dir = "…" + ansi.TruncateLeft(dir, ansi.StringWidth(dir)-room+1, "")
	}
	left := title + bar.Foreground(m.theme.Color(ui.RoleText)).Render(" "+dir)
	gap := bar.Render(strings.Repeat(" ", max(0, width-ansi.StringWidth(left)-ansi.StringWidth(count))))
	return left + gap + count
}

// displayDir writes dir with ~ for the home directory.
func displayDir(dir string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return dir
	}
	if rel, err := filepath.Rel(home, dir); err == nil && filepath.IsLocal(rel) {
		return filepath.Join("~", rel)
	}
	return dir
}
