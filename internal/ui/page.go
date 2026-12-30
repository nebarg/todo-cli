package ui

import "github.com/charmbracelet/x/ansi"

// Page is the height lines of a longer page that show at scroll, each cut to
// width, with blank lines after a page that is shorter.
func Page(lines []string, scroll, width, height int) []string {
	start := min(scroll, PageBottom(len(lines), height))
	page := make([]string, height)
	for i, line := range lines[start:min(len(lines), start+height)] {
		page[i] = ansi.Truncate(line, width, "…")
	}
	return page
}

// PageBottom is the furthest a page of total lines scrolls in height: its last
// line at the bottom.
func PageBottom(total, height int) int { return max(0, total-height) }

// Scroll is scroll moved by delta lines, stopping at the top and at bottom, so
// scrolling back the other way moves straight away. scroll is brought within
// bottom first, as a resize or a change to the page can move the bottom above it.
func Scroll(scroll, delta, bottom int) int {
	return max(0, min(min(scroll, bottom)+delta, bottom))
}
