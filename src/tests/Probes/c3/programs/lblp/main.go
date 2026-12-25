package main

import (
	"fmt"
	"go/ast"
)

type p struct {
	*ast.LabeledStmt
	n int
}

func main() {
	v := p{&ast.LabeledStmt{Label: ast.NewIdent("a"), Colon: 5, Stmt: &ast.EmptyStmt{Semicolon: 9}}, 1}
	var s ast.Stmt = v
	fmt.Println(s.Pos(), v.End())
}
