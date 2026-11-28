package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCodeAndHeadingsInDetailsStayInTheirTask(t *testing.T) {
	type want struct {
		text    string
		subtask bool
		details string
		section Section
	}
	general, work, cat := Section{}, Section{Category: "Work"}, Section{Category: "Cat"}
	for _, c := range []struct {
		name, content string
		wants         []want
	}{
		{
			"a fenced comment and checkbox",
			"# Work\n\n- [ ] Setup\n\n  ```sh\n  # install deps\n  - [ ] not a subtask\n  ```\n\n  then ship\n- [ ] Next\n",
			[]want{
				{"Setup", false, "```sh\n# install deps\n- [ ] not a subtask\n```\n\nthen ship", work},
				{"Next", false, "", work},
			},
		},
		{
			"a heading indented into the task",
			"- [ ] Doc\n\n  ## Notes\n  text\n- [ ] Next\n",
			[]want{{"Doc", false, "## Notes\ntext", general}, {"Next", false, "", general}},
		},
		{
			"tildes in a longer backtick fence",
			"- [ ] A\n  ````md\n  ~~~\n  # x\n  ````\n# Cat\n- [ ] B\n",
			[]want{{"A", false, "````md\n~~~\n# x\n````", general}, {"B", false, "", cat}},
		},
		{
			"an unclosed fence ends with its task",
			"- [ ] A\n  ```\n  # x\n# Cat\n- [ ] B\n",
			[]want{{"A", false, "```\n# x", general}, {"B", false, "", cat}},
		},
		{
			"a code block outside the tasks",
			"Notes:\n\n```md\n# Example\n- [ ] example\n```\n\n- [ ] Real\n",
			[]want{{"Real", false, "", general}},
		},
		{
			"a heading outdented from the task starts a section",
			"- [ ] A\n # Cat\n- [ ] B\n",
			[]want{{"A", false, "", general}, {"B", false, "", cat}},
		},
		{
			"code in a subtask's details",
			"- [ ] A\n  - [ ] Sub\n\n    ```\n    # x\n    - [ ] y\n    ```\n",
			[]want{{"A", false, "", general}, {"Sub", true, "```\n# x\n- [ ] y\n```", general}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			tasks := Parse([]byte(c.content))
			if len(tasks) != len(c.wants) {
				t.Fatalf("got %d tasks, want %d: %+v", len(tasks), len(c.wants), tasks)
			}
			for i, w := range c.wants {
				got := tasks[i]
				if got.Text != w.text || got.Subtask != w.subtask || got.Details != w.details || got.Section != w.section {
					t.Errorf("task %d = %q subtask %v details %q section %+v, want %+v", i, got.Text, got.Subtask, got.Details, got.Section, w)
				}
			}
		})
	}
}

const codeDetails = "Run:\n\n```sh\n# install deps\nmake deps\n```"

func TestDetailsWithCodeAreWrittenWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "TODO.md")
	if err := Add(path, "Setup", codeDetails, PriorityNone, Section{Category: "Work"}); err != nil {
		t.Fatal(err)
	}
	// Sorting the section moves Setup with all its details.
	if err := Add(path, "Urgent", "", PriorityHigh, Section{Category: "Work"}); err != nil {
		t.Fatal(err)
	}
	want := "# Work\n\n- [ ] Urgent !high\n\n- [ ] Setup\n\n  Run:\n\n  ```sh\n  # install deps\n  make deps\n  ```\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
	tasks, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[1].Details != codeDetails {
		t.Fatalf("tasks = %+v, want Setup's details %q", tasks, codeDetails)
	}
	if err := Edit(path, tasks[1], "Setup", "just run make", Section{Category: "Work"}); err != nil {
		t.Fatal(err)
	}
	want = "# Work\n\n- [ ] Urgent !high\n\n- [ ] Setup\n\n  just run make\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("after edit, file = %q, want %q", got, want)
	}
}

func TestGeneralTaskIsAddedAfterOneWithAHeadingInItsDetails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "TODO.md")
	content := "- [ ] Setup\n\n  ```sh\n  # install deps\n  ```\n\n# Work\n\n- [ ] Work task\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Add(path, "Later", "", PriorityNone, Section{}); err != nil {
		t.Fatal(err)
	}
	want := "- [ ] Setup\n\n  ```sh\n  # install deps\n  ```\n\n- [ ] Later\n\n# Work\n\n- [ ] Work task\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}

func TestCategoryHeadingInCodeIsNotTheCategory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "TODO.md")
	content := "- [ ] Setup\n\n  ```md\n  # Work\n  ```\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Add(path, "Work task", "", PriorityNone, Section{Category: "Work"}); err != nil {
		t.Fatal(err)
	}
	want := content + "\n# Work\n\n- [ ] Work task\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}
