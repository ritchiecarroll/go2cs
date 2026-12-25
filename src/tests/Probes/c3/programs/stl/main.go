// A composite literal of a type parameter over a struct type, T{X: 5}, and conversions between the two.
package main

import "fmt"

type point struct{ X, Y int }
type celsius point
type named struct {
	X, Y int
}

func (p named) Sum() int { return p.X + p.Y }

func keyed[T ~struct{ X, Y int }](x int) T       { return T{X: x} }
func both[T ~struct{ X, Y int }](x, y int) T     { return T{x, y} }
func empty[T ~struct{ X, Y int }]() T            { return T{} }
func toPoint[T ~struct{ X, Y int }](v T) point   { return point(v) }
func fromPoint[T ~struct{ X, Y int }](p point) T { return T(p) }
func toLiteral[T ~struct{ X, Y int }](v T) int {
	s := struct{ X, Y int }(v)
	return s.X*10 + s.Y
}
func assigned[T ~struct{ X, Y int }](v T) (int, T) {
	s := struct{ X, Y int }(v)
	s.X++
	back := T(s)
	return s.X, back
}
func swapped[T ~struct{ X, Y int }](v T) T {
	p := point(v)
	return T{Y: p.X, X: p.Y}
}
func across[A, B ~struct{ X, Y int }](a A) B { return B(a) }

type summer interface {
	~struct{ X, Y int }
	Sum() int
}

func sum[T summer](x, y int) int { return T{Y: y, X: x}.Sum() }

// Fields that hold references, arrays, and the function's own type parameters.

type record[E any] struct {
	Name  string
	Items []E
	Quad  [2]E
	Next  *record[E]
	Any   any
	F     func(E) string
}

func build[E any, R ~struct {
	Name  string
	Items []E
	Quad  [2]E
	Next  *record[E]
	Any   any
	F     func(E) string
}](name string, e E) R {
	q := [2]E{e, e}
	r := R{Name: name, Items: []E{e}, Quad: q, Any: e, F: func(v E) string { return fmt.Sprint("<", v, ">") }}
	return r
}

type holder[E any] struct{ V E }

func hold[E any, H ~struct{ V E }](v E) (H, []H, *H, map[string]H) {
	return H{V: v}, []H{{V: v}, {}}, &H{V: v}, map[string]H{"k": {v}}
}

type valued[E any] interface {
	~struct{ V E }
	Get() E
}

func (h holder[E]) Get() E { return h.V }

func get[E any, H valued[E]](v E) E {
	h := H{V: v}
	return h.Get()
}

func open[E any](v E) E { return get[E, holder[E]](v) }

func quads[T ~struct{ A [2]int }](v T) ([2]int, [2]int) {
	s := struct{ A [2]int }(v)
	s.A[0] = 100
	t := struct{ A [2]int }(v)
	return s.A, t.A
}

type arr struct{ A [2]int }

type mixed struct {
	N int
	A [2]string
	B [2][3]int
}

// The fields that a literal leaves out hold their zero values, an array's included.
func partly[T ~struct {
	N int
	A [2]string
	B [2][3]int
}](n int) T {
	return T{N: n}
}

func main() {
	fmt.Println(keyed[point](5), keyed[celsius](6), keyed[struct{ X, Y int }](7))
	fmt.Println(both[point](1, 2), both[named](3, 4), empty[celsius]())
	fmt.Println(toPoint(celsius{1, 2}), toPoint(named{3, 4}), fromPoint[named](point{5, 6}))
	fmt.Println(toLiteral(celsius{1, 2}), toLiteral(struct{ X, Y int }{3, 4}))
	fmt.Println(assigned(celsius{1, 2}))
	fmt.Println(swapped(named{1, 2}), across[celsius, named](celsius{8, 9}).Sum(), sum[named](20, 22))
	fmt.Printf("%T %T %T\n", keyed[celsius](1), both[named](1, 2), fromPoint[celsius](point{}))

	r := build[int, record[int]]("r", 3)
	fmt.Println(r.Name, r.Items, r.Quad, r.Next == nil, r.Any, r.F(4))
	s := build[string, record[string]]("s", "x")
	fmt.Println(s.Name, s.Items, s.Quad, s.Any, s.F("y"))

	h, list, ptr, m := hold[string, holder[string]]("v")
	fmt.Println(h.V, list, ptr.V, m["k"].V, h == list[0], list[1].V == "")
	fmt.Println(get[int, holder[int]](11), get[[]int, holder[[]int]]([]int{1}), open("o"), open(1.5))

	a := arr{[2]int{1, 2}}
	fmt.Println(quads(a))
	fmt.Println(a)
	p := partly[mixed](1)
	p.A[1], p.B[1][2] = "a", 5
	fmt.Println(p, len(p.A), partly[mixed](2))
}
