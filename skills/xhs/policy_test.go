package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Check actual call sites rather than enforcing a directory layout.
func TestPolicyOwners(t *testing.T) {
	owners := map[string]string{"withPage": "account readPage",
		"readNote":      "loadNote readBatch",
		"reference":     "cachedSearch resolveInput",
		"retryTime":     "responseStop",
		"publishSearch": "search", "save": "read", "references": "publishSearch reference"}
	fs := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatal("no source", err)
	}
	seen := map[string]bool{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fs, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				var name string
				switch x := call.Fun.(type) {
				case *ast.Ident:
					name = x.Name
				case *ast.SelectorExpr:
					name = x.Sel.Name
				}

				if allowed, ok := owners[name]; ok {
					seen[name] = true
					if !strings.Contains(" "+allowed+" ",
						" "+fn.Name.Name+" ") {
						t.Errorf("%v: %s must be called by %s", fs.Position(n.Pos()), name, allowed)
					}
				}
				return true
			})
		}
	}
	for name := range owners {
		if !seen[name] {
			t.Errorf("missing boundary %s", name)
		}
	}
}
