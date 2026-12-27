package i18n

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var verb = regexp.MustCompile(`%[a-z]`)

// same reports whether two formats take the same arguments in the same order.
func same(a, b string) bool {
	return slices.Equal(verb.FindAllString(a, -1), verb.FindAllString(b, -1))
}

func TestTranslationsTakeTheSameArguments(t *testing.T) {
	for english, text := range turkish {
		if !same(english, text) {
			t.Errorf("%q and %q take different arguments", english, text)
		}
	}
}

// TestEveryTextIsTranslated reads the source for the texts given to T and Err.
func TestEveryTextIsTranslated(t *testing.T) {
	found := 0
	for _, root := range []string{"..", "../../cmd"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				text, ok := literal(n)
				if !ok {
					return true
				}
				found++
				if _, ok := turkish[text]; !ok {
					t.Errorf("%s: no translation of %q", path, text)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found < 100 {
		t.Fatalf("only %d texts found", found)
	}
}

// literal is the text written in a call such as i18n.T("…"), i18n.In(l, "…")
// or, in the plan parser, p.fail(line, "…").
func literal(n ast.Node) (string, bool) {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	f, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	at := 0
	switch pkg, _ := f.X.(*ast.Ident); {
	case pkg == nil:
		return "", false
	case pkg.Name == "i18n" && (f.Sel.Name == "T" || f.Sel.Name == "Err"):
	case pkg.Name == "p" && f.Sel.Name == "fail", pkg.Name == "i18n" && f.Sel.Name == "In":
		at = 1
	default:
		return "", false
	}
	written, ok := call.Args[at].(*ast.BasicLit)
	if !ok {
		return "", false
	}
	text, err := strconv.Unquote(written.Value)
	return text, err == nil
}

func TestLanguage(t *testing.T) {
	t.Cleanup(func() { Use(English) })
	inner := errors.New("x")
	err := Err("event lost: %w", inner)
	for language, want := range map[string]string{English: "event lost: x", Turkish: "olay kayboldu: x", "de": "event lost: x"} {
		if Use(language); err.Error() != want {
			t.Errorf("%s: %q", language, err)
		}
	}
	if !errors.Is(err, inner) {
		t.Error("the wrapped error is lost")
	}
	Use(Turkish)
	if got := T("port %d %w"); got != "%d portu %w" {
		t.Errorf("without arguments: %q", got)
	}
}

func TestPick(t *testing.T) {
	for list, want := range map[string]string{
		"(\n    \"tr-TR\",\n    \"en-US\"\n)\n": Turkish,
		"(\n    \"de-DE\",\n    \"tr-TR\"\n)\n": Turkish,
		"(\n    \"en-TR\",\n    \"tr-TR\"\n)\n": English,
		"tr_TR.UTF-8":                           Turkish,
		"C":                                     English,
		"":                                      English,
	} {
		if got := pick(list); got != want {
			t.Errorf("%q: %s", list, got)
		}
	}
}
