// The constraint of another package, of a union and of two type parameters, and struct types with embeds.
package main

import (
	"fmt"

	"StructTypeParameterForms/lib"
)

type in struct{ V int }
type emb struct {
	in
	*pt
	Q []pt
}

func farther[T lib.XY](x int) T       { return T{Y: x} }
func eitherOf[T lib.Either](x int) *T { return &T{x, x + 1} }
func own[T pt | lib.Pt](x int) T      { return T{X: x} }
func embedded[T ~struct {
	in
	*pt
	Q []pt
}](x int) T {
	return T{in: in{x}, pt: &pt{x, x}, Q: []pt{{1, 2}}}
}
func backTo[T lib.XY](v T) struct{ X, Y int } { return struct{ X, Y int }(v) }
func nested[T ~struct{ X, Y int }, S ~struct {
	T T
	L []T
}](v T) S {
	return S{T: v, L: []T{{X: 7}, v}}
}

type nest struct {
	T pt
	L []pt
}

func eq[T ~struct{ X, Y int }](v T) bool { return v == T{1, 2} && T{X: 1, Y: 2} == v }
func calls[T ~struct{ X, Y int }](f func(T) int) int {
	return f(T{X: 3}) + f(T(struct{ X, Y int }{4, 0}))
}

type M interface {
	~struct{ X, Y int }
	Sum() int
}

func (p pt) Sum() int     { return p.X + p.Y }
func meth[T M](x int) int { return T{X: x, Y: 1}.Sum() + T(struct{ X, Y int }{x, 1}).Sum() }

func constraints() {
	fmt.Println(farther[pt](1), farther[lib.Vec](2), *eitherOf[lib.Pt](3), *eitherOf[lib.Vec](4), own[pt](5), own[lib.Pt](6))
	e := embedded[emb](7)
	fmt.Println(e.V, *e.pt, e.Q, backTo(pt{8, 9}), backTo(lib.Vec{1, 2}))
	fmt.Println(nested[pt, nest](pt{5, 5}), eq(pt{1, 2}), eq(lib.Pt{2, 2}))
	fmt.Println(calls(func(p pt) int { return p.X }), meth[pt](4))
	fmt.Println(farther[struct{ X, Y int }](1), backTo(struct{ X, Y int }{3, 3}), eq(struct{ X, Y int }{1, 2}))
}
