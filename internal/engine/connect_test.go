package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/snapshot"
)

// newUser is a fixture whose home directory has no agent settings at all.
func newUser(t *testing.T) *fixture {
	t.Setenv("CODEX_HOME", "")
	f := start(t, testPlan)
	f.Close()
	f.opts.Home = t.TempDir()
	f.reopen()
	return f
}

func (f *fixture) hook(agent string, want snapshot.HookStatus) {
	f.t.Helper()
	if got := f.snap().Environment.Hooks[agent]; got != want {
		f.t.Errorf("%s: %s, want %s", agent, got, want)
	}
}

func TestConnectAndDisconnect(t *testing.T) {
	f := newUser(t)
	files := map[string]string{
		"claude": filepath.Join(f.snap().Project.Path, ".claude/settings.local.json"),
		"codex":  filepath.Join(f.opts.Home, ".codex/hooks.json"),
	}
	for agent, path := range files {
		for name, before := range map[string]string{
			"clean":    "",
			"existing": `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say bitti"}]}]}}`,
		} {
			t.Run(agent+" "+name, func(t *testing.T) {
				if before != "" {
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				f.hook(agent, snapshot.HookMissing)
				change, err := f.InstallHooks(agent)
				if err != nil || change.Path != path || !change.Changed || (change.Backup != "") != (before != "") {
					t.Fatalf("%+v %v", change, err)
				}
				f.hook(agent, snapshot.HookWaiting)
				raw, _ := os.ReadFile(path)
				if !strings.Contains(string(raw), f.opts.Paths.Kulectl()) || before != "" && !strings.Contains(string(raw), "say bitti") {
					t.Errorf("%s", raw)
				}
				if again, err := f.InstallHooks(agent); err != nil || again.Changed {
					t.Errorf("a second time: %+v %v", again, err)
				}
				if _, err := f.UninstallHooks(agent); err != nil {
					t.Fatal(err)
				}
				f.hook(agent, snapshot.HookMissing)
				raw, err = os.ReadFile(path)
				if string(raw) != before || (before == "") != os.IsNotExist(err) {
					t.Errorf("not as before: %q %v", raw, err)
				}
				if err := os.RemoveAll(filepath.Dir(path)); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	if _, err := f.InstallHooks("nobody"); err == nil {
		t.Error("unknown agent accepted")
	}
}

func TestHooksWorkOnceHeard(t *testing.T) {
	t.Setenv("CODEX_HOME", "")
	f := online(t, testPlan)
	f.Close()
	f.opts.Home = t.TempDir()
	f.reopen()
	f.Start(func(snapshot.PlanSnapshot) {})
	if _, err := f.InstallHooks("claude"); err != nil {
		t.Fatal(err)
	}
	f.hook("claude", snapshot.HookWaiting)
	f.claude("session_start", "s")
	f.hook("claude", snapshot.HookOK)
	f.hook("codex", snapshot.HookMissing)
}

func TestConnectWithoutProject(t *testing.T) {
	f := newUser(t)
	if err := f.RemoveProject(f.snap().Project.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := f.InstallHooks("claude"); err == nil {
		t.Error("there is no project to write to")
	}
	if _, err := f.InstallHooks("codex"); err != nil {
		t.Error(err)
	}
	f.hook("codex", snapshot.HookWaiting)
}

func TestMissingTools(t *testing.T) {
	f := start(t, testPlan)
	f.run.lacks = map[string]bool{"tmux": true}
	f.checkTools()
	if env := f.snap().Environment; env.Tmux || !env.KulectlInPath {
		t.Errorf("%+v", env)
	}
}

func TestLinkKulectl(t *testing.T) {
	f := newUser(t)
	link, err := f.LinkKulectl()
	if err != nil || link.OnPath || link.Path != filepath.Join(f.opts.Home, ".local/bin/kulectl") {
		t.Errorf("%+v %v", link, err)
	}
}
