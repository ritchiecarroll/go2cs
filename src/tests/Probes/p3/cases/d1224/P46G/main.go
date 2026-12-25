package main

import "fmt"

// A field with its struct's name, and types defined over that struct.
type expr struct {
	pos  int
	expr any
}
type andExpr expr
type deep andExpr

type pair[T any] struct {
	pair T
	n    int
}
type ints pair[int]

type holder struct{ andExpr }
type ptrHolder struct{ *deep }

func (e *andExpr) set(v any) { e.expr = v }
func (e andExpr) get() any   { return e.expr }

func main() {
	a := andExpr{pos: 1, expr: "x"}
	a.set("y")
	p := &a
	p.expr = fmt.Sprint(p.expr, "z")
	d := deep{expr: 2}
	d.expr = d.expr.(int) + 1
	h := holder{andExpr{expr: "held"}}
	e := expr(a)
	fmt.Println(1, a.expr, a.get(), d.expr, h.expr, h.get(), e.expr, expr{expr: 4}.expr, *(&a.expr), andExpr(e) == a)
	i := ints{pair: 5, n: 1}
	i.pair++
	ph := ptrHolder{&d}
	ph.expr = "through"
	f := func(x andExpr) any { return x.expr }
	fmt.Println(2, i.pair, pair[int](i).pair, ph.expr, d.expr, f(a), fmt.Sprintf("%v %+v", a, d), []andExpr{{expr: 1}, {pos: 2}}[0].expr, map[string]deep{"k": {expr: 9}}["k"].expr)
}
