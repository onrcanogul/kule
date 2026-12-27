package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"kule/internal/snapshot"
)

func TestPrintStatus(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/snapshot.json")
	if err != nil {
		t.Fatal(err)
	}
	var snap snapshot.PlanSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	printStatus(&out, snap)
	for _, want := range []string{"backend v1: 2/9 görev bitti, 2/3 agent", "izin bekliyor", "docker compose up -d postgres", "1b bitince başlar", "2 test kırık"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
}

func TestStatusWithoutDatabase(t *testing.T) {
	t.Setenv("KULE_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	if code := status(nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "veritabanı yok") {
		t.Fatalf("code %d, stderr %q", code, errOut.String())
	}
}
