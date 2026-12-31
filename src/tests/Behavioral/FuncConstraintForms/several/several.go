// Package several: several values at once, one of which converts.
package several

import "fmt"

type Fn func() int

func one(n int) func() int                   { return func() int { return n } }
func two() (int, func() int)                 { fmt.Print("two "); return 1, one(2) }
func three() (func() int, func() int, error) { return one(3), one(4), nil }

func set[F ~func() int](f F) (F, int) { var n int; n, f = two(); return f, n }
func ret[F ~func() int]() (int, F)    { return two() }
func vars[F ~func() int]() (F, F) {
	var a, b F
	var err error
	a, b, err = three()
	fmt.Print(err, " ")
	return a, b
}
func decl[F ~func() int]() F              { var a, b F = both(); _ = a; return b }
func both() (func() int, func() int)      { return one(5), one(6) }
func take[F ~func() int](n int, f F) int  { return n + f() }
func args[F ~func() int]() int            { return take2[F](two()) }
func take2[F ~func() int](n int, f F) int { return n*10 + f() }
func many[F ~func() int](fs ...F) (s int) {
	for _, f := range fs {
		s += f()
	}
	return
}
func spread[F ~func() int]() int { return many[F](both()) }
func back[F ~func() int](f F) (g func() int, n int) {
	n, g = rev(f)
	return
}
func rev[F ~func() int](f F) (int, F) { return 7, f }
func rng[F ~func() int](fs []func() int) (r int) {
	var f F
	var i int
	for i, f = range fs {
		if i == 1 {
			continue
		}
		r = r*10 + f()
	}
	return r*10 + f() + i
}
func fields[F ~func() int]() int {
	var s struct {
		n int
		f F
	}
	m := map[string]F{}
	s.n, s.f = two()
	s.n, m["k"] = two()
	return s.f() + m["k"]() + s.n
}

// Run runs it.
func Run() {
	f, n := set(Fn(nil))
	fmt.Printf("%T %d %d\n", f, f(), n)
	k, g := ret[Fn]()
	fmt.Printf("%T %d %d\n", g, g(), k)
	a, b := vars[Fn]()
	fmt.Println(a(), b(), decl[Fn]()(), args[Fn](), spread[Fn](), take(1, one(1)))
	h, m := back(Fn(one(8)))
	fmt.Printf("%T %d %d\n", h, h(), m)
	fmt.Println(rng[Fn]([]func() int{one(1), one(2), one(3)}), fields[Fn]())
	channels()
}
