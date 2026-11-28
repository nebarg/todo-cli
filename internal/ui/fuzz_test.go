package ui

import (
	"strings"
	"testing"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// FuzzInline draws any Markdown text, and checks that the only control
// characters left are the escapes of the styles it is drawn in.
func FuzzInline(f *testing.F) {
	for _, seed := range []string{
		"**bold** _it_ ~~struck~~ `code`",
		`\* a*b**c* snake_case 2 * 3 **kwargs`,
		"``a ` b`` *a**b*",
		"~/notes ~one~ ~~~x~~~",
		"text\x1b]0;title\x07 \u009b2J\ttab",
		"```\ncode \x1b[2J\n```\nafter",
	} {
		f.Add(seed)
	}
	theme := DefaultAppearance().Theme(Terminal{})
	f.Fuzz(func(t *testing.T, text string) {
		drawn := append([]string{theme.Inline(text, lipgloss.NewStyle())}, theme.MarkdownLines(text)...)
		for _, line := range drawn {
			if plain := ansi.Strip(line); strings.ContainsFunc(plain, unicode.IsControl) {
				t.Fatalf("drawing %q left control characters: %q", text, plain)
			}
		}
	})
}
