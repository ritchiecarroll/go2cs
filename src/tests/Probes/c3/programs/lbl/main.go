package main

import (
	"fmt"
	"go/ast"
)

type labeled struct {
	ast.LabeledStmt
	n int
}
type ptr struct{ *labeled }

func main() {
	v := &labeled{ast.LabeledStmt{Label: ast.NewIdent("a"), Colon: 5, Stmt: &ast.EmptyStmt{Semicolon: 9}}, 1}
	var s ast.Stmt = v
	fmt.Println(s.Pos(), v.End(), v.Stmt.Pos())
	s = ptr{v}
	fmt.Println(s.End())
}
