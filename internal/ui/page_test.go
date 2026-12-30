package ui

import (
	"slices"
	"testing"
)

func TestPage(t *testing.T) {
	lines := []string{"one", "two", "three", "four"}
	for _, item := range []struct {
		name          string
		lines         []string
		scroll        int
		width, height int
		want          []string
	}{
		{"the top", lines, 0, 10, 2, []string{"one", "two"}},
		{"scrolled", lines, 1, 10, 2, []string{"two", "three"}},
		{"scrolled past the bottom", lines, 9, 10, 2, []string{"three", "four"}},
		{"shorter than the height", lines[:1], 3, 10, 3, []string{"one", "", ""}},
		{"wider than the width", lines, 2, 4, 1, []string{"thr…"}},
		{"nothing", nil, 0, 10, 2, []string{"", ""}},
	} {
		t.Run(item.name, func(t *testing.T) {
			if got := Page(item.lines, item.scroll, item.width, item.height); !slices.Equal(got, item.want) {
				t.Fatalf("page = %q, want %q", got, item.want)
			}
		})
	}
	if !slices.Equal(lines, []string{"one", "two", "three", "four"}) {
		t.Fatalf("Page changed the lines it was given: %q", lines)
	}
}

func TestScroll(t *testing.T) {
	for _, item := range []struct {
		scroll, delta, bottom, want int
	}{
		{0, 1, 5, 1},
		{0, -1, 5, 0},
		{5, 1, 5, 5},
		{9, -1, 5, 4}, // the bottom has moved up since
		{0, 1, 0, 0},
	} {
		if got := Scroll(item.scroll, item.delta, item.bottom); got != item.want {
			t.Errorf("Scroll(%d, %d, %d) = %d, want %d", item.scroll, item.delta, item.bottom, got, item.want)
		}
	}
}
