package dashboard

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/nebarg/todo-cli/internal/store"
	"github.com/nebarg/todo-cli/internal/ui"
)

type modalMode int

const (
	modalAddGeneral modalMode = iota
	modalAddBranch
	modalAddSubtask
	modalEdit
)

type taskModal struct {
	mode          modalMode
	saveKey       string // the save key the footer offers
	selected      store.Task
	parent        store.Task // the task a new subtask goes under
	file          string
	target        store.Section
	onCurrent     bool // target is the current Git branch, which Git's answer may update
	branches      []string
	branchCursor  int
	branchFresh   bool
	title         textarea.Model
	scope         textinput.Model
	details       textarea.Model
	openedDetails string // the Details field's value as loading the task's details left it
	field         int    // titleField, scopeField or detailsField
	history       [fieldCount]undoHistory
	err           error
}

const (
	titleField = iota
	scopeField
	detailsField
	fieldCount
)

// startTaskModal opens the task form. A branch form starts with the branches
// Git last listed, and takes a fresh list when Git answers in the background.
func (m *model) startTaskModal(mode modalMode) tea.Cmd {
	modal := &taskModal{mode: mode, file: m.file, saveKey: m.saveKey()}
	var check tea.Cmd
	if mode == modalAddGeneral && m.all == nil && m.activePane() == generalPane && m.general.open.kind == rowCategory {
		modal.target.Category = m.general.open.name
	}
	if mode == modalAddBranch {
		modal.branches, modal.target.Branch, check = m.localBranches, m.currentBranch, m.checkBranches()
		modal.onCurrent = true
		if m.all == nil && m.activePane() == branchPane && m.branch.open != (group{}) {
			modal.target.Branch, modal.onCurrent = m.branch.open.name, false
		}
	}
	if mode == modalEdit {
		selected, ok := m.selectedTask()
		if !ok {
			m.status = "Select a Markdown task to edit"
			return nil
		}
		if selected.Branch != "" && !selected.Subtask {
			modal.branches, check = m.localBranches, m.checkBranches()
		}
		modal.selected = selected
		modal.target = selected.Section
	}
	if mode == modalAddSubtask {
		parent, ok := m.selectedParent()
		if !ok {
			m.status = "Open a Markdown task's details to add a subtask"
			return nil
		}
		modal.parent, modal.target = parent, parent.Section
	}
	modal.title = textarea.New()
	modal.scope = textinput.New()
	modal.details = textarea.New()
	modal.setTheme(m.theme)
	modal.title.Prompt = ""
	modal.title.ShowLineNumbers = false
	modal.title.Placeholder = "What needs doing?"
	modal.title.SetHeight(2)
	modal.scope.Prompt = ""
	if modal.branchScope() {
		modal.scope.Placeholder = "Search local branches, or name a new one"
		modal.scope.SetValue(modal.target.Branch)
		modal.branchCursor = slices.Index(modal.branchChoices(), modal.target.Branch)
	} else {
		modal.scope.Placeholder = "Optional category"
		modal.scope.SetValue(modal.target.Category)
		suggestCategories(&modal.scope, m.categoryNames())
	}
	modal.details.Prompt = ""
	modal.details.ShowLineNumbers = false
	modal.details.Placeholder = "Add context, steps, or links…"
	if mode == modalEdit {
		modal.title.SetValue(modal.selected.Text)
		modal.details.SetValue(modal.selected.Details)
		modal.openedDetails = modal.details.Value()
	}
	modal.resize(m.theme, m.width, m.height)
	m.overlay = modal
	m.status = ""
	return tea.Batch(modal.title.Focus(), check)
}

// taskSavedMsg is a task the form added or edited, as it now is: its title,
// category and branch, with its line before the edit.
type taskSavedMsg struct {
	task  store.Task
	added bool
	moved bool // an edit filed it under another category or branch
}

// taskSaved follows a new task, or one an edit moved to another category or
// branch, to where it now lives.
func (m *model) taskSaved(msg taskSavedMsg) (tea.Model, tea.Cmd) {
	var changed []store.Task
	if !msg.added {
		changed = append(changed, msg.task)
	}
	if err := m.refresh(changed...); err != nil {
		m.status = err.Error()
		return m, nil
	}
	switch {
	case msg.added || msg.moved && m.all == nil:
		m.all = nil
		m.focus = generalPane
		if msg.task.Branch != "" {
			m.focus = branchPane
		}
		m.reveal(msg.task)
	case m.all != nil:
		m.selectInAllTasks(msg.task)
	}
	m.detailScroll = 0
	m.status = ""
	return m, nil
}

