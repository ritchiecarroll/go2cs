package main

import (
	"fmt"
	"go/ast"
	"go/token"
)

type wrapped struct {
	ast.Expr
	note string
}
type outer struct{ wrapped }

func main() {
	w := &wrapped{&ast.Ident{Name: "a", NamePos: 3}, "n"}
	var e ast.Expr = w
	fmt.Println(e.Pos(), e.End())
	e = outer{*w}
	fmt.Println(e.Pos() == token.Pos(3))
	_, ok := e.(*ast.Ident)
	fmt.Println(ok)
}
