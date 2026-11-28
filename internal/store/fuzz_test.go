package store

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// FuzzDecode checks that a file read as lines is written back as it was,
// whenever its line endings agree. A file with mixed endings is written back
// with its first line's, so it is left out.
func FuzzDecode(f *testing.F) {
	for _, seed := range []string{"", "- [ ] a\n", "- [ ] a\r\n- [x] b\r\n", "\ufeff# h\n\n- b", "a\r", "\r\r\n"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		text := string(data)
		if crlf := strings.Count(text, "\r\n"); crlf != 0 && crlf != strings.Count(text, "\n") {
			t.Skip("mixed line endings")
		}
		lines, format := decode(data)
		if got := format.encode(lines); got != text {
			t.Fatalf("encode(decode(%q)) = %q", text, got)
		}
	})
}

// FuzzToggle toggles one task of a task file just read. The write is never
// refused as a changed task, and the file then has the same tasks, with one
// more or one fewer done.
func FuzzToggle(f *testing.F) {
	f.Add([]byte("- [ ] a !high\n\n  details\n\n  - [x] sub\n\n# cat\n\n- b\n- [ ] c !low\n\n# Branches\n\n## x\n\n- [ ] d\n"), uint8(0))
	f.Add([]byte("```\n- [ ] in code\n```\n- [x] after\n  - [ ] sub\n"), uint8(1))
	f.Add([]byte("- [ ] low !low\r\n- [ ] high !high\r\n"), uint8(0))
	f.Fuzz(func(t *testing.T, data []byte, pick uint8) {
		before := Parse(data)
		if len(before) == 0 {
			return
		}
		path := filepath.Join(t.TempDir(), "todo.md")
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		selected := before[int(pick)%len(before)]
		if err := Toggle(path, selected); err != nil {
			t.Fatalf("Toggle(%+v) = %v", selected, err)
		}
		after, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := titles(after), titles(before); !slices.Equal(got, want) {
			t.Fatalf("tasks after toggling %q:\n got  %q\n want %q", selected.Text, got, want)
		}
		want := doneCount(before) + 1
		if selected.Done {
			want = doneCount(before) - 1
		}
		if got := doneCount(after); got != want {
			t.Fatalf("done tasks after toggling %q = %d, want %d", selected.Text, got, want)
		}
	})
}

// titles are the tasks' titles and priorities, sorted. A plain list item's
// title can start with a space that its checkbox, once added, takes up.
func titles(tasks []Task) []string {
	result := make([]string, len(tasks))
	for i, t := range tasks {
		result[i] = strings.TrimSpace(t.Text) + priorityToken(t.Priority)
	}
	slices.Sort(result)
	return result
}

func doneCount(tasks []Task) int {
	n := 0
	for _, t := range tasks {
		if t.Done {
			n++
		}
	}
	return n
}
