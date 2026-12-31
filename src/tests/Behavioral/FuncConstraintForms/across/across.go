// Package across: the same with a library that declares the constraints.
package across

import (
	"errors"
	"fmt"

	"FuncConstraintForms/across/lib"
)

type H func(string) error

func (h H) Name() string { return fmt.Sprintf("H%v", h == nil) }

type G func(string) error

func (G) Name() string { return "G" }
func (g *G) Reset()    { *g = nil }

type Handler interface {
	~func(string) error
	Name() string
}

type Mux[K comparable, H Handler] struct{ m map[K]H }

func NewMux[K comparable, H Handler]() *Mux[K, H] { return &Mux[K, H]{map[K]H{}} }
func (x *Mux[K, H]) Handle(k K, h H) *Mux[K, H]   { x.m[k] = h; return x }
func (x *Mux[K, H]) Do(k K, s string) string {
	h, ok := x.m[k]
	if !ok {
		return "none"
	}
	return lib.Serve(h, s)
}
func (x *Mux[K, H]) Raw(k K) func(string) error { return x.m[k] }

type conf struct{ n int }
type With func(*conf)

func (w With) String() string { return "w" }

type Pred func(struct {
	ID   int
	Name string
}) bool

func local[F interface {
	~func(int) int
	comparable2
}](f F) string {
	return f.Mark() + fmt.Sprint(f(2))
}

type comparable2 interface{ Mark() string }
type M func(int) int

func (M) Mark() string { return "m" }

type both interface {
	lib.Handler
	Reset2()
}
type B2 func(string) error

func (B2) Name() string { return "B2" }
func (B2) Reset2()      { fmt.Println("reset2") }
func all[F both](f F) string {
	f.Reset2()
	defer f.Reset2()
	return lib.Serve(f, "both") + fmt.Sprint(f == nil)
}

func swap[F ~func() int](a, b F) (F, F) { a, b = b, a; return a, b }
func pick[F ~func() int](m map[string]func() int, c chan func() int, x any) (r []int) {
	var f F
	var ok bool
	f, ok = m["k"]
	r = append(r, f(), b2i(ok))
	f, ok = <-c
	r = append(r, f(), b2i(ok))
	f, ok = x.(func() int)
	return append(r, f(), b2i(ok))
}
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
func nested[F ~func() int](xs []func() int) (s string) {
	var f, g F
	var i, j int
	for i, f = range xs {
	inner:
		for j, g = range xs {
			if j > i {
				break inner
			}
			s += fmt.Sprint(f(), g(), ";")
		}
	}
	return s + fmt.Sprint(i, j)
}
func seq[F ~func() int](yes func(func(int, func() int) bool)) (s int) {
	var k int
	var f F
	for k, f = range yes {
		s += k * f()
	}
	return
}

// Run runs it.
func Run() {
	h := H(func(s string) error { return errors.New(s) })
	g := G(func(s string) error { return nil })
	fmt.Println(lib.Serve(h, "a"), lib.Serve(g, "b"), lib.ServeAll("c", h, h))
	mux := NewMux[string, H]().Handle("x", h)
	fmt.Println(mux.Do("x", "d"), mux.Do("y", ""), mux.Raw("x")("raw"))
	var c conf
	fmt.Println(lib.Apply(&c, With(func(c *conf) { c.n++ }), With(func(c *conf) { c.n += 5 })), c.n)
	fmt.Println(lib.Value(3), lib.Value(func() int { return 4 }))
	v, p, s, m := lib.Keep(func() int { return 5 })
	fmt.Println(v(), (*p)(), s[0](), m["v"]())
	n, q, _, _ := lib.Keep(6)
	fmt.Println(n, *q)
	fmt.Println(lib.Each(func(r struct {
		ID   int
		Name string
	}) bool {
		return r.ID > 1
	}), lib.Each(Pred(func(r struct {
		ID   int
		Name string
	}) bool {
		return r.Name == "r"
	})), lib.Each(func(r lib.Row) bool { return r.ID == 0 }))
	fmt.Println(local(M(func(n int) int { return n * n })))
	fmt.Println(all(B2(func(s string) error { return nil })))
	one := func() int { return 1 }
	two := func() int { return 2 }
	a, b := swap(one, two)
	fmt.Println(a(), b())
	ch := make(chan func() int, 1)
	ch <- two
	fmt.Println(pick[func() int](map[string]func() int{"k": one}, ch, one))
	fmt.Println(nested[func() int]([]func() int{one, two}))
	fmt.Println(seq[func() int](func(yield func(int, func() int) bool) { _ = yield(3, one) && yield(4, two) }))
}