// update records what each message changes in the fields, so ctrl+z can
// undo it, apart from undo and redo themselves.
func (f *taskModal) update(msg tea.Msg) (overlay, tea.Msg, tea.Cmd) {
	before := f.fieldStates()
	switch msg := msg.(type) {
	case tea.PasteMsg:
		cmd := f.updateField(msg, true)
		f.recordEdits(before, true)
		return f, nil, cmd
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, formKeys.Undo):
			f.restore(f.history[f.field].undo(f.fieldState(f.field)))
			return f, nil, nil
		case key.Matches(msg, formKeys.Redo):
			f.restore(f.history[f.field].redo(f.fieldState(f.field)))
			return f, nil, nil
		}
		next, out, cmd := f.key(msg)
		f.recordEdits(before, false)
		return next, out, cmd
	}
	return f, nil, nil
}

func (f *taskModal) fieldStates() [fieldCount]textState {
	var states [fieldCount]textState
	for field := range states {
		states[field] = f.fieldState(field)
	}
	return states
}

func (f *taskModal) fieldState(field int) textState {
	switch field {
	case titleField:
		return textareaState(f.title)
	case scopeField:
		return textinputState(f.scope)
	}
	return textareaState(f.details)
}

// recordEdits adds each field's change since before to its history. alone
// makes each change a step of its own, as for a paste.
func (f *taskModal) recordEdits(before [fieldCount]textState, alone bool) {
	for field, state := range before {
		f.history[field].record(state, f.fieldState(field), alone)
	}
}

// restore puts the focused field back as an undo or redo left it, when there
// was one to make.
func (f *taskModal) restore(state textState, ok bool) {
	if !ok {
		return
	}
	f.err = nil
	switch f.field {
	case titleField:
		setTextarea(&f.title, state)
	case scopeField:
		setTextinput(&f.scope, state)
		if f.branchScope() {
			f.branchFresh = false
			f.resetBranchCursor()
		}
	default:
		setTextarea(&f.details, state)
	}
}

func (f *taskModal) view(theme ui.Theme, width, height int) string {
	width, height = f.dimensions(width, height)
	return f.render(theme, width, height)
}

func (f *taskModal) key(msg tea.KeyPressMsg) (overlay, tea.Msg, tea.Cmd) {
	switch {
	case key.Matches(msg, formKeys.Cancel):
		f.title.Blur()
		f.scope.Blur()
		f.details.Blur()
		return nil, nil, nil
	case key.Matches(msg, formKeys.Save):
		if err := f.save(); err != nil {
			f.err = err
			return f, nil, nil
		}
		return nil, f.saved(), nil
	case key.Matches(msg, formKeys.Tab):
		switch {
		case f.field != scopeField:
		case f.branchScope():
			f.acceptBranch()
		case completeCategory(&f.scope):
			return f, nil, nil
		}
		return f, nil, f.focusField(f.stepField(1))
	case key.Matches(msg, formKeys.ShiftTab):
		return f, nil, f.focusField(f.stepField(-1))
	case key.Matches(msg, formKeys.Down):
		if f.branchScope() && f.field == scopeField {
			if count := len(f.branchChoices()); count > 0 {
				f.branchCursor = (f.branchCursor + 1) % count
			}
			return f, nil, nil
		}
		if f.field == titleField && f.title.Line() < strings.Count(f.title.Value(), "\n") {
			break
		}
		if f.field != detailsField {
			return f, nil, f.focusField(f.stepField(1))
		}
	case key.Matches(msg, formKeys.Enter):
		if f.field == scopeField {
			if f.branchScope() {
				f.acceptBranch()
			}
			return f, nil, f.focusField(detailsField)
		}
	case key.Matches(msg, formKeys.Up):
		if f.field == titleField && f.title.Line() == 0 {
			return f, nil, nil
		}
		if f.field == scopeField {
			if f.branchScope() {
				if count := len(f.branchChoices()); count > 0 {
					f.branchCursor = (f.branchCursor - 1 + count) % count
				}
				return f, nil, nil
			}
			return f, nil, f.focusField(0)
		}
		if f.field == detailsField && f.details.Line() == 0 {
			return f, nil, f.focusField(f.stepField(-1))
		}
	}
	return f, nil, f.updateField(msg, msg.Text != "")
}

