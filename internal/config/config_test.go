package config

import (
	"os"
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

func TestSetPortKeepsOtherLines(t *testing.T) {
	p := Paths{t.TempDir()}
	os.WriteFile(p.Config(), []byte("# mine\nport: 4317\nterminal: iTerm\n"), 0o600)
	if err := SetPort(p, 4400); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p.Config())
	if string(raw) != "# mine\nport: 4400\nterminal: iTerm\n" {
		t.Fatalf("%q", raw)
	}
}
