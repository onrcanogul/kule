// Package config locates kule's data directory and reads config.yaml.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Notification levels.
const (
	NotifyAll       = "all"
	NotifyAttention = "attention_only"
	NotifyOff       = "off"
)

type Config struct {
	Port             int
	Notifications    string
	StaleAfter       time.Duration
	PermissionBridge bool
	PermissionWait   time.Duration
	VerifyTimeout    time.Duration
	Terminal         string
	Agents           map[string]Agent
}

// Agent holds per-agent overrides. Command is an argument template where
// "{prompt}" is replaced by the task prompt.
type Agent struct {
	Command []string `yaml:"command"`
}

func Default() Config {
	return Config{
		Port:             4317,
		Notifications:    NotifyAll,
		StaleAfter:       10 * time.Minute,
		PermissionBridge: true,
		PermissionWait:   60 * time.Second,
		VerifyTimeout:    10 * time.Minute,
		Terminal:         "Terminal",
		Agents:           map[string]Agent{},
	}
}

type file struct {
	Port             int              `yaml:"port"`
	Notifications    string           `yaml:"notifications"`
	StaleAfter       string           `yaml:"stale_after"`
	PermissionBridge string           `yaml:"permission_bridge"`
	PermissionWait   string           `yaml:"permission_wait"`
	VerifyTimeout    string           `yaml:"verify_timeout"`
	Terminal         string           `yaml:"terminal"`
	Agents           map[string]Agent `yaml:"agents"`
}

// Paths are the files under the data directory.
type Paths struct{ Dir string }

// Locate returns the data directory: $KULE_HOME, or ~/.kule.
func Locate() (Paths, error) {
	if dir := os.Getenv("KULE_HOME"); dir != "" {
		return Paths{dir}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	return Paths{filepath.Join(home, ".kule")}, nil
}

func (p Paths) Config() string { return filepath.Join(p.Dir, "config.yaml") }
func (p Paths) DB() string     { return filepath.Join(p.Dir, "kule.db") }
func (p Paths) Token() string  { return filepath.Join(p.Dir, "token") }
func (p Paths) Spool() string  { return filepath.Join(p.Dir, "spool", "events.jsonl") }
func (p Paths) Logs() string   { return filepath.Join(p.Dir, "logs") }

// Ensure creates the private directories.
func (p Paths) Ensure() error {
	for _, dir := range []string{p.Dir, filepath.Dir(p.Spool()), p.Logs()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}

// Load reads config.yaml; a missing file means defaults.
func Load(p Paths) (Config, error) {
	cfg := Default()
	raw, err := os.ReadFile(p.Config())
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	var f file
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return cfg, fmt.Errorf("config.yaml okunamadı: %w", err)
	}
	if f.Port != 0 {
		if f.Port < 1024 || f.Port > 65535 {
			return cfg, fmt.Errorf("config.yaml: port 1024 ile 65535 arasında olmalı: %d", f.Port)
		}
		cfg.Port = f.Port
	}
	switch f.Notifications {
	case "":
	case NotifyAll, NotifyAttention, NotifyOff:
		cfg.Notifications = f.Notifications
	case "false": // yaml reads a bare off as a boolean in some parsers
		cfg.Notifications = NotifyOff
	default:
		return cfg, fmt.Errorf("config.yaml: notifications %q tanınmıyor (all, attention_only, off)", f.Notifications)
	}
	switch f.PermissionBridge {
	case "", "on", "true":
	case "off", "false":
		cfg.PermissionBridge = false
	default:
		return cfg, fmt.Errorf("config.yaml: permission_bridge on ya da off olmalı: %q", f.PermissionBridge)
	}
	for _, d := range []struct {
		name, text string
		dst        *time.Duration
	}{
		{"stale_after", f.StaleAfter, &cfg.StaleAfter},
		{"permission_wait", f.PermissionWait, &cfg.PermissionWait},
		{"verify_timeout", f.VerifyTimeout, &cfg.VerifyTimeout},
	} {
		if d.text == "" {
			continue
		}
		v, err := time.ParseDuration(d.text)
		if err != nil || v <= 0 {
			return cfg, fmt.Errorf("config.yaml: %s süre olmalı (ör. 10m): %q", d.name, d.text)
		}
		*d.dst = v
	}
	if f.Terminal != "" {
		cfg.Terminal = f.Terminal
	}
	if f.Agents != nil {
		cfg.Agents = f.Agents
	}
	return cfg, nil
}

// SetPort rewrites only the port in config.yaml, keeping comments.
func SetPort(p Paths, port int) error {
	raw, err := os.ReadFile(p.Config())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	line := fmt.Sprintf("port: %d", port)
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	found := false
	for i, l := range lines {
		if strings.HasPrefix(l, "port:") {
			lines[i], found = line, true
		}
	}
	if !found {
		lines = append([]string{line}, lines...)
	}
	if err := p.Ensure(); err != nil {
		return err
	}
	return os.WriteFile(p.Config(), []byte(strings.TrimRight(strings.Join(lines, "\n"), "\n")+"\n"), 0o600)
}

// Token returns the collector secret, creating it on first use.
func Token(p Paths) (string, error) {
	if raw, err := os.ReadFile(p.Token()); err == nil && len(strings.TrimSpace(string(raw))) >= 32 {
		return strings.TrimSpace(string(raw)), os.Chmod(p.Token(), 0o600)
	}
	if err := p.Ensure(); err != nil {
		return "", err
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	return token, os.WriteFile(p.Token(), []byte(token+"\n"), 0o600)
}