// updateField passes msg, a paste or a key the form doesn't use itself, to the
// focused field. insertsText is whether msg puts text in, which replaces a
// branch the form filled in rather than extending it; any other key edits it.
func (f *taskModal) updateField(msg tea.Msg, insertsText bool) tea.Cmd {
	f.err = nil
	var cmd tea.Cmd
	switch f.field {
	case titleField:
		f.title, cmd = f.title.Update(msg)
	case scopeField:
		if f.branchScope() && f.branchFresh && insertsText {
			f.scope.SetValue("")
		}
		f.scope, cmd = f.scope.Update(msg)
		if f.branchScope() {
			f.branchFresh = false
			f.resetBranchCursor()
		}
	default:
		f.details, cmd = f.details.Update(msg)
	}
	return cmd
}

// branchScope is true when the task is filed under a branch, so the scope
// field picks a local branch rather than taking a category.
func (f *taskModal) branchScope() bool {
	return !f.subtaskForm() && (f.mode == modalAddBranch || f.mode == modalEdit && f.selected.Branch != "")
}

// subtaskForm is true for a subtask's form, which has no Category or Branch
// field, as a subtask keeps its task's.
func (f *taskModal) subtaskForm() bool {
	return f.mode == modalAddSubtask || f.mode == modalEdit && f.selected.Subtask
}

// stepField is the field step places from the focused one in the form's
// order, wrapping round at either end.
func (f *taskModal) stepField(step int) int {
	fields := []int{titleField, scopeField, detailsField}
	if f.subtaskForm() {
		fields = []int{titleField, detailsField}
	}
	return fields[ui.Wrap(slices.Index(fields, f.field), step, len(fields))]
}

func (f *taskModal) focusField(field int) tea.Cmd {
	f.field = field
	f.history[field].breakRun()
	f.title.Blur()
	f.scope.Blur()
	f.details.Blur()
	if field == titleField {
		return f.title.Focus()
	}
	if field == scopeField {
		if f.branchScope() {
			f.branchFresh = true
		}
		return f.scope.Focus()
	}
	return f.details.Focus()
}

func (f *taskModal) save() error {
	switch {
	case f.mode == modalAddSubtask:
		return store.AddSubtask(f.file, f.parent, f.taskTitle(), f.detailsText())
	case f.subtaskForm():
		return store.Edit(f.file, f.selected, f.taskTitle(), f.detailsText(), f.selected.Section)
	}
	if f.branchScope() {
		f.target.Branch = f.chosenBranch()
		if f.target.Branch == "" {
			return errors.New("choose or type a branch")
		}
	} else {
		f.target.Category = store.NormalizeCategory(f.scope.Value())
	}
	if f.mode == modalEdit {
		return store.Edit(f.file, f.selected, f.taskTitle(), f.detailsText(), f.target)
	}
	return store.Add(f.file, f.taskTitle(), f.detailsText(), store.PriorityNone, f.target)
}

// saved describes the task save wrote, for the model to follow.
func (f *taskModal) saved() taskSavedMsg {
	text, p := store.SplitPriority(f.taskTitle())
	if p == store.PriorityNone {
		p = f.selected.Priority
	}
	task := store.Task{Text: text, Section: f.target, Line: f.selected.Line, Done: f.selected.Done, Priority: p, Subtask: f.subtaskForm()}
	moved := f.mode == modalEdit && !f.target.Same(f.selected.Section)
	return taskSavedMsg{task: task, added: f.mode != modalEdit, moved: moved}
}

func (f *taskModal) taskTitle() string {
	return strings.Join(strings.Fields(f.title.Value()), " ")
}

// detailsText is the details save writes: the task's own while the Details
// field still holds what the form loaded into it, and the field's text once
// it has changed. The textarea writes a tab as spaces, so an untouched field
// can differ from the details it was given.
func (f *taskModal) detailsText() string {
	if f.details.Value() == f.openedDetails {
		return f.selected.Details
	}
	return f.details.Value()
}

