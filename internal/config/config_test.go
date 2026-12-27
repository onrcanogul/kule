package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name, src, err string
		check          func(Config) bool
	}{
		{"defaults", "", "", func(c Config) bool { return c.Port == 4317 && c.PermissionBridge && c.StaleAfter == 10*time.Minute }},
		{"values", "port: 5000\nstale_after: 3m\npermission_bridge: off\nnotifications: off\nterminal: iTerm\n", "",
			func(c Config) bool {
				return c.Port == 5000 && c.StaleAfter == 3*time.Minute && !c.PermissionBridge && c.Notifications == NotifyOff && c.Terminal == "iTerm"
			}},
		{"language", "language: tr\n", "", func(c Config) bool { return c.Language == "tr" }},
		{"unknown language", "language: xx\n", "language", nil},
		{"command", "agents:\n  claude:\n    command: [claude, --model, opus, \"{prompt}\"]\n", "",
			func(c Config) bool { return len(c.Agents["claude"].Command) == 4 }},
		{"bad duration", "stale_after: soon\n", "stale_after", nil},
		{"bad port", "port: 80\n", "port", nil},
		{"bad level", "notifications: loud\n", "notifications", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Paths{t.TempDir()}
			if err := os.WriteFile(p.Config(), []byte(tt.src), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(p)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err != nil || !tt.check(cfg) {
				t.Fatalf("cfg = %+v, err = %v", cfg, err)
			}
		})
	}
}

func TestTokenIsStableAndPrivate(t *testing.T) {
	p := Paths{t.TempDir()}
	a, err := Token(p)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Token(p)
	info, _ := os.Stat(p.Token())
	if a != b || len(a) != 64 || info.Mode().Perm() != 0o600 {
		t.Fatalf("token %q/%q mode %v", a, b, info.Mode())
	}
}

func TestSettersKeepOtherLines(t *testing.T) {
	p := Paths{t.TempDir()}
	os.WriteFile(p.Config(), []byte("# mine\nport: 4317\nterminal: iTerm\n"), 0o600)
	if err := SetPort(p, 4400); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p.Config())
	if string(raw) != "# mine\nport: 4400\nterminal: iTerm\n" {
		t.Fatalf("%q", raw)
	}
	if err := SetLanguage(p, "tr"); err != nil {
		t.Fatal(err)
	}
	if cfg, err := Load(p); err != nil || cfg.Language != "tr" || cfg.Port != 4400 || cfg.Terminal != "iTerm" {
		t.Fatalf("%+v %v", cfg, err)
	}
}

func TestOfferKulectl(t *testing.T) {
	for name, c := range map[string]struct {
		path   func(home string) string
		before string // what already sits at the link
		onPath bool
		err    bool
	}{
		"on the path":     {func(h string) string { return "/usr/bin:" + h + "/.local/bin" }, "", true, false},
		"not on the path": {func(string) string { return "/usr/bin" }, "", false, false},
		"the user's own":  {func(h string) string { return h + "/.local/bin" }, "#!/bin/sh", true, true},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			p := Paths{Dir: filepath.Join(home, ".kule")}
			want := filepath.Join(home, ".local/bin/kulectl")
			if c.before != "" {
				if err := os.MkdirAll(filepath.Dir(want), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(want, []byte(c.before), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 { // the second time changes nothing
				link, onPath, err := OfferKulectl(p, home, c.path(home))
				if (err != nil) != c.err {
					t.Fatal(err)
				}
				if c.err {
					if raw, _ := os.ReadFile(want); string(raw) != c.before {
						t.Error("the user's file changed")
					}
					continue
				}
				to, _ := os.Readlink(link)
				if link != want || onPath != c.onPath || to != p.Kulectl() {
					t.Errorf("%s %v %s", link, onPath, to)
				}
			}
		})
	}
}

func TestInstallKulectl(t *testing.T) {
	dir := t.TempDir()
	p := Paths{Dir: filepath.Join(dir, ".kule")}
	app := filepath.Join(dir, "kule.app", "kulectl")
	put := func(text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(app), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(app, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		info, err := os.Lstat(p.Kulectl())
		raw, _ := os.ReadFile(p.Kulectl())
		if err != nil || !info.Mode().IsRegular() || info.Mode()&0o111 == 0 || string(raw) != want {
			t.Fatalf("%v %v %q", err, info, raw)
		}
	}
	// Earlier versions left a link into the app here.
	if err := os.MkdirAll(p.Bin(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(app, p.Kulectl()); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"bir", "bir", "iki"} {
		put(text)
		if err := InstallKulectl(p, app); err != nil {
			t.Fatal(err)
		}
		check(text)
	}
	if err := os.RemoveAll(filepath.Dir(app)); err != nil { // the app is moved or its disk image ejected
		t.Fatal(err)
	}
	check("iki")
	if err := InstallKulectl(p, p.Kulectl()); err != nil { // kulectl run from its own place
		t.Fatal(err)
	}
	check("iki")
	if InstallKulectl(p, app) == nil {
		t.Error("a missing source must be reported")
	}
}
