package main

// A value-receiver method value in the right operand of && or ||. Go evaluates that operand only when the left one
// lets it, and evaluating `p.Val` there saves a copy of `*p`, so a nil guard on the left keeps the copy from
// dereferencing nil, and a left operand that writes the receiver is seen by it. The converter declares that copy as a
// pattern inside the operand, after its left side, never ahead of the statement. A loop condition's copy is taken
// before every pass, never once ahead of the loop. Rows: && and ||, nested, a case, a while-style and a three-clause
// loop, a left operand that writes the receiver, a field path, package level, a loop condition's left operand, and a
// nil receiver reached, which panics as Go does.

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

type holder struct{ p *node }

func apply(f func() int) bool { return f() > 0 }

func andGuard(p *node) string {
	if p != nil && apply(p.Val) {
		return "and yes"
	}
	return "and no"
}

func orGuard(p *node) string {
	if p == nil || !apply(p.Val) {
		return "or nil"
	}
	return "or set"
}

func nested(p, q *node) bool {
	return p != nil && (q == nil || apply(q.Val)) && apply(p.Val)
}

func caseGuard(p *node) string {
	switch {
	case p != nil && apply(p.Val):
		return "case yes"
	default:
		return "case no"
	}
}

func forGuard(ps []*node) int {
	i := 0
	for i < len(ps) && ps[i] != nil && apply(ps[i].Val) {
		i++
	}
	return i
}

func clauseGuard(ps []*node) int {
	n := 0
	for i := 0; i < len(ps) && ps[i] != nil && apply(ps[i].Val); i++ {
		n++
	}
	return n
}

func set(h *holder, n *node) bool { h.p = n; return true }

func leftWrites(h *holder) bool {
	return set(h, &node{kind: 3}) && apply(h.p.Val)
}

func fieldGuard(h *holder) bool {
	return h.p != nil && apply(h.p.Val)
}

var pkgNil *node
var pkgLevel = pkgNil != nil && apply(pkgNil.Val)

func loopLeft(p *node) int {
	n := 0
	for apply(p.Val) && n < 3 {
		n++
		p.kind--
	}
	return n
}

func reached(p *node, ok bool) (msg string) {
	defer func() { msg = fmt.Sprint(recover()) }()
	if ok && apply(p.Val) {
		return "applied"
	}
	return "skipped"
}

func main() {
	fmt.Println(andGuard(nil), andGuard(&node{kind: 1}))
	fmt.Println(orGuard(nil), orGuard(&node{kind: 2}))
	fmt.Println(nested(nil, nil), nested(&node{kind: 1}, nil), nested(&node{kind: 1}, &node{kind: 0}))
	fmt.Println(caseGuard(nil), caseGuard(&node{kind: 4}))
	fmt.Println(forGuard([]*node{{kind: 1}, {kind: 2}, nil, {kind: 3}}), clauseGuard([]*node{{kind: 1}, nil, {kind: 3}}))
	fmt.Println(leftWrites(&holder{}), fieldGuard(&holder{}), fieldGuard(&holder{p: &node{kind: 5}}))
	fmt.Println(pkgLevel)
	fmt.Println(loopLeft(&node{kind: 2}), reached(nil, false), reached(nil, true))
}
