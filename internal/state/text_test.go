package state

import (
	"strings"
	"testing"
)

func TestOneLine(t *testing.T) {
	for _, c := range []struct {
		in    string
		limit int
		want  string
	}{
		{" a\n\tb  c ", 10, "a b c"},
		{strings.Repeat("ş", 120), 120, strings.Repeat("ş", 120)},
		{strings.Repeat("ş", 121), 120, strings.Repeat("ş", 119) + "…"},
		{"abc def", 5, "abc…"},
		{"", 5, ""},
	} {
		if got := OneLine(c.in, c.limit); got != c.want {
			t.Errorf("%q: got %q", c.in, got)
		}
	}
}
