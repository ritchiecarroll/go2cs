package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

type Shape interface {
	Area() float64
	Name() string
}
type Figure interface {
	Area() float64
	Name() string
}
type Wide interface {
	Area() float64
	Name() string
	More() int
}
type sq struct{ s float64 }

func (q *sq) Area() float64 { return q.s * q.s }
func (q *sq) Name() string  { return "sq" }
func (q *sq) More() int     { q.s++; return int(q.s) }

type val struct{ a float64 }

func (v val) Area() float64 { return v.a }
func (v val) Name() string  { return "val" }

func slice[S Shape](xs []S, x S) []S {
	xs[0] = x
	return append(xs, x)
}
func one[S Shape](x S) string {
	var z S
	return fmt.Sprintf("%T %s %v %v", x, x.Name(), x.Area(), any(z) == nil)
}
func ptr[S Shape](p *S, x S)                   { *p = x }
func mp[S Shape](m map[string]S, x S)          { m["x"] = x }
func made[S Shape](f func() S) string          { return f().Name() }
func both[S Shape](f func() S, x S) S          { _ = f().Name(); return x }
func on[S Shape](f func(S) string, x S) string { return f(x) + x.Name() }
func vari[S Shape](xs ...S) int {
	n := 0
	for _, x := range xs {
		n += len(x.Name())
	}
	return n
}

type cell[S Shape] struct{ v S }

func (c *cell[S]) set(x S) S    { old := c.v; c.v = x; return old }
func (c cell[S]) area() float64 { return c.v.Area() }

func drain[R io.Reader](r R) string {
	b, err := io.ReadAll(r)
	return fmt.Sprint(string(b), err)
}

type RC interface {
	Read(p []byte) (int, error)
	Close() error
}
type rc struct{ io.Reader }

func (rc) Close() error { return errors.New("closed") }

func try(f func()) {
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	f()
}

func main() {
	var f Figure = &sq{2}
	var w Wide = &sq{3}
	fs := []Figure{nil, val{4}}
	fs2 := slice(fs, f)
	fmt.Println(fs[0].Name(), len(fs2), fs2[2].Area())
	fmt.Println(one(f), one(w), one[Shape](f), one(&sq{5}), one(val{6}))
	var g Figure
	ptr(&g, f)
	m := map[string]Wide{}
	mp(m, w)
	fmt.Println(g == f, m["x"].More(), w.Area())
	fmt.Println(made(func() Figure { return f }), both(func() Wide { return w }, w).More())
	fmt.Println(on(func(x Figure) string { return fmt.Sprintf("%T ", x) }, f), vari(f, g), vari[Wide](), vari(val{1}, val{2}))
	c := cell[Figure]{}
	fmt.Println(c.set(f) == nil, c.set(val{7}) == f, c.area())
	d := cell[Wide]{w}
	fmt.Println(d.area(), d.set(nil).More())
	var r RC = rc{strings.NewReader("text")}
	fmt.Println(drain(r), r.Close())
	try(func() { var n Figure; fmt.Println(one(n)) })
	try(func() { fmt.Println(d.area()) })
}
