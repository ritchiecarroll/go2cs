// Struct conversions through a chain of defined types that another package declares below a generic type.
package main

import (
	"fmt"

	"P31A/dom"
)

type mine dom.GenInts
type mine2 mine
type local dom.GenInt
type own[T any] struct {
	V   T
	Arr [2]T
	S   []T
	M   map[string]T
	P   *T
}
type ownInt own[int]
type ownTwo ownInt

func show(v int, arr [2]int, s []int, m map[string]int, p *int) string {
	return fmt.Sprint(v, arr, s, m["k"], *p)
}

// touch writes every part of the source after the conversion.
func touch(g *dom.Gen[int]) {
	g.V = 100
	g.Arr[0] = 200
	g.S[0] = 300
	g.M["k"] = 400
	*g.P = 500
}

func main() {
	g := dom.Make(1)
	a := dom.GenInts(g)
	b := dom.GenInt(g)
	touch(&g)
	fmt.Println(1, show(a.V, a.Arr, a.S, a.M, a.P), show(b.V, b.Arr, b.S, b.M, b.P))
	back := dom.Gen[int](a)
	a.Arr[1] = 7
	a.V = 8
	fmt.Println(2, show(back.V, back.Arr, back.S, back.M, back.P), fmt.Sprintf("%T %T", a, back))

	g = dom.Make(2)
	m := mine(g)
	m2 := mine2(g)
	l := local(g)
	touch(&g)
	fmt.Println(3, show(m.V, m.Arr, m.S, m.M, m.P), show(m2.V, m2.Arr, m2.S, m2.M, m2.P), show(l.V, l.Arr, l.S, l.M, l.P))
	g2 := dom.Gen[int](m)
	gi := dom.GenInt(m2)
	gs := dom.GenInts(l)
	mm := mine(m2)
	m.Arr[0], m2.Arr[0], l.Arr[0] = -1, -2, -3
	fmt.Println(4, g2.Arr, gi.Arr, gs.Arr, mm.Arr, fmt.Sprintf("%T %T %T", m, m2, l))

	g = dom.Make(3)
	o := own[int](g)
	oi := ownInt(g)
	ot := ownTwo(g)
	om := own[int](mine(g))
	touch(&g)
	fmt.Println(5, show(o.V, o.Arr, o.S, o.M, o.P), show(oi.V, oi.Arr, oi.S, oi.M, oi.P), show(ot.V, ot.Arr, ot.S, ot.M, ot.P), om.Arr)
	mo := mine(o)
	go2 := dom.GenInts(ot)
	two := ownTwo(o)
	o.Arr[1], ot.Arr[1] = 55, 66
	fmt.Println(6, mo.Arr, go2.Arr, two.Arr, fmt.Sprintf("%T %T", mo, two))

	p := dom.Plain{A: 1, B: [2]int{2, 3}}
	pc := dom.PlainC(p)
	pb := dom.PlainB(pc)
	p.B[0] = 9
	pc.B[1] = 8
	fmt.Println(7, p, pc, pb, dom.Plain(pc))
}
