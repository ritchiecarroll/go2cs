package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"

	"golang.org/x/tools/go/packages"
)

func main() {
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Tests: os.Getenv("TESTS") == "1"}
	pkgs, err := packages.Load(cfg, os.Args[1:]...)
	if err != nil {
		panic(err)
	}
	total := 0
	for _, p := range pkgs {
		for _, f := range p.Syntax {
			var walk func(n ast.Node, inRight bool)
			walk = func(n ast.Node, inRight bool) {
				ast.Inspect(n, func(m ast.Node) bool {
					switch x := m.(type) {
					case *ast.ForStmt:
						if x.Init != nil {
							walk(x.Init, inRight)
						}
						if x.Cond != nil {
							walk(x.Cond, true)
						}
						if x.Post != nil {
							walk(x.Post, inRight)
						}
						walk(x.Body, inRight)
						return false
					case *ast.FuncLit:
						walk(x.Body, false)
						return false
					case *ast.BinaryExpr:
						if x.Op == token.LAND || x.Op == token.LOR {
							walk(x.X, inRight)
							walk(x.Y, true)
							return false
						}
					case *ast.CallExpr:
						// the callee selector itself is a call, not a method value
						if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
							walk(sel.X, inRight)
							for _, a := range x.Args {
								walk(a, inRight)
							}
							return false
						}
					case *ast.SelectorExpr:
						if inRight {
							if s := p.TypesInfo.Selections[x]; s != nil && s.Kind() == types.MethodVal {
								sig := s.Obj().Type().(*types.Signature)
								if _, ptr := sig.Recv().Type().(*types.Pointer); !ptr && !types.IsInterface(sig.Recv().Type()) {
									total++
									fmt.Printf("%s\t%s\n", p.Fset.Position(x.Pos()), types.ExprString(x))
								}
							}
						}
					}
					return true
				})
			}
			walk(f, false)
		}
	}
	fmt.Println("TOTAL", total)
}