func (f *taskModal) matchingBranches() []string {
	query := strings.ToLower(strings.TrimSpace(f.scope.Value()))
	var matches []string
	for _, branch := range f.branches {
		if strings.Contains(strings.ToLower(branch), query) {
			matches = append(matches, branch)
		}
	}
	if query != "" {
		rank := func(branch string) int {
			name := strings.ToLower(branch)
			if name == query {
				return 0
			}
			if strings.HasPrefix(name, query) {
				return 1
			}
			return 2
		}
		slices.SortStableFunc(matches, func(a, b string) int { return cmp.Compare(rank(a), rank(b)) })
	}
	return matches
}

// branchChoices are the local branches matching what's typed, then the typed
// name itself when Git has no branch of that name, as the task may be for a
// branch not created yet.
func (f *taskModal) branchChoices() []string {
	choices := f.matchingBranches()
	if name := strings.TrimSpace(f.scope.Value()); name != "" && !slices.Contains(f.branches, name) {
		choices = append(choices, name)
	}
	return choices
}

// setBranches takes a fresh list of local branches and the current branch,
// keeping the highlighted suggestion while Git still has it. A form still
// showing the current branch it opened with moves to the new current branch.
func (f *taskModal) setBranches(branches []string, current string) {
	highlighted := ""
	if choices := f.branchChoices(); f.branchCursor >= 0 && f.branchCursor < len(choices) {
		highlighted = choices[f.branchCursor]
	}
	if f.onCurrent && f.scope.Value() == f.target.Branch {
		f.target.Branch = current
		f.scope.SetValue(current)
		highlighted = current
	}
	f.branches = branches
	f.branchCursor = slices.Index(f.branchChoices(), highlighted)
}

func (f *taskModal) resetBranchCursor() {
	if strings.TrimSpace(f.scope.Value()) == "" {
		f.branchCursor = -1
	} else {
		f.branchCursor = 0
	}
}

// chosenBranch is the highlighted choice, or "" when there's none, such as
// when Git no longer lists the one that was highlighted.
func (f *taskModal) chosenBranch() string {
	if choices := f.branchChoices(); f.branchCursor >= 0 && f.branchCursor < len(choices) {
		return choices[f.branchCursor]
	}
	return ""
}

// acceptBranch fills the field with the chosen branch, keeping it
// highlighted even where a local branch's name contains it.
func (f *taskModal) acceptBranch() {
	if branch := f.chosenBranch(); branch != "" {
		f.scope.SetValue(branch)
		f.branchCursor = slices.Index(f.branchChoices(), branch)
		f.branchFresh = true
	}
}

func (f *taskModal) branchSuggestions(theme ui.Theme, width int) []string {
	rows := 2
	choices := f.branchChoices()
	lines := make([]string, 0, rows)
	if len(choices) == 0 {
		lines = append(lines, theme.MutedStyle.Render(ansi.Truncate("No local Git branches", width, "…")))
	} else {
		start := max(0, f.branchCursor-rows+1)
		for i := start; i < len(choices) && len(lines) < rows; i++ {
			known := slices.Contains(f.branches, choices[i])
			mark, label := "  ", branchLabel(theme.Icons, choices[i])
			if !known {
				label = theme.Icons.Warning + " " + choices[i] + " not in Git"
			}
			style := theme.MutedStyle
			if i == f.branchCursor {
				mark = "› "
				style = theme.Fg(ui.RoleBranch)
				if !known {
					style = style.Foreground(theme.Color(ui.RoleError))
				}
				if f.field == scopeField {
					style = theme.Selected(style)
				}
			}
			lineWidth := width
			if len(choices) > rows {
				lineWidth = max(1, width-2)
			}
			line := ansi.Truncate(ui.CleanDisplay(mark+label), lineWidth, "…")
			if len(choices) > rows {
				line += strings.Repeat(" ", max(0, lineWidth-ansi.StringWidth(line)))
				thumb := min(rows-1, max(0, f.branchCursor)*rows/len(choices))
				bar := "│"
				if i-start == thumb {
					bar = "┃"
				}
				lines = append(lines, style.Render(line)+theme.MutedStyle.Render(" "+bar))
			} else {
				lines = append(lines, style.Render(line))
			}
		}
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return lines
}

func (f *taskModal) dimensions(width, height int) (int, int) {
	modalHeight := min(height-4, 20)
	if f.branchScope() {
		modalHeight = min(height, max(modalHeight, 13))
	}
	return min(width-2, 76), modalHeight
}

// subtaskFormHeight fits a subtask's form, with its spacer lines and two
// lines of Details, in its border.
const subtaskFormHeight = 12

// isCompact drops spacer lines so add forms still fit short terminals.
func (f *taskModal) isCompact(height int) bool {
	if f.subtaskForm() {
		return height < subtaskFormHeight
	}
	return height < 15 || f.branchScope() && height < 18
}

func (f *taskModal) resize(theme ui.Theme, width, height int) {
	modalWidth, modalHeight := f.dimensions(width, height)
	innerWidth := max(1, modalWidth-6)
	f.title.SetWidth(innerWidth)
	f.title.SetHeight(2)
	f.scope.SetWidth(innerWidth)
	f.details.SetWidth(innerWidth)
	// Details takes whatever height the rest of the layout leaves, measured
	// from the real content so the two can never drift apart.
	f.details.SetHeight(1)
	otherLines := lipgloss.Height(strings.Join(f.contentLines(theme, modalWidth, modalHeight), "\n")) - 1
	f.details.SetHeight(max(2, modalHeight-2*modalBorder-otherLines))
}

const modalBorder = 1

func (f *taskModal) render(theme ui.Theme, width, height int) string {
	return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 2, 0, 1).
		Border(lipgloss.RoundedBorder()).BorderForeground(theme.Color(ui.RoleFocus)).BorderBackground(theme.Color(ui.RoleModal)).
		Background(theme.Color(ui.RoleModal)).Render(strings.Join(f.contentLines(theme, width, height), "\n"))
}

