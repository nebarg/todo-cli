package fence

import (
	"slices"
	"strings"
	"testing"
)

func TestInCode(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       []bool
	}{
		{"backticks", "a\n```sh\n# x\n```\nb", []bool{false, true, true, true, false}},
		{"tildes", "~~~\n```\n~~~\nb", []bool{true, true, true, false}},
		{"a shorter fence doesn't close a longer one", "````\n```\n````\nb", []bool{true, true, true, false}},
		{"a longer fence closes a shorter one", "```\nx\n`````\nb", []bool{true, true, true, false}},
		{"text after a fence doesn't close it", "```\n``` x\n```\nb", []bool{true, true, true, false}},
		{"backticks with a backtick after them are inline code", "```code``` x\nb", []bool{false, false}},
		{"an indented fence", "- a\n  ```\n  # x\n  ```\n- b", []bool{false, true, true, true, false}},
		{"blank lines stay in the block", "  ```\n\n  x\n  ```", []bool{true, true, true, true}},
		{"a tab is indented as far as the fence", "  ```\n\tx\n  ```", []bool{true, true, true}},
		{"an outdented line ends the block", "  ```\n  x\n- b\n  y", []bool{true, true, false, false}},
		{"an outdented closing fence still closes it", "  ```\n  x\n```\n- b", []bool{true, true, true, false}},
		{"an outdented line can open a block", "  ```\n```md\n# x", []bool{true, true, true}},
		{"an unclosed block runs to the end", "```\n# x\n- y", []bool{true, true, true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var tracker Tracker
			var got []bool
			for line := range strings.SplitSeq(c.text, "\n") {
				got = append(got, tracker.InCode(line))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("InCode over %q = %v, want %v", c.text, got, c.want)
			}
		})
	}
}
