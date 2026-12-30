package project_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nebarg/todo-cli/internal/project"
	"github.com/nebarg/todo-cli/internal/project/projecttest"
)

func TestHasLocalBranch(t *testing.T) {
	dir := t.TempDir()
	repo := projecttest.Repo(t, dir, "main", "feature/x")
	unborn := t.TempDir()
	projecttest.Git(t, unborn, "init", "-q")
	projecttest.Git(t, unborn, "symbolic-ref", "HEAD", "refs/heads/fresh")
	for _, item := range []struct {
		name    string
		project project.Repo
		branch  string
		exists  bool
	}{
		{"existing branch", repo, "feature/x", true},
		{"current branch", repo, "main", true},
		{"missing branch", repo, "feature/gone", false},
		{"empty name", repo, "", false},
		{"unborn current branch", project.Repo{Root: unborn}, "fresh", true},
		{"outside Git", project.Repo{}, "main", false},
	} {
		t.Run(item.name, func(t *testing.T) {
			if exists, err := item.project.HasLocalBranch(item.branch); err != nil || exists != item.exists {
				t.Fatalf("HasLocalBranch(%q) = %v, %v; want %v", item.branch, exists, err, item.exists)
			}
		})
	}
}

func TestCurrent(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir()) // Git names the root without symlinks
	if err != nil {
		t.Fatal(err)
	}
	projecttest.Repo(t, root, "main")
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	bare := t.TempDir()
	projecttest.Git(t, bare, "init", "-q", "--bare")
	for _, item := range []struct{ name, dir, root string }{
		{"below the root", sub, root},
		{"outside Git", t.TempDir(), ""},
		{"a bare repository", bare, ""},
	} {
		t.Run(item.name, func(t *testing.T) {
			t.Chdir(item.dir)
			if repo, err := project.Current(); err != nil || repo.Root != item.root {
				t.Fatalf("Current() = %+v, %v; want the root %q", repo, err, item.root)
			}
		})
	}
	t.Run("without Git installed", func(t *testing.T) {
		t.Chdir(sub)
		t.Setenv("PATH", t.TempDir())
		if repo, err := project.Current(); err != nil || repo.Root != "" {
			t.Fatalf("Current() = %+v, %v; want no repository", repo, err)
		}
	})
}

// Taking a failure for being outside Git would file tasks in the wrong place
// and call every branch unknown, so each question reports it.
func TestGitFailuresAreReported(t *testing.T) {
	dir := t.TempDir()
	repo := projecttest.Repo(t, dir, "main")
	projecttest.BreakRepo(t, dir)
	t.Chdir(dir)
	for name, ask := range map[string]func() error{
		"Current":          func() error { _, err := project.Current(); return err },
		"CurrentBranch":    func() error { _, err := repo.CurrentBranch(); return err },
		"LocalBranchState": func() error { _, err := repo.LocalBranchState(); return err },
		"HasLocalBranch":   func() error { _, err := repo.HasLocalBranch("main"); return err },
	} {
		if err := ask(); err == nil || !strings.Contains(err.Error(), "bad config") {
			t.Errorf("%s = %v, want Git's own message", name, err)
		}
	}
}

func TestLocalBranchState(t *testing.T) {
	repo := projecttest.Repo(t, t.TempDir(), "main", "feature/x")
	unborn := t.TempDir()
	projecttest.Git(t, unborn, "init", "-q")
	projecttest.Git(t, unborn, "symbolic-ref", "HEAD", "refs/heads/fresh")
	unbornBesideOthers := projecttest.Repo(t, t.TempDir(), "main")
	projecttest.Git(t, unbornBesideOthers.Root, "symbolic-ref", "HEAD", "refs/heads/fresh")
	detached := projecttest.Repo(t, t.TempDir(), "main", "feature/x")
	projecttest.Git(t, detached.Root, "checkout", "-q", "--detach")
	for _, item := range []struct {
		name     string
		project  project.Repo
		branches []string
		current  string
		verified bool
	}{
		{"on a branch", repo, []string{"feature/x", "main"}, "main", true},
		{"unborn current branch", project.Repo{Root: unborn}, []string{"fresh"}, "fresh", true},
		{"unborn beside other branches", unbornBesideOthers, []string{"fresh", "main"}, "fresh", true},
		{"detached HEAD", detached, []string{"feature/x", "main"}, "", true},
		{"outside Git", project.Repo{}, nil, "", false},
	} {
		t.Run(item.name, func(t *testing.T) {
			state, err := item.project.LocalBranchState()
			if err != nil || !slices.Equal(state.Branches, item.branches) || state.Current != item.current || state.Verified != item.verified {
				t.Fatalf("LocalBranchState() = %+v, %v; want %q, %q, %v", state, err, item.branches, item.current, item.verified)
			}
		})
	}
}