// contentLines lays out the form. Every line starts with a one-cell gutter
// that holds the focus bar beside the active field.
func (f *taskModal) contentLines(theme ui.Theme, width, height int) []string {
	innerWidth := max(1, width-6)
	compact := f.isCompact(height)
	var lines []string
	add := func(focused bool, blocks ...string) {
		gutter := " "
		if focused {
			gutter = theme.Fg(ui.RoleFocus).Render("┃")
		}
		for _, block := range blocks {
			for line := range strings.SplitSeq(block, "\n") {
				lines = append(lines, ui.OnBackground(gutter+line, theme.Color(ui.RoleModal)))
			}
		}
	}
	gap := func() { lines = append(lines, "") }

	add(false, theme.Breadcrumb(f.breadcrumb(theme.Icons), "", innerWidth))
	if !compact {
		gap()
	}
	add(f.field == titleField, ui.OnBackground(f.title.View(), theme.Color(ui.RoleField)))
	if !f.subtaskForm() {
		if !f.branchScope() || !compact {
			gap()
		}
		scopeName := "Category"
		if f.branchScope() {
			scopeName = "Branch"
		}
		add(f.field == scopeField, f.label(theme, scopeName, scopeField), ui.OnBackground(fieldStyle(theme).Width(innerWidth).Render(f.scope.View()), theme.Color(ui.RoleField)))
		if f.branchScope() {
			add(f.field == scopeField, f.branchSuggestions(theme, innerWidth)...)
		}
	}
	if !compact {
		gap()
	}
	add(f.field == detailsField, f.label(theme, "Details", detailsField), ui.OnBackground(f.details.View(), theme.Color(ui.RoleField)))
	if !compact {
		gap()
	}
	add(false, f.footer(theme, innerWidth))
	return lines
}

// breadcrumb names what the form adds or edits, and where: a subtask's form
// puts it under "Task", as the task's details page does, rather than the
// task's text, which may not fit.
func (f *taskModal) breadcrumb(icons ui.Icons) []string {
	switch f.mode {
	case modalAddGeneral:
		return []string{"General", "New task"}
	case modalAddBranch:
		return []string{"Branches", "New task"}
	case modalAddSubtask:
		return append(sectionCrumbs(icons, f.parent.Section), "Task", "New subtask")
	}
	if f.subtaskForm() {
		return append(sectionCrumbs(icons, f.selected.Section), "Task", "Edit subtask")
	}
	return append(sectionCrumbs(icons, f.selected.Section), "Edit task")
}

// sectionCrumbs names a section as the dashboard's breadcrumbs do.
func sectionCrumbs(icons ui.Icons, s store.Section) []string {
	switch {
	case s.Branch != "":
		return []string{"Branches", branchLabel(icons, s.Branch)}
	case s.Category != "":
		return []string{"General", "@" + s.Category}
	}
	return []string{"General"}
}

