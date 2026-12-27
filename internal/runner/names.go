package runner

import (
	"strconv"
	"strings"
	"unicode"
)

const maxSlug = 40

var letters = strings.NewReplacer(
	"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
	"â", "a", "î", "i", "û", "u", "é", "e", "è", "e", "ê", "e", "á", "a", "à", "a", "ä", "a", "ñ", "n", "ß", "ss",
)

// Slug turns a title into lower case ASCII words joined by dashes.
func Slug(title string) string { return slug(title, maxSlug) }

func slug(title string, limit int) string {
	title = strings.ReplaceAll(title, "İ", "i") // ToLower would leave a combining dot
	title = letters.Replace(strings.ToLower(title))
	words := strings.FieldsFunc(title, func(r rune) bool {
		return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := ""
	for _, w := range words {
		if out == "" {
			out = w[:min(len(w), limit)]
		} else if len(out)+1+len(w) <= limit {
			out += "-" + w
		} else {
			break
		}
	}
	return out
}

// Branch is the name of a task's branch: task/<key>-<slug>.
func Branch(key, title string) string {
	if slug := Slug(title); slug != "" {
		return "task/" + key + "-" + slug
	}
	return "task/" + key
}

// SessionName is the tmux session of a task. The task's database id alone
// makes it unique; the rest is for people reading "tmux ls". tmux reads "." and
// ":" as window and pane separators, so only slugs are safe.
func SessionName(plan, key string, taskID int64) string {
	name := "kule"
	for _, part := range []string{slug(plan, 16), slug(key, 16)} {
		if part != "" {
			name += "-" + part
		}
	}
	return name + "-" + strconv.FormatInt(taskID, 10)
}
