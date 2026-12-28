// Package methods: a func type beside methods, in functions and types.
package methods

import "fmt"

type Meth interface {
	~func(int) int
	Name() string
	Twice(n int) (int, error)
}
type A func(int) int
type B func(int) int

func (a A) Name() string             { return "A" }
func (a A) Twice(n int) (int, error) { return a(a(n)), nil }
func (b B) Name() string             { return fmt.Sprint("B", b == nil) }
func (b B) Twice(n int) (int, error) { return 0, fmt.Errorf("no %d", n) }

func use[F Meth](f F, n int) string {
	v, err := f.Twice(n)
	g := f.Name
	return fmt.Sprint(f.Name(), f(n), v, err, g())
}
func inline[F interface {
	~func(int) int
	Name() string
}](f F) string {
	return f.Name() + fmt.Sprint(f(1))
}
func pass[F Meth](f F) string                        { return inline(f) + named(f) }
func named[N interface{ Name() string }](n N) string { return n.Name() }
func mk[F Meth](g func(int) int) F                   { return g }
func nilf[F Meth]() string                           { var f F; return f.Name() }

type Holder[F Meth] struct{ f F }

func (h Holder[F]) Do() string           { return h.f.Name() + fmt.Sprint(h.f(3)) }
func (h *Holder[F]) Set(f func(int) int) { h.f = f }

func iface[F Meth](f F) string {
	var n interface{ Name() string } = f
	_, ok := any(f).(A)
	return n.Name() + fmt.Sprintf("%T %v", f, ok)
}

// Run runs it.
func Run() {
	a := A(func(n int) int { return n + 1 })
	b := B(func(n int) int { return n * 2 })
	fmt.Println(use(a, 1), use(b, 5))
	fmt.Println(inline(a), pass(a), pass(b))
	fmt.Println(mk[A](func(n int) int { return -n })(4), nilf[B]())
	h := Holder[B]{b}
	fmt.Println(h.Do())
	h.Set(func(n int) int { return 7 })
	fmt.Println(h.Do(), iface(a), iface(b))
}
