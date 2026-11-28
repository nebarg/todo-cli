package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestLongZeroLevelsAreShortened(t *testing.T) {
	for level, want := range map[string]string{"": "", "1": "1", "0": "0", "000": "000", "0000": "0x4", "000000000": "0x9", "0000000000": "0x9+"} {
		if got := LevelLabel(level); got != want {
			t.Errorf("LevelLabel(%q) = %q, want %q", level, got, want)
		}
	}
}

func TestGroupRowCleansItsNameAndNote(t *testing.T) {
	row := GroupRow{Marker: "> ", Name: "cat\x1b]0;pwned\x07", Note: "note\x1b[2J", Count: "1/2"}
	got := ansi.Strip(row.Render(DefaultAppearance().Theme(Terminal{}), 40, false))
	if strings.ContainsAny(got, "\x1b\x07") || !strings.Contains(got, "cat ]0;pwned ") || !strings.Contains(got, "note [2J") {
		t.Fatalf("row = %q, want the control characters as spaces", got)
	}
}
