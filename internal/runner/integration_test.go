//go:build integration

package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func system(t *testing.T) System {
	t.Helper()
	return NewSystem(t.Context())
}

func repo(t *testing.T) (Git, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	g := Git{Exec: system(t)}
	for _, args := range [][]string{{"init", "-q", "-b", "trunk"}, {"config", "user.email", "t@example.com"}, {"config", "user.name", "t"}, {"commit", "-q", "--allow-empty", "-m", "ilk"}} {
		if _, err := g.run(t.Context(), dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	return g, dir
}

func TestWorktreeLifecycle(t *testing.T) {
	g, dir := repo(t)
	ctx := t.Context()
	w, err := g.Create(ctx, dir, "1a", "Şema", "", "")
	if err != nil || !w.Created || w.Branch != "task/1a-sema" || w.Base != "trunk" {
		t.Fatalf("%+v %v", w, err)
	}
	again, err := g.Create(ctx, dir, "1a", "Başlık değişti", "", "")
	if err != nil || again.Created || again.Branch != w.Branch || again.Path != w.Path {
		t.Fatalf("%+v %v", again, err)
	}
	if status, _ := g.run(ctx, dir, "status", "--porcelain"); status != "" {
		t.Errorf("the project looks changed: %s", status)
	}

	if err := os.WriteFile(filepath.Join(w.Path, "x.txt"), []byte("iş\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := g.Remove(ctx, dir, w.Path); !errors.Is(err, ErrDirty) {
		t.Fatalf("a dirty worktree must survive: %v", err)
	}
	if diff, err := g.Diff(ctx, dir, w.Path, w.Base, w.Branch); err != nil || !strings.Contains(diff, "x.txt") {
		t.Errorf("%q %v", diff, err)
	}
	for _, args := range [][]string{{"add", "x.txt"}, {"commit", "-q", "-m", "iş"}} {
		if _, err := g.run(ctx, w.Path, args...); err != nil {
			t.Fatal(err)
		}
	}

	// The next task starts from this one's branch.
	next, err := g.Create(ctx, dir, "1b", "Sonraki", w.Branch, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(next.Path, "x.txt")); err != nil {
		t.Error("the base branch's work is missing")
	}
	if err := g.Undo(ctx, dir, next); err != nil || g.Exists(ctx, next.Path) || g.BranchExists(ctx, dir, next.Branch) {
		t.Errorf("undo left something behind: %v", err)
	}
	if err := g.Undo(ctx, dir, again); err != nil || !g.Exists(ctx, w.Path) {
		t.Errorf("undo must not touch a worktree it did not make: %v", err)
	}

	if err := g.Remove(ctx, dir, w.Path); err != nil || g.Exists(ctx, w.Path) {
		t.Fatal(err)
	}
	if diff, err := g.Diff(ctx, dir, w.Path, w.Base, w.Branch); err != nil || !strings.Contains(diff, "+iş") {
		t.Errorf("%q %v", diff, err)
	}
	back, err := g.Create(ctx, dir, "1a", "Yeni başlık", "", w.Branch)
	if err != nil || !back.Created || back.newRef || back.Branch != w.Branch {
		t.Fatalf("the branch must be picked up again: %+v %v", back, err)
	}
	os.RemoveAll(back.Path) // deleted by hand
	fresh, err := g.Create(ctx, dir, "1a", "Şema", "", "")
	if err != nil || fresh.Branch != w.Branch+"-2" {
		t.Errorf("a task that starts over must not land on its old branch: %+v %v", fresh, err)
	}
	if _, err := g.Create(ctx, dir, "2a", "x", "yok", ""); err == nil {
		t.Error("a missing base must be an error")
	}
}

func TestParallelCreate(t *testing.T) {
	g, dir := repo(t)
	const n = 6
	errs := make(chan error, n)
	for i := range n {
		go func() {
			w, err := g.Create(t.Context(), dir, fmt.Sprint(i), "x", "", "")
			if err == nil {
				err = g.Exclude(t.Context(), w.Path, fmt.Sprintf("/file-%d", i))
			}
			errs <- err
		}()
	}
	for range n {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if !strings.Contains(string(raw), fmt.Sprintf("/file-%d\n", i)) {
			t.Errorf("pattern %d was lost", i)
		}
	}
	if strings.Count(string(raw), ".kule/\n") != 1 {
		t.Errorf("%s", raw)
	}
}

func tmux(t *testing.T) Tmux {
	t.Helper()
	tm := Tmux{Exec: system(t), Socket: fmt.Sprintf("kule-test-%d", os.Getpid()), Pause: 100 * time.Millisecond}
	if err := tm.Check(t.Context()); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { exec.Command("tmux", "-L", tm.Socket, "kill-server").Run() })
	return tm
}

func await(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out: " + what)
}

func TestTmuxSession(t *testing.T) {
	tm, dir, ctx := tmux(t), t.TempDir(), t.Context()
	out := filepath.Join(dir, "out")
	prompt := "it's \"quoted\"\n$HOME `id` \\ ; # %s ş"
	// The program writes its argument and environment, then what it reads.
	program := `printf '%s|%s|%s|%s\n' "$1" "$KULE_TASK_ID" "${PATH%%:*}" "$PWD" > "$OUT.tmp"; mv "$OUT.tmp" "$OUT"; cat > "$OUT.in"`
	if err := tm.Start(ctx, "kule-test-1a", dir, []string{"KULE_TASK_ID=1a", "OUT=" + out, "PATH=/kule/bin:/usr/bin:/bin"}, []string{"/bin/sh", "-c", program, "sh", prompt}); err != nil {
		t.Fatal(err)
	}
	await(t, "the program's output", func() bool { _, err := os.Stat(out); return err == nil })
	raw, _ := os.ReadFile(out)
	real, _ := filepath.EvalSymlinks(dir)
	if got := string(raw); got != prompt+"|1a|/kule/bin|"+real+"\n" && got != prompt+"|1a|/kule/bin|"+dir+"\n" {
		t.Errorf("got %q", got)
	}
	if !tm.IsAlive(ctx, "kule-test-1a") || tm.IsAlive(ctx, "kule-test-1") {
		t.Error("only the exact name is alive")
	}
	if err := tm.Send(ctx, "kule-test-1a", "bir\n$iki"); err != nil {
		t.Fatal(err)
	}
	await(t, "the pasted text", func() bool {
		raw, _ := os.ReadFile(out + ".in")
		return strings.Contains(string(raw), "bir") && strings.Contains(string(raw), "$iki")
	})
	if alive, err := tm.Sessions(ctx); err != nil || !alive["kule-test-1a"] {
		t.Error(alive, err)
	}
	if err := tm.Kill(ctx, "kule-test-1a"); err != nil || tm.IsAlive(ctx, "kule-test-1a") {
		t.Error(err)
	}
}

func TestLoginPathFindsPrograms(t *testing.T) {
	if _, err := system(t).LookPath("git"); err != nil {
		t.Error(err)
	}
	if _, err := system(t).LookPath("no-such-program"); !errors.Is(err, ErrNotInstalled) {
		t.Error(err)
	}
}

func TestSetAside(t *testing.T) {
	g, dir := repo(t)
	ctx := t.Context()
	for _, dirty := range []bool{false, true, true} {
		w, err := g.Create(ctx, dir, "1a", "Şema", "", "")
		if err != nil || !w.Created {
			t.Fatalf("%+v %v", w, err)
		}
		if dirty {
			if err := os.WriteFile(filepath.Join(w.Path, "x.txt"), []byte("iş\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.SetAside(ctx, dir, w.Path); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(w.Path); err == nil || !g.BranchExists(ctx, dir, w.Branch) {
			t.Error("the worktree must go, its branch must stay")
		}
	}
	for _, n := range []string{"1", "2"} {
		if _, err := os.Stat(WorktreePath(dir, "1a") + "-previous-" + n + "/x.txt"); err != nil {
			t.Error("uncommitted work is lost:", err)
		}
	}
	if err := g.SetAside(ctx, dir, WorktreePath(dir, "yok")); err != nil {
		t.Error(err)
	}
}

func TestMovedProject(t *testing.T) {
	g, dir := repo(t)
	ctx := t.Context()
	w, err := g.Create(ctx, dir, "1a", "Şema", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.Path, "x.txt"), []byte("iş\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := g.run(ctx, w.Path, "add", "x.txt"); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "takili-degil") // on a disk that is not plugged in
	if _, err := g.run(ctx, dir, "worktree", "add", "-b", "benim", other); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(other, other+"-x"); err != nil {
		t.Fatal(err)
	}
	moved := dir + " yeni"
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(moved) })
	again, err := g.Create(ctx, moved, "1a", "Şema", "", w.Branch)
	if err != nil || again.Created || again.Branch != w.Branch {
		t.Fatalf("%+v %v", again, err)
	}
	if status, err := g.run(ctx, again.Path, "status", "--porcelain"); err != nil || status != "A  x.txt" {
		t.Errorf("staged work is lost: %q %v", status, err)
	}
	if _, err := g.Create(ctx, moved, "2a", "x", "", ""); err != nil {
		t.Error(err)
	}
	if list, err := g.run(ctx, moved, "worktree", "list"); err != nil || !strings.Contains(list, "[benim]") {
		t.Errorf("the user's own worktree was forgotten: %s %v", list, err)
	}
}

func TestSessionInADirectoryWithAHash(t *testing.T) {
	tm, ctx := tmux(t), t.Context()
	for i, name := range []string{"C#Server", "C#Projects", "#{x}", "a#b c"} {
		dir := filepath.Join(t.TempDir(), name)
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		session := fmt.Sprintf("kule-test-hash-%d", i)
		if err := tm.Start(ctx, session, dir, []string{"PATH=/usr/bin:/bin"}, []string{"/bin/sh", "-c", "pwd > here; cat"}); err != nil {
			t.Fatal(err)
		}
		await(t, "the program in "+name, func() bool { _, err := os.Stat(filepath.Join(dir, "here")); return err == nil })
	}
}

func TestLoginEnvironment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ZDOTDIR", home)
	t.Setenv("SHELL", "/bin/zsh")
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("echo merhaba\nexport KULE_X='iki\nsatır' PATH=/ozel:$PATH\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := NewSystem(t.Context())
	if !strings.HasPrefix(s.Path, "/ozel:") {
		t.Error(s.Path)
	}
	out, err := s.Run(t.Context(), Command{Args: []string{"/bin/sh", "-c", `printf '%s|%s' "$KULE_X" "${PATH%%:*}"`}})
	if err != nil || out != "iki\nsatır|/ozel" {
		t.Errorf("%q %v", out, err)
	}
	v := Verifier{Env: s.Env}
	res, err := v.Run(t.Context(), Check{Dir: home, Command: `test "$KULE_X" = "$(printf 'iki\nsatır')"`, Log: filepath.Join(home, "log"), Timeout: time.Minute})
	if err != nil || res.ExitCode != 0 {
		t.Errorf("%+v %v", res, err)
	}
}
