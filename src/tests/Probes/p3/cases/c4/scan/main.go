// scan lists the Go files under the given roots that hold a candidate statement:
//   A  append(x, a..., b) without a spread, 3+ arguments, where an argument after the second holds a call
//   L  a return of 2+ results inside a func literal where a result holds a call
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func holdsCall(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			found = true
		}
		return !found
	})
	return found
}

func main() {
	for _, root := range os.Args[1:] {
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return nil
			}
			a, l := 0, 0
			var lits []*ast.FuncLit
			ast.Inspect(file, func(n ast.Node) bool {
				switch e := n.(type) {
				case *ast.CallExpr:
					if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "append" && e.Ellipsis == token.NoPos && len(e.Args) >= 3 {
						for _, arg := range e.Args[2:] {
							if holdsCall(arg) {
								a++
								break
							}
						}
					}
				case *ast.FuncLit:
					lits = append(lits, e)
				}
				return true
			})
			seen := map[*ast.ReturnStmt]bool{}
			for _, lit := range lits {
				ast.Inspect(lit.Body, func(n ast.Node) bool {
					if r, ok := n.(*ast.ReturnStmt); ok && len(r.Results) >= 2 && !seen[r] {
						seen[r] = true
						for _, res := range r.Results {
							if holdsCall(res) {
								l++
								break
							}
						}
					}
					return true
				})
			}
			if a+l > 0 {
				fmt.Printf("%s A=%d L=%d\n", path, a, l)
			}
			return nil
		})
	}
}