func (f *taskModal) label(theme ui.Theme, name string, field int) string {
	if f.field == field {
		return theme.TitleStyle.Render(name)
	}
	return theme.MutedStyle.Render(name)
}

func (f *taskModal) footer(theme ui.Theme, width int) string {
	if f.err != nil {
		return errorText(theme, f.err, width)
	}
	save, cancel := ui.KeyHint{Key: f.saveKey, Label: "save"}, ui.Hint(formKeys.Cancel, "cancel")
	hints := []ui.KeyHint{save, cancel, ui.Hint(formKeys.Tab, "next field")}
	if f.field == scopeField && canCompleteCategory(f.scope) {
		hints = []ui.KeyHint{completeHint, save, cancel}
	}
	if f.branchScope() && f.field == scopeField {
		hints = []ui.KeyHint{save, cancel, {Key: "↑↓", Label: "choose"}, ui.Hint(formKeys.Tab, "accept")}
	}
	return theme.FitHints(hints, width)
}

// saveKey is the save key the form's footer offers: enter, with cmd on a Mac
// and ctrl elsewhere, in a terminal that reported keyboard enhancements, as it
// needs them to tell either from enter, and otherwise ctrl+s, which every
// terminal can send.
func (m *model) saveKey() string {
	switch {
	case !m.keyboardEnhanced:
		return "ctrl+s"
	case m.mac:
		return "cmd+enter"
	}
	return "ctrl+enter"
}

// errorText shows a failed save's error where the key hints would be.
func errorText(theme ui.Theme, err error, width int) string {
	return theme.Fg(ui.RoleError).Bold(true).Render(ansi.Truncate(ui.CleanDisplay(errorStatus(err)), width, "…"))
}

// setTheme restyles the form's fields for theme.
func (f *taskModal) setTheme(theme ui.Theme) {
	f.title.SetStyles(fieldAreaStyles(theme))
	f.scope.SetStyles(fieldInputStyles(theme))
	f.details.SetStyles(fieldAreaStyles(theme))
}

func fieldStyle(theme ui.Theme) lipgloss.Style {
	return lipgloss.NewStyle().Background(theme.Color(ui.RoleField))
}

// fieldAreaStyles fills a textarea with the field colour, without the default
// cursor-line highlight, so every field reads as one block.
func fieldAreaStyles(theme ui.Theme) textarea.Styles {
	styles := textarea.DefaultStyles(true)
	state := textarea.StyleState{
		Base:        fieldStyle(theme),
		Text:        fieldStyle(theme).Foreground(theme.Color(ui.RoleStrong)),
		CursorLine:  fieldStyle(theme).Foreground(theme.Color(ui.RoleStrong)),
		Placeholder: fieldStyle(theme).Foreground(theme.Color(ui.RoleMuted)),
		EndOfBuffer: fieldStyle(theme).Foreground(theme.Color(ui.RoleField)),
		Prompt:      fieldStyle(theme),
		Selection:   theme.Selected(fieldStyle(theme)),
	}
	styles.Focused = state
	styles.Blurred = state
	styles.Blurred.Text = fieldStyle(theme).Foreground(theme.Color(ui.RoleText))
	styles.Blurred.CursorLine = styles.Blurred.Text
	styles.Cursor.Color = theme.Color(ui.RoleFocus)
	// An open form is sent only key presses and pastes, so a blinking cursor
	// would just start timers whose messages are dropped.
	styles.Cursor.Blink = false
	return styles
}

func fieldInputStyles(theme ui.Theme) textinput.Styles {
	styles := textinput.DefaultStyles(true)
	state := textinput.StyleState{
		Text:        fieldStyle(theme).Foreground(theme.Color(ui.RoleStrong)),
		Placeholder: fieldStyle(theme).Foreground(theme.Color(ui.RoleMuted)),
		Suggestion:  fieldStyle(theme).Foreground(theme.Color(ui.RoleMuted)),
		Prompt:      fieldStyle(theme),
	}
	styles.Focused = state
	styles.Blurred = state
	styles.Blurred.Text = fieldStyle(theme).Foreground(theme.Color(ui.RoleText))
	styles.Cursor.Color = theme.Color(ui.RoleFocus)
	// An open form is sent only key presses and pastes, so a blinking cursor
	// would just start timers whose messages are dropped.
	styles.Cursor.Blink = false
	return styles
}
