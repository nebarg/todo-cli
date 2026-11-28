package project_test

import (
	"slices"
	"testing"

	"github.com/nebarg/todo-cli/internal/project"
	"github.com/nebarg/todo-cli/internal/project/projecttest"
)

func TestBranchExists(t *testing.T) {
	dir := t.TempDir()
	repo := projecttest.Repo(t, dir, "main", "feature/x")
	unborn := t.TempDir()
	projecttest.Git(t, unborn, "init", "-q")
	projecttest.Git(t, unborn, "symbolic-ref", "HEAD", "refs/heads/fresh")
	for _, item := range []struct {
		name             string
		project          project.Repo
		branch           string
		exists, verified bool
	}{
		{"existing branch", repo, "feature/x", true, true},
		{"current branch", repo, "main", true, true},
		{"missing branch", repo, "feature/gone", false, true},
		{"empty name", repo, "", false, true},
		{"unborn current branch", project.Repo{Root: unborn}, "fresh", true, true},
		{"outside Git", project.Repo{}, "main", false, false},
	} {
		t.Run(item.name, func(t *testing.T) {
			exists, verified := item.project.BranchExists(item.branch)
			if exists != item.exists || verified != item.verified {
				t.Fatalf("branchExists(%q) = %v, %v; want %v, %v", item.branch, exists, verified, item.exists, item.verified)
			}
		})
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
			branches, current, verified := item.project.LocalBranchState()
			if !slices.Equal(branches, item.branches) || current != item.current || verified != item.verified {
				t.Fatalf("LocalBranchState() = %q, %q, %v; want %q, %q, %v", branches, current, verified, item.branches, item.current, item.verified)
			}
		})
	}
}
