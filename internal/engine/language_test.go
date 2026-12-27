package engine

import (
	"path/filepath"
	"strings"
	"testing"

	"kule/internal/config"
	"kule/internal/i18n"
)

func TestSetLanguage(t *testing.T) {
	t.Cleanup(func() { i18n.Use(i18n.English) })
	f := start(t, testPlan)
	if got := f.snap().Language; got != i18n.English {
		t.Fatalf("starts in %q", got)
	}
	if err := f.SetLanguage("xx"); err == nil {
		t.Error("an unknown language was accepted")
	}

	write(t, filepath.Join(f.repo, "kule.yaml"), "version: 1\nname: p\n")
	if err := f.SetLanguage(i18n.Turkish); err != nil {
		t.Fatal(err)
	}
	snap := f.snap()
	if snap.Language != i18n.Turkish || snap.Problem == nil || !strings.Contains(snap.Problem.Errors[0].Message, "görev yok") {
		t.Fatalf("%s %+v", snap.Language, snap.Problem)
	}
	if err := f.SetRunState("sideways"); err == nil || !strings.HasPrefix(err.Error(), "geçersiz") {
		t.Errorf("error in the old language: %v", err)
	}
	if cfg, err := config.Load(f.opts.Paths); err != nil || cfg.Language != i18n.Turkish {
		t.Fatalf("not remembered: %+v %v", cfg, err)
	}

	f.opts.Language = i18n.English // the system's; the user's own choice wins
	f.reopen()
	if got := f.snap().Language; got != i18n.Turkish {
		t.Errorf("after a restart: %q", got)
	}
}
