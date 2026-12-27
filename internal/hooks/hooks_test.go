package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kule/internal/agents"
)

const command = `/h/.kule/bin/kulectl hook claude`

var now = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

const userFile = `{
	"zeta": {"b": 1, "a": 2},
	"hooks": {
		"Stop": [{"hooks": [{"type": "command", "command": "say done"}]}],
		"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "guard <x>"}]}]
	},
	"alpha": true
}
`

func read1(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestInstallThenUninstallRestoresTheFile(t *testing.T) {
	a := agents.All["claude"]
	for name, before := range map[string]string{
		"missing":      "",
		"empty object": "{}\n",
		"empty hooks":  `{"hooks":{}}`,
		"empty event":  `{"hooks":{"Stop":[]}}`,
		"user hooks":   userFile,
		"other agent":  `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"kulectl hook codex"}]}]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".claude", "settings.local.json")
			if name != "missing" {
				os.MkdirAll(filepath.Dir(path), 0o755)
				if err := os.WriteFile(path, []byte(before), 0o640); err != nil {
					t.Fatal(err)
				}
			}
			if Installed(a, path) {
				t.Fatal("not installed yet")
			}
			res, err := Install(a, path, command, 90, now)
			if err != nil || !res.Changed || !Installed(a, path) || (res.Backup == "") != (name == "missing") {
				t.Fatalf("%+v %v", res, err)
			}
			once := read1(t, path)
			if res, err = Install(a, path, command, 90, now.Add(time.Second)); err != nil || res.Changed || read1(t, path) != once {
				t.Fatalf("second install changed the file: %+v %v", res, err)
			}
			if got := strings.Count(once, command+`"`); got != 9 {
				t.Errorf("%d entries", got)
			}
			if res, err = Uninstall(a, path, now.Add(2*time.Second)); err != nil || !res.Changed {
				t.Fatalf("%+v %v", res, err)
			}
			if name == "missing" {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("file should be gone")
				}
				return
			}
			if got := read1(t, path); got != before {
				t.Errorf("got %s\nwant %s", got, before)
			}
			if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 {
				t.Errorf("mode %v", info.Mode())
			}
		})
	}
}

func TestInstallKeepsUserHooksAndOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(userFile), 0o600)
	if _, err := Install(agents.All["claude"], path, command, 90, now); err != nil {
		t.Fatal(err)
	}
	got := read1(t, path)
	for _, want := range []string{"say done", "guard <x>", `"matcher": "Bash"`} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lost", want)
		}
	}
	if !(strings.Index(got, "zeta") < strings.Index(got, `"hooks"`) && strings.Index(got, `"PermissionRequest"`) < strings.Index(got, "alpha")) {
		t.Errorf("keys moved:\n%s", got)
	}
}

func TestReinstallReplacesOldCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := agents.All["claude"]
	for _, c := range []string{"kulectl hook claude", `"/My Apps/kulectl" hook claude`, command} {
		if _, err := Install(a, path, c, 90, now); err != nil {
			t.Fatal(err)
		}
	}
	if !Runs(a, path, "--listen") || Runs(a, path, "--other") || Runs(agents.All["codex"], path, "--listen") {
		t.Error("the listening hook is not recognised")
	}
	older := filepath.Join(t.TempDir(), "older.json")
	os.WriteFile(older, []byte(strings.Replace(read1(t, path), "hook claude --listen", "hook claude", 1)), 0o600)
	if Runs(a, older, "--listen") {
		t.Error("one listening hook of two is not enough")
	}
	if got := read1(t, path); strings.Contains(got, "My Apps") || strings.Count(got, "hook claude") != 12 || strings.Count(got, "hook claude --listen") != 2 {
		t.Error(got)
	}
}

func TestUninstallAfterUserEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := agents.All["claude"]
	os.WriteFile(path, []byte(userFile), 0o600)
	if _, err := Install(a, path, command, 90, now); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(path, []byte(strings.Replace(read1(t, path), `"alpha": true`, `"alpha": false`, 1)), 0o600)
	if _, err := Uninstall(a, path, now); err != nil {
		t.Fatal(err)
	}
	if got := read1(t, path); strings.Contains(got, "kulectl") || !strings.Contains(got, `"alpha": false`) || !strings.Contains(got, "say done") {
		t.Error(got)
	}
}

func TestBrokenFileIsLeftAlone(t *testing.T) {
	for _, text := range []string{"{", "[]", `{"hooks":[]}`, `{"a":1} trailing`, "// comment\n{}"} {
		path := filepath.Join(t.TempDir(), "settings.json")
		os.WriteFile(path, []byte(text), 0o600)
		if _, err := Install(agents.All["claude"], path, command, 90, now); err == nil {
			t.Errorf("%q accepted", text)
		}
		if read1(t, path) != text {
			t.Errorf("%q changed", text)
		}
	}
}

func TestSymlinkSurvives(t *testing.T) {
	dir := t.TempDir()
	real, link := filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")
	os.WriteFile(real, []byte("{}"), 0o600)
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(agents.All["claude"], link, command, 90, now); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(link); info.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced")
	}
	if !strings.Contains(read1(t, real), "kulectl") {
		t.Error("target not written")
	}
}
