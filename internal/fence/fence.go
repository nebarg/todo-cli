// Package fence finds Markdown's fenced code blocks a line at a time, so the
// task file, the README and the details drawn in the dashboard agree on what
// is code.
package fence

import "strings"

// Tracker reads lines of Markdown in order and tells which are in a fenced
// code block. Its zero value is outside one.
type Tracker struct {
	marker string // the run of backticks or tildes that opened the block, or "" outside one
	indent int    // the opening fence's indent
}

// InCode reads the next line and reports whether it is part of a fenced code
// block: a fence or a line between two. A block ends at a closing fence: a
// run of its marker at least as long, and nothing else. It also ends before a
// line that isn't blank and is indented less than its opening fence, as the
// list item holding it does, so a fence left open in a task's details can't
// swallow the tasks after it. A block left open otherwise runs to the end.
func (t *Tracker) InCode(line string) bool {
	if t.marker != "" {
		if closes(line, t.marker) {
			t.marker = ""
			return true
		}
		if strings.TrimSpace(line) == "" || indent(line) >= t.indent {
			return true
		}
		t.marker = ""
	}
	if marker := opening(line); marker != "" {
		t.marker, t.indent = marker, indent(line)
		return true
	}
	return false
}

// opening is the run of three or more backticks or tildes that opens a
// fenced code block on line, or "" when line doesn't open one.
func opening(line string) string {
	line = strings.TrimLeft(line, " ")
	for _, marker := range []string{"`", "~"} {
		rest := strings.TrimLeft(line, marker)
		run := line[:len(line)-len(rest)]
		// A backtick in the info string makes the line inline code instead.
		if len(run) >= 3 && (marker == "~" || !strings.Contains(rest, "`")) {
			return run
		}
	}
	return ""
}

// closes reports whether line closes the block that marker opened.
func closes(line, marker string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, marker) && strings.Trim(line, marker[:1]) == ""
}

// indent is the width of line's leading spaces and tabs, a tab reaching the
// next multiple of four as in Markdown.
func indent(line string) int {
	width := 0
	for _, r := range line {
		switch r {
		case ' ':
			width++
		case '\t':
			width += 4 - width%4
		default:
			return width
		}
	}
	return width
}
