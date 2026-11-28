package scan

import (
	"strings"
	"testing"

	"github.com/nebarg/todo-cli/internal/level"
)

// FuzzFileTodos reads any file by its name's comment syntax, and checks each
// to-do found is on one of its lines, which holds the marker, with a
// category or a level todo-system accepts but not both.
func FuzzFileTodos(f *testing.F) {
	f.Add("x.go", "// TODO: a\n/* todo0 b */ x := \"todo\" // todo@cat c\n")
	f.Add("x.py", "'''todo'''\n# todo1 x\n\"\"\"\ntodo\n\"\"\"\n")
	f.Add("page.html", "<?php // @todo fix ?>\n<!-- TODO(gb): later -->\n")
	f.Add("Makefile", "# todo000 now\n")
	f.Add("notes", "foo # TODO(bar): baz\n")
	f.Fuzz(func(t *testing.T, name, content string) {
		lines := strings.Count(content, "\n") + 1
		for _, m := range fileTodos(name, content) {
			switch {
			case m.Path != name || m.Line < 1 || m.Line > lines:
				t.Fatalf("%+v is not on one of %q's %d lines", m, name, lines)
			case !containsTodo(m.Text):
				t.Fatalf("%+v: its line has no marker", m)
			case m.Category != "" && m.Level != "":
				t.Fatalf("%+v has a category and a level", m)
			case m.Level != "" && !level.Valid(m.Level):
				t.Fatalf("%+v has a level todo-system doesn't accept", m)
			}
		}
	})
}

// FuzzIgnoreRules reads any gitignore and matches its rules against a path.
func FuzzIgnoreRules(f *testing.F) {
	f.Add("*.log\n!keep.log\nbuild/\n/top.go\na/**/z.go\n[!x]y.go\n\\#lit\ntail\\ \n", "a/b/z.go")
	f.Add("**/gen/\nlogs/**\n!logs/kept.go\n[A-C]x.go\n", "logs/kept.go")
	f.Fuzz(func(t *testing.T, content, path string) {
		// Each ** tries every split of the path, so a rule with many of them
		// takes time exponential in their number; real gitignores have few.
		if strings.Count(content, "**") > 4 || strings.Count(path, "/") > 8 {
			t.Skip("too many ** or path segments")
		}
		segments := strings.Split(path, "/")
		scope := ignoreScope{inRepo: true, rules: parseIgnore(content, 0)}
		for _, foldCase := range []bool{false, true} {
			scope.foldCase = foldCase
			scope.ignores(segments, false)
			scope.ignores(segments, true)
		}
	})
}
