package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestBreadcrumbCleansItsParts(t *testing.T) {
	got := DefaultAppearance().Theme(Terminal{}).Breadcrumb([]string{"General", "@cat\x1b]0;pwned\x07"}, "1/2", 80)
	if strings.ContainsAny(ansi.Strip(got), "\x1b\x07") || !strings.Contains(got, "@cat ]0;pwned ") {
		t.Fatalf("breadcrumb = %q, want the control characters as spaces", got)
	}
}
