package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDispatch(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"version", []string{"--version"}, 0, "dev\n"},
		{"help", nil, 0, usage},
		{"unknown", []string{"nope"}, 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tt.args, strings.NewReader(""), &out, &errOut); code != tt.code {
				t.Fatalf("code = %d, want %d", code, tt.code)
			}
			if out.String() != tt.out {
				t.Fatalf("stdout = %q, want %q", out.String(), tt.out)
			}
		})
	}
}
