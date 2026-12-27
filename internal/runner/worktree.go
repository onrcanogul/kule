package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"kule/internal/i18n"
)

// Git manages task worktrees.
type Git struct{ Exec Exec }

// Worktree is a task's own checkout.
type Worktree struct {
	Path    string
	Branch  string
	Base    string
	Created bool // made by this call, as opposed to found
	newRef  bool // the branch was made by this call too
}

// changes is held while a repository's worktrees, branches or exclude file are
// edited. Several tasks of one project can start at the same moment.
var changes sync.Mutex

// ErrDirty means a worktree holds work that is not committed.
var ErrDirty = i18n.Err("the worktree has uncommitted work")

func (g Git) run(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := g.Exec.Run(ctx, Command{Args: append([]string{"git", "-C", dir}, args...)})
	return strings.TrimSpace(out), err
}

// WorktreePath is where a task's worktree lives.
func WorktreePath(project, key string) string {
	return filepath.Join(project, ".kule", "worktrees", key)
}

// Create returns the task's worktree, making it when needed. base may be empty
// for the project's main branch. branch is the one the task had before, if any;
// a task without one gets a branch of its own.
func (g Git) Create(ctx context.Context, project, key, title, base, branch string) (Worktree, error) {
	changes.Lock()
	defer changes.Unlock()
	w := Worktree{Path: WorktreePath(project, key), Branch: branch}
	if branch == "" || !g.BranchExists(ctx, project, branch) {
		w.Branch = g.freeBranch(ctx, project, Branch(key, title))
	}
	if base == "" {
		var err error
		if base, err = g.MainBranch(ctx, project); err != nil {
			return w, err
		}
	}
	w.Base = base
	found := g.Exists(ctx, w.Path)
	if _, err := os.Stat(w.Path); err == nil && !found {
		// The project folder was moved: tell both sides where the other one is.
		if _, err := g.run(ctx, project, "worktree", "repair", w.Path); err != nil {
			return w, err
		}
		found = g.Exists(ctx, w.Path)
	}
	if found {
		branch, err := g.run(ctx, w.Path, "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return w, err
		}
		w.Branch = branch
		return w, nil
	}
	if _, err := g.run(ctx, project, "rev-parse", "--verify", "--quiet", base+"^{commit}"); err != nil {
		return w, i18n.Err("the base branch has no commit: %s", base)
	}
	if err := g.exclude(ctx, project, ".kule/"); err != nil {
		return w, err
	}
	// Forget this worktree in case its directory was deleted by hand. Others
	// may be on a disk that is not plugged in.
	if _, err := os.Stat(w.Path); errors.Is(err, os.ErrNotExist) {
		list, err := g.run(ctx, project, "worktree", "list", "--porcelain")
		if err == nil && strings.Contains(list+"\n", "worktree "+w.Path+"\n") {
			_, err = g.run(ctx, project, "worktree", "remove", w.Path)
		}
		if err != nil {
			return w, err
		}
	}
	args := []string{"worktree", "add", w.Path}
	if g.BranchExists(ctx, project, w.Branch) {
		args = append(args, w.Branch)
	} else {
		args = append(args, "-b", w.Branch, base)
		w.newRef = true
	}
	if _, err := g.run(ctx, project, args...); err != nil {
		return w, err
	}
	w.Created = true
	return w, nil
}

func (g Git) freeBranch(ctx context.Context, project, name string) string {
	free := name
	for n := 2; g.BranchExists(ctx, project, free); n++ {
		free = fmt.Sprintf("%s-%d", name, n)
	}
	return free
}

// Exists reports whether path is the top of a working worktree.
func (g Git) Exists(ctx context.Context, path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	top, err := g.run(ctx, path, "rev-parse", "--show-toplevel")
	return err == nil && samePath(top, path)
}

func samePath(a, b string) bool {
	x, errA := filepath.EvalSymlinks(a)
	y, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && x == y
}

