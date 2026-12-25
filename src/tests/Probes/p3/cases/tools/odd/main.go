package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	root := os.Args[1]
	fset := token.NewFileSet()
	counts := map[string]int{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "vendor" && false {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil || file == nil {
			return nil
		}
		kind := "prod"
		if strings.HasSuffix(path, "_test.go") {
			kind = "test"
		}
		report := func(what string, ident *ast.Ident) {
			counts[kind+" "+what]++
			if counts[kind+" "+what] <= 6 {
				fmt.Println(kind, what, fset.Position(ident.Pos()), ident.Name)
			}
		}
		tp := func(list *ast.FieldList) {
			if list == nil {
				return
			}
			for _, f := range list.List {
				for _, n := range f.Names {
					if types.Universe.Lookup(n.Name) != nil {
						report("typeparam", n)
					}
				}
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncDecl:
				tp(n.Type.TypeParams)
				if n.Recv != nil && len(n.Recv.List) == 1 {
					t := n.Recv.List[0].Type
					if s, ok := t.(*ast.StarExpr); ok {
						t = s.X
					}
					var idx []ast.Expr
					switch x := t.(type) {
					case *ast.IndexExpr:
						idx = []ast.Expr{x.Index}
					case *ast.IndexListExpr:
						idx = x.Indices
					}
					for _, e := range idx {
						if id, ok := e.(*ast.Ident); ok && types.Universe.Lookup(id.Name) != nil {
							report("recvparam", id)
						}
					}
				}
			case *ast.TypeSpec:
				tp(n.TypeParams)
			case *ast.Ident:
				if n.Name == "nil" && n.Obj != nil && n.Obj.Kind != ast.Lbl && n.Obj.Pos() == n.Pos() {
					report("nil-decl", n)
				}
				if n.Obj != nil && n.Obj.Pos() == n.Pos() && file.Scope.Lookup(n.Name) == n.Obj {
					r, _ := utf8.DecodeRuneInString(n.Name)
					if unicode.IsLetter(r) && !unicode.IsUpper(r) && !unicode.IsLower(r) {
						report("caseless-pkg-level", n)
					}
				}
			}
			return true
		})
		return nil
	})
	fmt.Println(counts)
}
