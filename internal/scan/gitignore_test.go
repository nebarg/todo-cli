package scan

import (
	"bytes"
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestIgnoreRulesMatchGit lists the files of a repository with tricky
// ignore rules, and compares them with the untracked files Git lists, with
// core.ignoreCase set in the repository, the user's configuration or both.
func TestIgnoreRulesMatchGit(t *testing.T) {
	requireGit(t)
	// A blank setting leaves core.ignoreCase out of that configuration.
	cases := []struct{ name, user, repo string }{
		{"case-sensitive", "", "false"},
		{"ignoring case", "", "true"},
		{"ignoring case for the user", "yes", ""},
		{"the repository's setting wins", "true", "false"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { testIgnoreRulesMatchGit(t, c.user, c.repo) })
	}
}

func testIgnoreRulesMatchGit(t *testing.T, userIgnoreCase, repoIgnoreCase string) {
	t.Helper()
	config := t.TempDir()
	gitconfig := "[user]\n\tname = Test\n[core]\n\texcludesFile = " + filepath.Join(config, "ignore") + " ; a comment\n"
	if userIgnoreCase != "" {
		gitconfig += "\tignoreCase = " + userIgnoreCase + "\n"
	}
	writeFiles(t, config, map[string]string{"gitconfig": gitconfig, "ignore": "global-*.go\n"})
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(config, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	dir := t.TempDir()
	gitInit(t, dir)
	// git init sets core.ignoreCase on a file system that ignores case, so
	// it is set before it is removed.
	git(t, dir, "config", "core.ignoreCase", cmp.Or(repoIgnoreCase, "false"))
	if repoIgnoreCase == "" {
		git(t, dir, "config", "--unset", "core.ignoreCase")
	}
	files := map[string]string{
		".git/info/exclude": "from-info.go\n*.tmp\n",
		".gitignore": strings.Join([]string{
			"# a comment", `\#literal.go`, `\!bang.go`, "*.log", "!keep.log", "build/", "!build/rescued.go",
			"/top.go", "docs/*.go", "**/gen/", "a/**/z.go", "logs/**", "!logs/kept.go", "[ab]c.go", "[!x]y.go",
			"q?.go", "dironly/", "trailing.go   ", `space\ .go`, `tail\ `, "sub/**/deep.go", "!global-keep.go", "!wanted.tmp",
			"*.UPPER", "!KEEP.upper", "Mixed/", "/Caps.go", "lower.go", "[A-C]x.go", "Up/**/*.Go",
		}, "\n") + "\n",
		"src/.gitignore":  "*.go\n!keep.go\n/only-here.txt\n",
		"crlf/.gitignore": "*.go\r\n",
	}
	for _, name := range []string{
		"#literal.go", "!bang.go", "a.log", "keep.log", "build/x.go", "build/rescued.go", "top.go", "sub/top.go",
		"docs/a.go", "docs/deep/b.go", "gen/g.go", "src/gen/g.go", "generator.go", "a/z.go", "a/b/z.go",
		"a/b/c/z.go", "b/z.go", "logs/x.go", "logs/kept.go", "ac.go", "bc.go", "cc.go", "ay.go", "xy.go",
		"q1.go", "q12.go", "dironly", "x/dironly/d.go", "trailing.go", "space .go", "tail ", "sub/deep.go",
		"sub/x/deep.go", "src/main.go", "src/keep.go", "src/only-here.txt", "src/x/only-here.txt", "crlf/c.go",
		"from-info.go", "other.tmp", "wanted.tmp", "global-1.go", "global-keep.go",
		"x.upper", "keep.upper", "mixed/m.go", "caps.go", "sub/caps.go", "LOWER.go", "bx.go", "GLOBAL-2.go", "up/a/b.go",
	} {
		files[name] = "x\n"
	}
	writeFiles(t, dir, files)

	got := listedFiles(t, dir)
	want := untrackedFiles(t, dir)
	if !slices.Equal(got, want) {
		t.Fatalf("listed files differ from Git's:\n got  %q\n want %q", got, want)
	}
	// Every rule above should have had something to do.
	if len(got) > len(files)/2 {
		t.Fatalf("only %d of %d files ignored: %q", len(files)-len(got), len(files), got)
	}
}

// listedFiles is what walkFiles finds under dir, sorted.
func listedFiles(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	if err := walkFiles(t.Context(), dir, Exclude{}, func(path string) { got = append(got, filepath.ToSlash(path)) }); err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

// untrackedFiles is what Git lists under dir that isn't ignored, sorted.
func untrackedFiles(t *testing.T, dir string) []string {
	t.Helper()
	var want []string
	for path := range bytes.SplitSeq(git(t, dir, "ls-files", "--others", "--exclude-standard", "-z"), []byte{0}) {
		if len(path) > 0 {
			want = append(want, string(path))
		}
	}
	slices.Sort(want)
	return want
}

func git(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

func TestGlobalIgnoreFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	write := func(name, content string) {
		t.Helper()
		writeFiles(t, home, map[string]string{name: content})
	}
	check := func(want string) {
		t.Helper()
		if got := globalIgnoreFile(); got != want {
			t.Fatalf("global gitignore = %q, want %q", got, want)
		}
	}

	check(filepath.Join(home, ".config", "git", "ignore"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	check(filepath.Join(home, "xdg", "git", "ignore"))

	write("xdg/git/config", "[core]\n\texcludesFile = /from/xdg\n")
	check("/from/xdg")
	write(".gitconfig", "[CORE]\n  ExcludesFile=~/dotfiles/ignore # a comment\n[remote \"origin\"]\n\texcludesfile = /wrong\n")
	check(filepath.Join(home, "dotfiles", "ignore"))
	write(".gitconfig", "[core]\n\texcludesfile = /first\n\texcludesfile = \"/with space\" ; a comment\n")
	check("/with space")

	write("other", "[core]\n\texcludesfile = /from/env\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "other"))
	check("/from/env")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	check(filepath.Join(home, "xdg", "git", "ignore"))
}

// requireGit skips a test when Git is unavailable.
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is unavailable")
	}
}

// excludedFiles are written to a repository whose info/exclude ignores
// local.go and, because core.ignoreCase is set, Local.go in any case.
var excludedFiles = map[string]string{
	"local.go":     "x\n",
	"LOCAL.go":     "x\n",
	"other.go":     "x\n",
	"debug.log":    "x\n",
	".gitignore":   "*.log\n",
	"sub/local.go": "x\n",
	"sub/other.go": "x\n",
	"sub/b.log":    "x\n",
}

// excludingRepo makes a repository in a new directory, whose info/exclude and
// core.ignoreCase are in its Git directory, and returns it.
func excludingRepo(t *testing.T, initArgs ...string) (repo string) {
	t.Helper()
	repo = filepath.Join(t.TempDir(), "main")
	if err := os.Mkdir(repo, 0755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, append([]string{"init", "-q"}, initArgs...)...)
	git(t, repo, "config", "core.ignoreCase", "true")
	common := strings.TrimSpace(string(git(t, repo, "rev-parse", "--path-format=absolute", "--git-common-dir")))
	writeFiles(t, common, map[string]string{"info/exclude": "Local.go\n"})
	return repo
}

func TestLinkedWorktreeMatchesGit(t *testing.T) {
	requireGit(t)
	for _, relative := range []string{"false", "true"} {
		t.Run("relative paths "+relative, func(t *testing.T) {
			keepGitConfigOut(t)
			repo := excludingRepo(t)
			git(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "first")
			linked := filepath.Join(filepath.Dir(repo), "linked")
			git(t, repo, "-c", "worktree.useRelativePaths="+relative, "worktree", "add", "-q", linked)
			// Git before 2.48 ignores worktree.useRelativePaths and writes an
			// absolute gitdir, which the other subtest already covers.
			gitFile, err := os.ReadFile(filepath.Join(linked, ".git"))
			if err != nil {
				t.Fatal(err)
			}
			if gitDir, _ := strings.CutPrefix(strings.TrimSpace(string(gitFile)), "gitdir:"); relative == "true" && filepath.IsAbs(strings.TrimSpace(gitDir)) {
				t.Skip("this Git writes a worktree's gitdir as an absolute path")
			}
			writeFiles(t, linked, excludedFiles)

			for _, dir := range []string{linked, filepath.Join(linked, "sub")} {
				got, want := listedFiles(t, dir), untrackedFiles(t, dir)
				if !slices.Equal(got, want) {
					t.Errorf("in %s, listed files differ from Git's:\n got  %q\n want %q", dir, got, want)
				}
				if slices.Contains(got, "local.go") || slices.Contains(got, "LOCAL.go") {
					t.Errorf("in %s, info/exclude not applied: %q", dir, got)
				}
			}
		})
	}
}

func TestSeparateGitDirMatchesGit(t *testing.T) {
	requireGit(t)
	keepGitConfigOut(t)
	elsewhere := filepath.Join(t.TempDir(), "elsewhere.git")
	repo := excludingRepo(t, "--separate-git-dir="+elsewhere)
	writeFiles(t, repo, excludedFiles)

	for _, dir := range []string{repo, filepath.Join(repo, "sub")} {
		got, want := listedFiles(t, dir), untrackedFiles(t, dir)
		if !slices.Equal(got, want) {
			t.Errorf("in %s, listed files differ from Git's:\n got  %q\n want %q", dir, got, want)
		}
		if slices.Contains(got, "local.go") || slices.Contains(got, "LOCAL.go") {
			t.Errorf("in %s, info/exclude not applied: %q", dir, got)
		}
	}
}

func TestGitFileIsNeverListed(t *testing.T) {
	keepGitConfigOut(t)
	// A file Git can't make sense of leaves the directory a repository for
	// its gitignores, without an info/exclude or configuration.
	for name, content := range map[string]string{
		"empty":           "",
		"garbage":         "garbage\n",
		"no path":         "gitdir:\n",
		"missing gitdir":  "gitdir: /does/not/exist\n",
		"binary":          "\x00\xff\x00",
		"to-do in a file": "gitdir: nowhere // TODO: not mine\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{".git": content, ".gitignore": "*.log\n", "a.log": "x\n", "b.go": "x\n"})
			if got, want := listedFiles(t, dir), []string{".gitignore", "b.go"}; !slices.Equal(got, want) {
				t.Fatalf("listed files = %q, want %q", got, want)
			}
		})
	}
}
