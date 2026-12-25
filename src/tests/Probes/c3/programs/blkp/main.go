package main

import (
	"fmt"
	"go/ast"
)

type p struct {
	*ast.BlockStmt
	n int
}

func main() {
	v := p{&ast.BlockStmt{Lbrace: 3, Rbrace: 7}, 1}
	var s ast.Stmt = v
	fmt.Println(s.Pos(), v.End())
}
