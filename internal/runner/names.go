package runner

import (
	"strings"
	"unicode"
)

const maxSlug = 40

var letters = strings.NewReplacer(
	"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
	"â", "a", "î", "i", "û", "u", "é", "e", "è", "e", "ê", "e", "á", "a", "à", "a", "ä", "a", "ñ", "n", "ß", "ss",
)

// Slug turns a title into lower case ASCII words joined by dashes.
func Slug(title string) string {
	title = strings.ReplaceAll(title, "İ", "i") // ToLower would leave a combining dot
	title = letters.Replace(strings.ToLower(title))
	words := strings.FieldsFunc(title, func(r rune) bool {
		return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	slug := ""
	for _, w := range words {
		if slug == "" {
			slug = w[:min(len(w), maxSlug)]
		} else if len(slug)+1+len(w) <= maxSlug {
			slug += "-" + w
		} else {
			break
		}
	}
	return slug
}

// Branch is the name of a task's branch: task/<key>-<slug>.
func Branch(key, title string) string {
	if slug := Slug(title); slug != "" {
		return "task/" + key + "-" + slug
	}
	return "task/" + key
}

// SessionName is the tmux session of a task. tmux reads "." and ":" as window
// and pane separators, so only a slug is safe.
func SessionName(plan, key string) string {
	return strings.Trim("kule-"+Slug(plan), "-") + "-" + Slug(key)
}
