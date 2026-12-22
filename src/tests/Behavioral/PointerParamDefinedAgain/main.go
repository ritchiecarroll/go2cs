package main

import "fmt"

// A `:=` with several values can give a pointer parameter of the function a new pointer. The parameter then points
// elsewhere, and the variable the caller passed keeps its value.
type node struct {
	v    int
	next *node
}

func plain(p, q *int) int {
	p, ok := q, true
	_ = ok
	*p++
	return *p
}

func walk(n *node) (sum int) {
	n, extra := n.next, n.v
	return n.v*10 + extra
}

func before(n *node) int {
	extra, n := n.v, n.next
	return n.v*10 + extra
}

func swap(p, q *int) (int, int) {
	p, q, n := q, p, *p
	return *p + n, *q
}

func toNil(p *int) bool {
	p, n := nil, *p
	return p == nil && n == 1
}

func address(p *int) int {
	local := 7
	p, n := &local, *p
	local++
	return *p + n
}

func iface(p, q *any) any {
	p, ok := q, true
	_ = ok
	return *p
}

func captured(p, q *int) func() int {
	f := func() int { return *p }
	p, ok := q, true
	_ = ok
	return f
}

func inLiteral(a, b *int) int {
	return func(p, q *int) int {
		p, n := q, *p
		return *p*10 + n
	}(a, b)
}

func generic[T any](p, q *T) T {
	p, ok := q, true
	_ = ok
	return *p
}

func doublePointer(p, q **int) int {
	p, ok := q, true
	_ = ok
	return **p
}

func array(p, q *[2]int) (int, int) {
	p, n := q, p[0]
	p[1] = 9
	return p[0], n
}

func (n *node) last() *node {
	for n.next != nil {
		n = n.next
	}
	return n
}

func (n *node) second() int {
	n, k := n.next, n.v
	return n.v - k
}

func loop(n *node) (sum int) {
	n, limit := n.next, 10
	for n != nil && sum < limit {
		sum += n.v
		n = n.next
	}
	return
}

func main() {
	a, b := 1, 2
	fmt.Println("plain", plain(&a, &b), a, b)
	list := &node{1, &node{2, &node{3, nil}}}
	fmt.Println("walk", walk(list), before(list), loop(list), list.second(), list.last().v, list.v)
	x, y := swap(&a, &b)
	fmt.Println("swap", x, y, a, b)
	fmt.Println("nil", toNil(&a), a)
	fmt.Println("address", address(&a), a)
	var i, j any = 1, "j"
	fmt.Println("iface", iface(&i, &j), i, j)
	f := captured(&a, &b)
	b = 30
	fmt.Println("captured", f(), a)
	fmt.Println("literal", inLiteral(&a, &b), generic(&a, &b), a)
	pa, pb := &a, &b
	fmt.Println("double", doublePointer(&pa, &pb), *pa)
	r, s := [2]int{1, 2}, [2]int{3, 4}
	u, w := array(&r, &s)
	fmt.Println("array", u, w, r, s)
}
