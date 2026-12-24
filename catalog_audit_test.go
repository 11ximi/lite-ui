package liteui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	verbRe      = regexp.MustCompile(`%(\[\d+\])?[-+# 0-9.]*[a-zA-Z]`)
	verbIndexRe = regexp.MustCompile(`\[\d+\]`)
)

func formatVerbs(s string) []string {
	matches := verbRe.FindAllString(strings.ReplaceAll(s, "%%", ""), -1)
	for i, m := range matches {
		matches[i] = verbIndexRe.ReplaceAllString(m, "")
	}
	slices.Sort(matches)
	return matches
}

// TestBuiltinI18nCatalogsAreClean verifies that every bilingual package in
// lite-ui has matching fmt format verbs between EN and ZH and zero dead keys.
func TestBuiltinI18nCatalogsAreClean(t *testing.T) {
	pkgs := []string{"setupui", "startupui", "appearanceui", "languageui", "updateui"}
	for _, pkg := range pkgs {
		t.Run(pkg, func(t *testing.T) {
			entries, err := os.ReadDir(pkg)
			if err != nil {
				t.Fatal(err)
			}
			fset := token.NewFileSet()
			translations := map[string]string{}
			usedLiterals := map[string]bool{}

			for _, de := range entries {
				name := de.Name()
				if de.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
					continue
				}
				f, err := parser.ParseFile(fset, filepath.Join(pkg, name), nil, 0)
				if err != nil {
					t.Fatal(err)
				}
				var catalogMap *ast.CompositeLit
				ast.Inspect(f, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "New" && len(call.Args) == 1 {
							if lit, ok := call.Args[0].(*ast.CompositeLit); ok {
								catalogMap = lit
								for _, elt := range lit.Elts {
									kv, ok := elt.(*ast.KeyValueExpr)
									if !ok {
										continue
									}
									kLit, ok1 := kv.Key.(*ast.BasicLit)
									vLit, ok2 := kv.Value.(*ast.BasicLit)
									if !ok1 || !ok2 {
										continue
									}
									k, err1 := strconv.Unquote(kLit.Value)
									v, err2 := strconv.Unquote(vLit.Value)
									if err1 == nil && err2 == nil {
										translations[k] = v
									}
								}
								return false
							}
						}
					}
					if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil {
							usedLiterals[s] = true
						}
					}
					return true
				})
				_ = catalogMap
			}

			if len(translations) == 0 {
				t.Fatalf("expected non-empty translation catalog in %s", pkg)
			}
			for en, zh := range translations {
				if !slices.Equal(formatVerbs(en), formatVerbs(zh)) {
					t.Errorf("format verb mismatch in %s: EN=%q ZH=%q", pkg, en, zh)
				}
				if !usedLiterals[en] {
					t.Errorf("unused dead catalog key in %s: %q", pkg, en)
				}
			}
		})
	}
}