func (g Git) BranchExists(ctx context.Context, dir, branch string) bool {
	_, err := g.run(ctx, dir, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}

// Remove deletes a worktree but never uncommitted work. The branch stays.
func (g Git) Remove(ctx context.Context, project, path string) error {
	changes.Lock()
	defer changes.Unlock()
	return g.remove(ctx, project, path)
}

// SetAside takes a worktree out of its place: a clean one is removed, one with
// uncommitted work moves next door. The branch stays in both cases.
func (g Git) SetAside(ctx context.Context, project, path string) error {
	changes.Lock()
	defer changes.Unlock()
	if !g.Exists(ctx, path) {
		return nil
	}
	err := g.remove(ctx, project, path)
	if !errors.Is(err, ErrDirty) {
		return err
	}
	for n := 1; ; n++ {
		to := fmt.Sprintf("%s-previous-%d", path, n)
		if _, err := os.Lstat(to); err == nil {
			continue
		}
		_, err := g.run(ctx, project, "worktree", "move", path, to)
		return err
	}
}

func (g Git) remove(ctx context.Context, project, path string) error {
	status, err := g.run(ctx, path, "status", "--porcelain")
	if err != nil {
		return err
	}
	if status != "" {
		return ErrDirty
	}
	_, err = g.run(ctx, project, "worktree", "remove", path)
	return err
}

// Undo takes back what Create made, after a launch that failed.
func (g Git) Undo(ctx context.Context, project string, w Worktree) error {
	if !w.Created {
		return nil
	}
	changes.Lock()
	defer changes.Unlock()
	if err := g.remove(ctx, project, w.Path); err != nil {
		return err
	}
	if !w.newRef {
		return nil
	}
	_, err := g.run(ctx, project, "branch", "-D", w.Branch) // made a moment ago, nothing on it
	return err
}

// MainBranch is the remote's default branch, main, master, or else whatever is
// checked out.
func (g Git) MainBranch(ctx context.Context, project string) (string, error) {
	candidates := []string{"main", "master"}
	if ref, err := g.run(ctx, project, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		candidates = append([]string{strings.TrimPrefix(ref, "origin/")}, candidates...)
	}
	for _, name := range candidates {
		if g.BranchExists(ctx, project, name) {
			return name, nil
		}
	}
	name, err := g.run(ctx, project, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", i18n.Err("the main branch of the project was not found")
	}
	return name, nil
}

// Exclude makes git ignore a pattern in this clone only. The project's own
// .gitignore is shared with others and stays untouched.
func (g Git) Exclude(ctx context.Context, dir, pattern string) error {
	changes.Lock()
	defer changes.Unlock()
	return g.exclude(ctx, dir, pattern)
}

func (g Git) exclude(ctx context.Context, dir, pattern string) error {
	common, err := g.run(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	path := filepath.Join(common, "info", "exclude")
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	text := string(raw)
	for line := range strings.Lines(text) {
		if strings.TrimSpace(line) == pattern {
			return nil
		}
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text+pattern+"\n"), 0o644)
}

// Diff shows what a branch adds to its base, uncommitted work included when
// the worktree still exists.
func (g Git) Diff(ctx context.Context, project, worktree, base, branch string) (string, error) {
	if worktree != "" && g.Exists(ctx, worktree) {
		from, err := g.run(ctx, worktree, "merge-base", base, "HEAD")
		if err != nil {
			return "", err
		}
		diff, err := g.run(ctx, worktree, "diff", "--no-color", "--no-ext-diff", from)
		if err != nil {
			return "", err
		}
		added, err := g.run(ctx, worktree, "ls-files", "--others", "--exclude-standard")
		if err != nil || added == "" {
			return diff, err
		}
		return strings.TrimLeft(diff+"\n\n"+i18n.T("files not added to git:")+"\n"+added, "\n"), nil
	}
	return g.run(ctx, project, "diff", "--no-color", "--no-ext-diff", base+"..."+branch)
}
