package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := os.Args[1]
	fset := token.NewFileSet()
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); n == "testdata" || n == "cmd" || n == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}
		unsafeName := ""
		for _, imp := range file.Imports {
			if imp.Path.Value == `"unsafe"` {
				unsafeName = "unsafe"
				if imp.Name != nil {
					unsafeName = imp.Name.Name
				}
			}
		}
		if unsafeName == "" {
			return nil
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Type.TypeParams == nil || fn.Body == nil {
				continue
			}
			uses := 0
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == unsafeName {
						uses++
					}
				}
				return true
			})
			if uses == 0 {
				continue
			}
			var buf bytes.Buffer
			printer.Fprint(&buf, fset, fn.Type.TypeParams)
			rel, _ := filepath.Rel(root, path)
			fmt.Printf("%s: %s[%s] uses=%d\n", rel, fn.Name.Name, strings.Join(strings.Fields(buf.String()), " "), uses)
		}
		return nil
	})
}
