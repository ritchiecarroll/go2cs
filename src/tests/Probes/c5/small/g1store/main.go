package main

import "fmt"

type A [2]int
type S struct {
	N int
	K [2]int
}
type Box[T any] struct{ V T }

func set[T any](p *T, v T)                { *p = v }
func setArr[T ~[2]int](p *T, v T)         { *p = v }
func setCmp[T comparable](p *T, v T)      { *p = v }
func swap[T any](p, q *T)                 { *p, *q = *q, *p }
func zero[T any](p *T)                    { var z T; *p = z }
func elem[T any](s []T, v T)              { s[0] = v }
func field[T any](b *Box[T], v T)         { b.V = v }
func (b *Box[T]) Set(v T)                 { b.V = v }
func local[T any](v, w T, f func(*T)) T   { x := v; f(&x); x = w; return x }
func fromCall[T any](p *T, f func() T)    { *p = f() }
func rng[T any](p *T, vs []T)             { for _, *p = range vs {} }

func main() {
	v := [2]int{8, 9}
	try := func(n string, f func(p *[2]int)) {
		a := [2]int{1, 2}
		s, e := a[:], &a[1]
		f(&a)
		fmt.Println(n, a, s, *e)
	}
	try("any", func(p *[2]int) { set(p, v) })
	try("arr", func(p *[2]int) { setArr(p, v) })
	try("cmp", func(p *[2]int) { setCmp(p, v) })
	try("swap", func(p *[2]int) { w := v; swap(p, &w) })
	try("zero", func(p *[2]int) { zero(p) })
	try("call", func(p *[2]int) { fromCall(p, func() [2]int { return v }) })
	try("range", func(p *[2]int) { rng(p, [][2]int{v}) })
	es := [][2]int{{1, 2}}
	s, e := es[0][:], &es[0][1]
	elem(es, v)
	fmt.Println("elem", es, s, *e)
	b := Box[[2]int]{V: [2]int{1, 2}}
	s = b.V[:]
	field(&b, v)
	fmt.Println("field", b, s)
	b.Set([2]int{5, 5})
	fmt.Println("method", b, s)
	fmt.Println(local([2]int{1, 2}, v, func(p *[2]int) { s = p[:] }), s)
	st := S{1, [2]int{1, 2}}
	s = st.K[:]
	set(&st, S{2, v})
	fmt.Println("struct", st, s)
	d := A{1, 2}
	s = d[:]
	set(&d, A{8, 9})
	fmt.Println("defined", d, s)
}
