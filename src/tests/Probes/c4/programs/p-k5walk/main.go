package main

import (
	"fmt"
	"go/ast"
)

type v struct{ c *ast.CallExpr }

func (x v) Visit(n ast.Node) ast.Visitor {
	if id, ok := n.(*ast.Ident); ok {
		fmt.Println(id.Name)
		x.c.Args[1] = ast.NewIdent("replaced")
	}
	return x
}

type w struct{ b *ast.BlockStmt }

func (x w) Visit(n ast.Node) ast.Visitor {
	if id, ok := n.(*ast.Ident); ok {
		fmt.Println(id.Name)
		x.b.List[1] = &ast.ExprStmt{X: ast.NewIdent("replaced")}
	}
	return x
}

func main() {
	c := &ast.CallExpr{Fun: ast.NewIdent("f"), Args: []ast.Expr{ast.NewIdent("a"), ast.NewIdent("b")}}
	c2 := &ast.CallExpr{Fun: &ast.BasicLit{}, Args: []ast.Expr{ast.NewIdent("a"), ast.NewIdent("b")}}
	ast.Walk(v{c}, c)
	ast.Walk(v{c2}, c2)
	b := &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: ast.NewIdent("a")}, &ast.ExprStmt{X: ast.NewIdent("b")}}}
	ast.Walk(w{b}, b)
	f := &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("a")}, Type: ast.NewIdent("t")}, {Type: ast.NewIdent("b")}}}
	ast.Walk(fl{f}, f)
}

type fl struct{ f *ast.FieldList }

func (x fl) Visit(n ast.Node) ast.Visitor {
	if id, ok := n.(*ast.Ident); ok {
		fmt.Println(id.Name)
		x.f.List[1] = &ast.Field{Type: ast.NewIdent("replaced")}
	}
	return x
}
