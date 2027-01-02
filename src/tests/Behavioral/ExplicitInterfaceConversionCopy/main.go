package main

import "fmt"

// An explicit conversion to an interface copies its operand, however the interface is written. `any(x)` and `Shower(x)`
// did; a target written as an interface literal, and a source whose type is a type parameter, shared the array of x.

type pair [2]int

func (p pair) Show() int { return p[0] }

type cell struct {
	N int
	A [2]int
}

func (c cell) Show() int { return c.A[0] }

type outer struct{ cell }

type box[E any] struct{ A [2]E }

type Shower interface{ Show() int }

type blank interface{}

// Snap is the shape the fault was found in: a snapshot taken through a pointer.
func (c *cell) Snap() interface{} { return interface{}(*c) }

func (c *cell) put(x int) { c.A[0] = x }

func named[T Shower](x T, change func(*T)) Shower { r := Shower(x); change(&x); return r }

func literal[T Shower](x T, change func(*T)) any {
	r := interface{ Show() int }(x)
	change(&x)
	return r
}

func empty[T any](x T, change func(*T)) any { r := interface{}(x); change(&x); return r }

func element[T Shower](xs []T, x T) any { r := Shower(xs[0]); xs[0] = x; return r }

func pointee[T Shower](p *T, change func(*T)) any { r := Shower(*p); change(p); return r }

func arrayOf[T any](x [2]T, y T) any { r := interface{}(x); x[0] = y; return r }

func boxed[T any](b box[T], y T) any { r := interface{}(b); b.A[0] = y; return r }

// A value read for the last time moves into the interface, and a pointer, a slice and a number are no copies at all.
func moved[T any](x T) any { y := x; return interface{}(y) }

func shared[T any, P interface {
	*T
	put(int)
}](p P) interface{ put(int) } {
	return interface{ put(int) }(p)
}

func main() {
	p, c := pair{1, 2}, cell{1, [2]int{2, 3}}
	plain := [2]int{5, 6}
	a := interface{}(p)
	b := (interface{})(c)
	d := interface{ Show() int }(p)
	e := interface{ Shower }(c)
	f := (interface{ Show() int })((outer{c}).cell)
	g := interface{}(interface{}(plain))
	h := []interface{}{interface{}(plain), interface{}(c.A)}
	m := map[interface{}]string{interface{}(plain): "plain"}
	i, j := any(p), blank(c)
	p[0], c.A[0], plain[0] = 100, 200, 300
	fmt.Println(a, b, d, e, f, g, h, m, i, j)
	fmt.Println(a == interface{}(pair{1, 2}), d.Show(), e.Show(), m[[2]int{5, 6}])

	s := &cell{1, [2]int{2, 3}}
	old := s.Snap()
	s.N, s.A[0] = 9, 100
	fmt.Println(old, *s)

	rows := [][2]int{{1, 2}, {3, 4}}
	var out []interface{}
	for k := range rows {
		out = append(out, interface{}(rows[k]))
	}
	rows[0][0] = 100
	ch := make(chan interface{}, 1)
	ch <- interface{}(rows[1])
	rows[1][1] = 100
	fmt.Println(out, <-ch, rows)

	o := outer{cell{1, [2]int{2, 3}}}
	q := interface{ Show() int }(o)
	u := struct{ cell }{o.cell}
	v := interface{ Show() int }(u)
	w := interface{}(u)
	o.A[0], u.A[0] = 50, 51
	fmt.Println(q, v, w, q.Show(), v.Show())

	p, c = pair{1, 2}, cell{1, [2]int{2, 3}}
	setP, setC := func(p *pair) { p[0] = 100 }, func(c *cell) { c.A[0] = 100 }
	fmt.Println(named(p, setP), named(c, setC))
	fmt.Println(literal(p, setP), literal(c, setC))
	fmt.Println(empty(p, setP), empty(c, setC), empty(3, func(n *int) { *n = 4 }))
	fmt.Println(element([]pair{p}, pair{7, 7}), element([]cell{c}, cell{}))
	p2, c2 := p, c
	fmt.Println(pointee(&p2, setP), pointee(&c2, setC), p2, c2)
	fmt.Println(arrayOf([2]int{1, 2}, 100), arrayOf([2]pair{p, p}, pair{100}))
	fmt.Println(boxed(box[int]{[2]int{1, 2}}, 100), boxed(box[pair]{[2]pair{p, p}}, pair{100}))
	fmt.Println(moved(p), moved(c), moved("text"))

	sl := []int{1, 2}
	ps := &p
	x, y := interface{}(sl), interface{}(ps)
	sl[0], p[1] = 10, 20
	fmt.Println(x, *y.(*pair), y.(*pair) == ps)
	shared(&c).put(77)
	fmt.Println(c)
}
