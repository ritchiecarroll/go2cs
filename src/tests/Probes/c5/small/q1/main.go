package main

import "fmt"

type Node interface{ Pos() int }

type Expr interface {
	Node
	exprNode()
}
type Word struct{ p int }

func (w *Word) Pos() int  { return w.p }
func (w *Word) exprNode() {}

type nilableNode interface {
	Node
	comparable
}

func walkNilable[N nilableNode](node N, f func(Node) bool) {
	var zero N
	if node != zero {
		f(node)
	}
}

func walkList[N Node](list []N, f func(Node) bool) {
	for _, n := range list {
		f(n)
	}
}

func main() {
	pr := func(n Node) bool { fmt.Println(n.Pos()); return true }
	var e Expr = &Word{3}
	walkNilable(e, pr)
	var none Expr
	walkNilable(none, pr)
	walkNilable(&Word{4}, pr)
	walkList([]Expr{e, &Word{5}}, pr)
}
