package main

import "fmt"

type node struct {
	v    int
	next *node
}

type NodePtr *node

func use[P ~*node](p P) int { return (*p).v }

func plain(q *node) int { return q.v }

type holder[P ~*node] struct{ p P }

// a *node where P is expected
func callArg[P ~*node](q *node) int { return use[P](q) }

func lit[P ~*node](q *node) holder[P] { return holder[P]{p: q} }

func litPos[P ~*node](q *node) holder[P] { return holder[P]{q} }

func slice[P ~*node](q *node) []P { return []P{q} }

func app[P ~*node](ps []P, q *node) []P { return append(ps, q) }

func mp[P ~*node](q *node) map[string]P {
	m := map[string]P{}
	m["a"] = q
	return m
}

func ch[P ~*node](q *node) P {
	c := make(chan P, 1)
	c <- q
	return <-c
}

func idx[P ~*node](ps []P, q *node) {
	ps[0] = q
}

// a P where *node is expected
func toCore[P ~*node](p P) *node {
	var q *node = p
	return q
}

func retCore[P ~*node](p P) *node { return p }

func assignCore[P ~*node](p P) int {
	var q *node
	q = p
	return q.v
}

func passCore[P ~*node](p P) int { return plain(p) }

func eq[P ~*node](p P, q *node) bool { return p == q }

func main() {
	n := &node{v: 7}
	np := NodePtr(n)
	fmt.Println(callArg[*node](n), callArg[NodePtr](n))
	fmt.Println((*node)(lit[NodePtr](n).p).v, lit[*node](n).p.v, (*node)(litPos[NodePtr](n).p).v)
	fmt.Println(len(slice[NodePtr](n)), slice[*node](n)[0].v, len(app[NodePtr](nil, n)))
	fmt.Println((*node)(mp[NodePtr](n)["a"]).v, (*node)(ch[NodePtr](n)).v, ch[*node](n).v)
	ps := make([]NodePtr, 1)
	idx(ps, n)
	fmt.Println((*node)(ps[0]) == n)
	fmt.Println(toCore(np) == n, retCore(np) == n, retCore(n) == n, assignCore(np), passCore(np), passCore(n))
	fmt.Println(eq(np, n), eq(n, n), eq(np, &node{}))
}
