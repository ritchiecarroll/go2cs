// Review probe: types that embed a standard library type and so meet one of its sealed interfaces, never converted to it.
package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"syscall"
	"text/template/parse"
)

type myExpr struct{ ast.BadExpr }
type myIdent struct {
	*ast.Ident
	note string
}
type myStmt struct{ ast.EmptyStmt }
type myVar struct{ *types.Var }
type mySock struct{ syscall.SockaddrInet4 }
type myText struct{ parse.TextNode }
type myList struct {
	*parse.ListNode
	depth int
}

func kind(value any) string {
	out := ""
	if _, ok := value.(ast.Expr); ok {
		out += " expr"
	}
	if _, ok := value.(ast.Stmt); ok {
		out += " stmt"
	}
	if n, ok := value.(ast.Node); ok {
		out += fmt.Sprint(" node@", n.Pos())
	}
	if o, ok := value.(types.Object); ok {
		out += " object:" + o.Name()
	}
	if _, ok := value.(syscall.Sockaddr); ok {
		out += " sockaddr"
	}
	if n, ok := value.(parse.Node); ok {
		out += fmt.Sprint(" parse:", n.Type())
	}
	if out == "" {
		return " none"
	}
	return out
}

func main() {
	id := ast.NewIdent("x")
	id.NamePos = token.Pos(7)
	fmt.Println("01" + kind(myExpr{ast.BadExpr{From: 3, To: 5}}))
	fmt.Println("02" + kind(&myExpr{}))
	fmt.Println("03" + kind(myIdent{Ident: id}))
	fmt.Println("04" + kind(&myIdent{Ident: id}))
	fmt.Println("05" + kind(myStmt{ast.EmptyStmt{Semicolon: 9}}))
	v := types.NewVar(token.NoPos, nil, "v", types.Typ[types.Int])
	fmt.Println("06" + kind(myVar{v}))
	fmt.Println("07" + kind(&myVar{v}))
	fmt.Println("08" + kind(mySock{}))
	fmt.Println("09" + kind(&mySock{syscall.SockaddrInet4{Port: 80}}))
	fmt.Println("10" + kind(myText{parse.TextNode{NodeType: parse.NodeText, Text: []byte("t")}}))
	fmt.Println("11" + kind(&myText{parse.TextNode{NodeType: parse.NodeText}}))
	fmt.Println("12" + kind(myList{ListNode: &parse.ListNode{NodeType: parse.NodeList}}))
	fmt.Println("13" + kind(id) + kind(v) + kind(&syscall.SockaddrInet4{}) + kind(3))
	// The values still do what they did.
	me := myIdent{Ident: id, note: "n"}
	fmt.Println("14", me.Name, me.Pos(), me.note, myVar{v}.Name(), myVar{v}.Type())
	var e ast.Expr = me.Ident
	_, isMine := e.(*ast.Ident)
	fmt.Println("15", isMine)
}
