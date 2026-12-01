package i18n

// The guard the package comment promises, in three tests: a view file that draws
// a literal instead of a key fails the build, a key constant without a catalogue
// entry fails the build, and a language that has drifted out of step with the
// other fails the build. Each one is what makes "wire it through i18n" a rule
// rather than a habit.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// uiDir is the package the guard watches. Every file in it draws the window, so
// a string there is text the language switch cannot reach.
const uiDir = "../../ui"

// cjk reports whether r is Chinese: a Han character, or the CJK punctuation and
// fullwidth forms this UI sets around them (、。「」：（），。). Latin letters,
// digits, the en dash of "1–65535" and the middle dot of a separator are not —
// those read the same in both languages and may stay literals.
func cjk(r rune) bool {
	switch {
	case unicode.Is(unicode.Han, r):
		return true
	case r >= 0x3000 && r <= 0x303f: // CJK punctuation: 、。「」《》
		return true
	case r >= 0xff00 && r <= 0xffef: // fullwidth forms: （）：，。
		return true
	}
	return false
}

// hasCJK reports whether a string literal, as the source writes it, holds a
// Chinese rune. An escape is unquoted first so that "\u5408" is caught too.
func hasCJK(lit *ast.BasicLit) bool {
	s := lit.Value
	if unquoted, err := strconv.Unquote(s); err == nil {
		s = unquoted
	}
	for _, r := range s {
		if cjk(r) {
			return true
		}
	}
	return false
}

// TestViewsDrawEveryStringFromTheCatalogue is the mechanism that turns a forgotten
// literal into a build failure.
//
// It parses the view sources instead of matching text on purpose: a comment that
// explains a label in Chinese, or a struct tag, is not a literal and must not trip
// the guard. Only a string literal that reaches the screen — and therefore the
// language switch — does.
func TestViewsDrawEveryStringFromTheCatalogue(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(uiDir, "*.go"))
	if err != nil {
		t.Fatalf("no view sources: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("the guard found no files under %s, so it is checking nothing", uiDir)
	}

	fset := token.NewFileSet()
	parsed := 0
	for _, path := range files {
		// A test file asserts the Chinese text itself: keeping those assertions
		// literal is the point, so it is not scanned.
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		parsed++
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || !hasCJK(lit) {
				return true
			}
			at := fset.Position(lit.Pos())
			t.Errorf("%s:%d draws the literal %s, which the language switch cannot reach: "+
				"add a key to the catalogue and draw i18n.T(lang, key) instead",
				filepath.Base(at.Filename), at.Line, lit.Value)
			return true
		})
	}
	if parsed == 0 {
		t.Fatalf("every file under %s was skipped, so the guard is checking nothing", uiDir)
	}
}

// TestEveryKeyConstantIsInTheCatalogue keeps the key block and the catalogue from
// drifting apart: a constant added without its two messages fails here, which is
// cheaper than a "!pane.x!" marker on screen.
func TestEveryKeyConstantIsInTheCatalogue(t *testing.T) {
	declared := declaredKeys(t)
	for k, name := range declared {
		byLang, ok := catalog[k]
		if !ok {
			t.Errorf("%s is declared as %q but the catalogue has no entry for it", name, k)
			continue
		}
		for _, l := range []Lang{ZH, EN} {
			if strings.TrimSpace(byLang[l]) == "" {
				t.Errorf("%s holds no %s message", name, l)
			}
		}
	}
	if err := Check(); err != nil {
		t.Error(err)
	}
}

// TestBothLanguagesHoldTheSameKeys is the drift check inside the catalogue: a
// language missing a key would fall back to the other one mid-sentence.
func TestBothLanguagesHoldTheSameKeys(t *testing.T) {
	zh, en := languageKeys(ZH), languageKeys(EN)

	var onlyZH, onlyEN []string
	for k := range zh {
		if !en[k] {
			onlyZH = append(onlyZH, string(k))
		}
	}
	for k := range en {
		if !zh[k] {
			onlyEN = append(onlyEN, string(k))
		}
	}
	sort.Strings(onlyZH)
	sort.Strings(onlyEN)
	if len(onlyZH) > 0 {
		t.Errorf("only %s holds: %v", ZH, onlyZH)
	}
	if len(onlyEN) > 0 {
		t.Errorf("only %s holds: %v", EN, onlyEN)
	}
	if len(zh) == 0 {
		t.Fatal("no key holds a ZH message, so the check proves nothing")
	}
}

// languageKeys is the set of keys that hold a non-empty message in one language.
func languageKeys(l Lang) map[Key]bool {
	out := make(map[Key]bool, len(catalog))
	for k, byLang := range catalog {
		if strings.TrimSpace(byLang[l]) != "" {
			out[k] = true
		}
	}
	return out
}

// declaredKeys reads the Key constants this package declares, straight from the
// source. Reading the block that way is what makes the test cover a constant
// nobody remembered to use as well as one a view draws today.
func declaredKeys(t *testing.T) map[Key]string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("no sources: %v", err)
	}

	fset := token.NewFileSet()
	out := map[Key]string{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, decl := range file.Decls {
			block, ok := decl.(*ast.GenDecl)
			if !ok || block.Tok != token.CONST {
				continue
			}
			// A const block may state the type on the first spec and leave the
			// rest to inherit it.
			typ := ""
			for _, spec := range block.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if value.Type != nil {
					typ = identName(value.Type)
				}
				if typ != "Key" {
					continue
				}
				for i, name := range value.Names {
					text, ok := stringLiteral(value, i)
					if !ok {
						t.Fatalf("%s: %s is not a string literal, so its catalogue entry cannot be checked",
							path, name.Name)
					}
					out[Key(text)] = name.Name
				}
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no Key constants were found, so the completeness check proves nothing")
	}
	return out
}

// identName is the type a spec names, or "" when it names none.
func identName(expr ast.Expr) string {
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// stringLiteral reads the i-th value of a spec as text.
func stringLiteral(spec *ast.ValueSpec, i int) (string, bool) {
	if i >= len(spec.Values) {
		return "", false
	}
	lit, ok := spec.Values[i].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return text, true
}
