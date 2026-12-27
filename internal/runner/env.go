package runner

import (
	"slices"
	"strings"
)

// WithEnv returns env with the given NAME=value entries replacing older ones.
func WithEnv(env []string, set ...string) []string {
	out := slices.DeleteFunc(slices.Clone(env), func(have string) bool {
		name, _, _ := strings.Cut(have, "=")
		return slices.ContainsFunc(set, func(s string) bool { return strings.HasPrefix(s, name+"=") })
	})
	return append(out, set...)
}
