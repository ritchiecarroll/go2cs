package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

type vis struct{}

func (v vis) Visit(n ast.Node) ast.Visitor {
	if b, ok := n.(*ast.BlockStmt); ok && len(b.List) == 2 {
		return repl{b}
	}
	if id, ok := n.(*ast.Ident); ok {
		fmt.Println(id.Name)
	}
	return v
}

type repl struct{ b *ast.BlockStmt }

func (r repl) Visit(n ast.Node) ast.Visitor {
	if n != nil {
		r.b.List[1] = &ast.ExprStmt{X: ast.NewIdent("replaced")}
	}
	return vis{}.Visit(n)
}

func main() {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "a.go", "package p\nfunc f() { a(); b() }", 0)
	if err != nil {
		panic(err)
	}
	ast.Walk(vis{}, f)
}
