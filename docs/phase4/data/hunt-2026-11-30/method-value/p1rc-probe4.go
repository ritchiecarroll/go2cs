package main

import "fmt"

type node struct{ kind int }

func (n node) Val() int { return n.kind }

func apply(f func() int) bool { return f() > 0 }
func run(f func() bool) bool  { return f() }
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func caseList(p *node) string {
	switch {
	case p == nil, apply(p.Val):
		return "nil or yes"
	}
	return "no"
}

func tagList(k int, p *node) string {
	switch k {
	case 0, btoi(apply(p.Val)):
		return "zero or one"
	}
	return "other"
}

func captureBoth(ok bool) bool {
	n := node{kind: 1}
	r := ok && apply(n.Val) && run(func() bool { return n.kind > 0 })
	n.kind = 0
	return r
}

func boxed(ok bool) bool {
	n := node{kind: 1}
	pn := &n
	r := ok && apply(n.Val)
	pn.kind = 0
	return r
}

func loopLocal() int {
	n := node{kind: 2}
	c := 0
	for apply(n.Val) && c < 5 {
		c++
		n.kind--
	}
	return c
}

func loopRight() int {
	n := node{kind: 2}
	c := 0
	for c < 5 && apply(n.Val) {
		c++
		n.kind--
	}
	return c
}

func clauseContinue(p *node) int {
	c := 0
	for i := 0; apply(p.Val) && i < 9; i++ {
		p.kind--
		if i == 0 {
			continue
		}
		c++
	}
	return c
}

func ifInit(get func() *node) string {
	if p := get(); p != nil && apply(p.Val) {
		return "yes"
	} else if p == nil || !apply(p.Val) {
		return "nil or no"
	}
	return "?"
}

func twice(p *node) bool {
	return p != nil && apply(p.Val) && apply(p.Val)
}

func main() {
	fmt.Println(caseList(nil), tagList(0, nil), captureBoth(true), boxed(true), loopLocal(), loopRight())
	fmt.Println(clauseContinue(&node{3}), ifInit(func() *node { return nil }), twice(&node{1}))
}
