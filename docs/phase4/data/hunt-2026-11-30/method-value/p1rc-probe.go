package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }
func (n *node) PVal() int { return n.kind }

type holder struct{ p *node }

type valer interface{ Val() int }

func apply(f func() int) bool { return f() > 0 }
func run(f func() bool) bool  { return f() }

func twoStmts(p, q *node) {
	ok1 := p != nil && apply(p.Val)
	ok2 := q != nil && apply(q.Val)
	fmt.Println(ok1, ok2)
	fmt.Println(p != nil && apply(p.Val))
	fmt.Println(q != nil && apply(q.Val))
}

func lit(p *node, ok bool) bool {
	return ok && run(func() bool { return apply(p.Val) })
}

func litInner(p *node, ok bool) bool {
	return ok && run(func() bool { return p != nil && apply(p.Val) })
}

func elseIf(p *node) string {
	if p == nil {
		return "nil"
	} else if apply(p.Val) {
		return "yes"
	}
	return "no"
}

func tagless(p *node) string {
	switch {
	case p == nil:
		return "nil"
	case apply(p.Val):
		return "yes"
	}
	return "no"
}

func ptrRecv(p *node) bool {
	return p != nil && apply(p.PVal)
}

func iface(i valer, ok bool) bool {
	return ok && apply(i.Val)
}

func valueLocal(ok bool) bool {
	n := node{kind: 1}
	r := ok && apply(n.Val)
	n.kind = 0
	return r
}

func both(p *node, h *holder) bool {
	return p != nil && apply(p.Val) && h.p != nil && apply(h.p.Val)
}

func orAnd(x bool, p *node, y bool) bool {
	return x || apply(p.Val) && y
}

func parenOr(x bool, p *node, y bool) bool {
	return x && (apply(p.Val) || y)
}

func deferArg(p *node) {
	defer fmt.Println(p != nil && apply(p.Val))
	go fmt.Println(p != nil && apply(p.Val))
}

func idx(ps []*node, i int) bool {
	return i < len(ps) && apply(ps[i].Val)
}

func call(get func() *node) bool {
	return get != nil && apply(get().Val)
}

func assignOp(p *node) bool {
	b := true
	b = b && apply(p.Val)
	return b
}

func postStmt(ps []*node) int {
	n := 0
	for i := 0; i < len(ps); i, n = i+1, btoi(ps[i] != nil && apply(ps[i].Val)) {
	}
	return n
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

var pkgF = func(p *node) bool {
	a := p != nil && apply(p.Val)
	b := p != nil && apply(p.Val)
	return a && b
}

var pkgNil *node
var pkgA = pkgNil != nil && apply(pkgNil.Val)
var pkgB = pkgNil != nil && apply(pkgNil.Val)

func main() {
	twoStmts(nil, &node{1})
	fmt.Println(lit(nil, false), litInner(nil, true), elseIf(nil), tagless(nil), ptrRecv(nil), iface(nil, false), valueLocal(true))
	fmt.Println(both(nil, nil), orAnd(true, nil, true), parenOr(false, nil, true), idx(nil, 0), call(nil), pkgF(nil), pkgA, pkgB)
	deferArg(nil)
	fmt.Println(postStmt([]*node{{1}, nil}), assignOp(&node{1}))
}
