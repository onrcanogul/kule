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
	for _, want := range []string{"backend v1: 2/9 tasks done, 2/3 agents", "needs permission", "docker compose up -d postgres", "starts after 1b", "2 tests failed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
}

func TestStatusWithoutDatabase(t *testing.T) {
	t.Setenv("KULE_HOME", t.TempDir())
	var out, errOut bytes.Buffer
	if code := status(nil, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "there is no database") {
		t.Fatalf("code %d, stderr %q", code, errOut.String())
	}
}
