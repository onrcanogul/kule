// Package i18n holds the texts that do not come from the window: system
// notifications, the menu bar menu, errors, kulectl output and the words kule
// adds to a prompt. The English text is written where it is used and is also
// the key of its translation in tr.go. The window has its own tables in
// frontend/src/i18n.
package i18n

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	English = "en"
	Turkish = "tr"
)

// Languages are the ones kule speaks.
var Languages = []string{English, Turkish}

var tables = map[string]map[string]string{Turkish: turkish}

// Known tells whether kule speaks a language.
func Known(language string) bool {
	return language == English || tables[language] != nil
}

var (
	current atomic.Value // string
	detect  atomic.Pointer[func() string]
)

// Use sets the language of every text from here on. An unknown one means English.
func Use(language string) {
	if !Known(language) {
		language = English
	}
	current.Store(language)
}

// UseLater puts off finding out the language until the first text is needed:
// most calls of a hook never say anything.
func UseLater(find func() string) {
	once := sync.OnceValue(find)
	detect.Store(&once)
}

// Current is the language in use.
func Current() string {
	if language, ok := current.Load().(string); ok {
		return language
	}
	if find := detect.Load(); find != nil {
		Use((*find)())
		return Current()
	}
	return English
}

// T translates a text and fills in its arguments.
func T(format string, args ...any) string {
	format = translate(format)
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// In is a text in a certain language, for a file that keeps its own whatever
// the window speaks.
func In(language, text string) string {
	if translated, ok := tables[language][text]; ok {
		return translated
	}
	return text
}

func translate(format string) string {
	if text, ok := tables[Current()][format]; ok {
		return text
	}
	return format
}

// Err is an error in the language that is in use when it is read, so it can
// be made before the language is known. %w wraps as in fmt.Errorf.
func Err(format string, args ...any) error {
	return &message{format, args}
}

type message struct {
	format string
	args   []any
}

func (m *message) Error() string {
	if len(m.args) == 0 {
		return translate(m.format)
	}
	return fmt.Errorf(translate(m.format), m.args...).Error()
}

func (m *message) Unwrap() []error {
	if !strings.Contains(m.format, "%w") {
		return nil
	}
	var wrapped []error
	for _, arg := range m.args {
		if err, ok := arg.(error); ok {
			wrapped = append(wrapped, err)
		}
	}
	return wrapped
}

// System is the first language of the user's system that kule speaks.
func System() string {
	out, err := exec.Command("/usr/bin/defaults", "read", "-g", "AppleLanguages").Output()
	if err != nil {
		out = []byte(os.Getenv("LANG"))
	}
	return pick(string(out))
}

// pick reads a list such as ("tr-TR", "en-US").
func pick(list string) string {
	for _, item := range strings.FieldsFunc(list, func(r rune) bool { return strings.ContainsRune("(),\"\n ", r) }) {
		language, _, _ := strings.Cut(strings.ReplaceAll(strings.ToLower(item), "_", "-"), "-")
		if Known(language) {
			return language
		}
	}
	return English
}
