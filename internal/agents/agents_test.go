package agents

import (
	"slices"
	"testing"
)

func TestCommandKeepsPromptWhole(t *testing.T) {
	prompt := "it's \"quoted\"\n$HOME `id`"
	for _, c := range []struct {
		name     string
		template []string
		want     []string
	}{
		{"claude", nil, []string{"claude", prompt}},
		{"codex", nil, []string{"codex", "--no-daemon", prompt}},
		{"claude", []string{"claude", "--model", "x", "{prompt}"}, []string{"claude", "--model", "x", prompt}},
		{"claude", []string{"wrap", "--prompt={prompt}"}, []string{"wrap", "--prompt=" + prompt}},
		{"codex", []string{"codex", "-m", "y"}, []string{"codex", "-m", "y", prompt}},
	} {
		if got := Command(All[c.name], c.template, prompt); !slices.Equal(got, c.want) {
			t.Errorf("%q", got)
		}
	}
	if !slices.Equal(Names(), []string{"claude", "codex"}) {
		t.Error(Names())
	}
}
