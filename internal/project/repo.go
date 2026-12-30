// Package project finds the Git repository a command runs in, and asks Git
// about its branches.
package project

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Repo is the Git repository a command runs in, named by its root. The zero
// Repo is outside Git.
type Repo struct {
	Root string
}

// Current is the Repo the working directory is in, or the zero Repo outside a
// work tree or without Git installed. Any other failure is an error, such as
// Git refusing a repository another user owns: taking that for being outside
// Git would put the task file in the wrong place.
func Current() (Repo, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return Repo{}, err
	}
	root, err := gitOutput(cwd, "rev-parse", "--show-toplevel")
	if err != nil {
		if noWorkTree(err) {
			return Repo{}, nil
		}
		return Repo{}, err
	}
	return Repo{Root: root}, nil
}

// noWorkTree reports whether err, from asking Git for the root of the work
// tree, means there is none. Git exits with 128 for every failure, so only its
// message tells them apart.
func noWorkTree(err error) bool {
	return errors.Is(err, exec.ErrNotFound) ||
		strings.Contains(err.Error(), "not a git repository") ||
		strings.Contains(err.Error(), "must be run in a work tree")
}

// CurrentBranch asks Git for the current branch, which is empty outside Git
// and on a detached HEAD.
func (r Repo) CurrentBranch() (string, error) {
	if r.Root == "" {
		return "", nil
	}
	return gitOutput(r.Root, "branch", "--show-current")
}

// BranchState is a repository's local branches, sorted, and which of them is
// checked out.
type BranchState struct {
	Branches []string
	Current  string // "" on a detached HEAD
	Verified bool   // false outside Git, where there are no branches to check against
}

// LocalBranchState asks Git for the local branches and the current one, once
// unless no branch is checked out.
func (r Repo) LocalBranchState() (BranchState, error) {
	if r.Root == "" {
		return BranchState{}, nil
	}
	// %(HEAD) is "*" for the checked-out branch and " " for the others.
	output, err := gitOutput(r.Root, "for-each-ref", "--format=%(HEAD) %(refname:short)", "refs/heads")
	if err != nil {
		return BranchState{}, err
	}
	state := BranchState{Verified: true}
	for line := range strings.SplitSeq(output, "\n") {
		branch, checkedOut := strings.CutPrefix(strings.TrimSpace(line), "* ")
		if branch == "" {
			continue
		}
		state.Branches = append(state.Branches, branch)
		if checkedOut {
			state.Current = branch
		}
	}
	// With no branch marked, HEAD is detached or on an unborn branch, which
	// has no ref yet but is still the active branch.
	if state.Current == "" {
		if state.Current, err = r.CurrentBranch(); err != nil {
			return BranchState{}, err
		}
		if state.Current != "" {
			state.Branches = append(state.Branches, state.Current)
		}
	}
	slices.Sort(state.Branches)
	return state, nil
}

// HasLocalBranch reports whether Git has a local branch called name. It asks
// about that branch alone, which is cheaper than LocalBranchState, and asks
// for the current branch only when name has no ref.
func (r Repo) HasLocalBranch(name string) (bool, error) {
	if name == "" || r.Root == "" {
		return false, nil
	}
	_, err := gitOutput(r.Root, "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	if err == nil {
		return true, nil
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); !ok || exitErr.ExitCode() != 1 {
		return false, err
	}
	// An unborn current branch has no ref yet, but is still the active branch.
	current, err := r.CurrentBranch()
	return current == name, err
}

const gitTimeout = 5 * time.Second

func gitOutput(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C") // noWorkTree reads Git's messages, which are otherwise translated
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return "", fmt.Errorf("git %s: %s: %w", args[0], message, err)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// taskFile is the name of the task file this app creates.
const taskFile = "todo.md"

// DefaultFile is the task file when none is given, at the repository root,
// or in the working directory outside Git: todo.md, or else a file already
// there whose name differs only in case, such as TODO.md, so a project's own
// task file is used rather than a second one made beside it.
func (r Repo) DefaultFile() string {
	return FindFile(cmp.Or(r.Root, "."), taskFile)
}

// FindFile is the path of the file called name in dir: name itself if dir
// has it, or else a file there whose name differs only in case, as a file
// system that ignores case would find. With neither, or a directory that
// can't be listed, it is name, so reading the file reports the problem.
func FindFile(dir, name string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return filepath.Join(dir, name)
	}
	var other string
	for _, entry := range entries {
		switch found := entry.Name(); {
		case found == name:
			return filepath.Join(dir, name)
		case other == "" && !entry.IsDir() && strings.EqualFold(found, name):
			other = found
		}
	}
	return filepath.Join(dir, cmp.Or(other, name))
}
