// A conversion of a struct to a type parameter over its type, `T(x)`, is a copy of x wherever the value goes: an array inside the
// struct is not shared with it. Go copies a struct with its arrays.
package main

import "fmt"

type S struct{ A [2]int }

type arr interface{ ~struct{ A [2]int } }

type R struct{ A [2]int }

func conv[T arr](x S) T        { t := T(x); x.A[0] = 100; return t }
func ret[T arr](p *S) T        { return T(*p) }
func named[T arr](p *S) (t T)  { t = T(*p); return }
func store[T arr](p *T, w S) S { *p = T(w); w.A[0] = 100; return w }
func elem[T arr](xs []T, w S) S {
	xs[0] = T(w)
	w.A[0] = 100
	return w
}
func lits[T arr](p *S) ([]T, map[string]T, [1]T) {
	return []T{T(*p)}, map[string]T{"k": T(*p)}, [1]T{T(*p)}
}
func mapStore[T arr](m map[string]T, p *S) { m["k"] = T(*p) }

type box[T any] struct{ F T }

func field[T arr](p *S) box[T]    { b := box[T]{}; b.F = T(*p); return b }
func fieldLit[T arr](p *S) box[T] { return box[T]{F: T(*p)} }
func send[T arr](ch chan T, p *S) { ch <- T(*p) }
func boxed[T arr](p *S) any       { return any(T(*p)) }
func two[C, A arr](p *A) C        { return C(*p) }
func twoVal[C, A arr](a A) (C, A) {
	c := C(a)
	b := c
	d := A(b)
	return c, d
}
func back[T arr](p *T) S                     { return S(*p) }
func backLit[T arr](p *T) struct{ A [2]int } { return struct{ A [2]int }(*p) }
func app[T arr](xs []T, p *S) []T            { return append(xs, T(*p)) }
func use(s S) S                              { s.A[0]++; return s }
func arg[T arr](p *T) S                      { return use(S(*p)) }
func set[T arr](t T) T                       { return t }
func argT[T arr](p *S) T                     { return set(T(*p)) }
func defr[T arr](p *S, out *T) {
	defer func(t T) { *out = t }(T(*p))
	p.A[0] = 100
}
func clo[T arr](p *S) func() T { t := T(*p); return func() T { return t } }

type gen[E any] struct{ V E }
type oth[E any] struct{ V E }

func lit[E any, H ~struct{ V E }](p *E) H         { return H(struct{ V E }{*p}) }
func litVar[E any, H ~struct{ V E }](p *gen[E]) H { return H(*p) }

func fresh() S       { return S{[2]int{3, 4}} }
func call[T arr]() T { return T(fresh()) }

// inLit returns *p, which a change to the converted value does not reach.
func inLit[E any, H ~struct{ V E }](p *H, set func(*E, int)) H {
	x := struct{ V E }(*p)
	set(&x.V, 10)
	return *p
}
func toGen[E any, H ~struct{ V E }](p *H) gen[E] { return gen[E](*p) }
func toH[E any, H ~struct{ V E }](p *gen[E]) H   { return H(*p) }
func toOth[E any](p *gen[E]) oth[E]              { return oth[E](*p) }
func fromOth[E any](p *oth[E]) (g gen[E])        { g = gen[E](*p); return }

// generics converts between a generic struct, its underlying one and another generic struct, where the array is in the type argument.
func generics[E any](set func(*E, int), g gen[E]) {
	a, b, c, d := inLit(&g, set), toGen[E](&g), toH[E, oth[E]](&g), toOth(&g)
	e := fromOth(&d)
	set(&b.V, 11)
	set(&c.V, 12)
	set(&d.V, 13)
	set(&e.V, 14)
	fmt.Println(a, b, c, d, e, g)
}

func main() {
	x := S{[2]int{1, 2}}
	fmt.Println(conv[S](x), conv[R](x), x)

	r := ret[R](&x)
	r.A[1] = 7
	n := named[R](&x)
	n.A[1] = 8
	fmt.Println(r, n, x)

	var t R
	w := store(&t, x)
	xs := []R{{}}
	w2 := elem(xs, x)
	fmt.Println(t, w, xs, w2, x)

	a, b, c := lits[R](&x)
	a[0].A[0], c[0].A[0] = 50, 51
	bk := b["k"]
	bk.A[0] = 52
	m := map[string]R{}
	mapStore(m, &x)
	f, g := field[R](&x), fieldLit[R](&x)
	f.F.A[0], g.F.A[0] = 53, 54
	ch := make(chan R, 1)
	send(ch, &x)
	bx := boxed[R](&x)
	x.A[0] = 9
	fmt.Println(a, b, c, m, f, g, <-ch, bx, x)

	y := R{[2]int{5, 6}}
	cc := two[S](&y)
	cc.A[0] = 55
	v1, v2 := twoVal[S](y)
	v1.A[0] = 56
	v2.A[1] = 57
	s, l := back(&y), backLit(&y)
	s.A[0], l.A[0] = 58, 59
	fmt.Println(cc, v1, v2, s, l, y, arg(&y), y)

	ap := app([]R{}, &x)
	ap[0].A[0] = 60
	at := argT[R](&x)
	at.A[0] = 61
	var out R
	x2 := x
	defr(&x2, &out)
	fn := clo[R](&x)
	x.A[0] = 62
	fmt.Println(ap, at, out, x2, fn(), x)

	e := S{[2]int{1, 2}}
	h := lit[S, gen[S]](&e)
	h.V.A[0] = 63
	lv := gen[S]{e}
	hv := litVar[S, gen[S]](&lv)
	hv.V.A[0] = 64
	fmt.Println(h, hv, lv, e, call[R]())

	generics(func(s *S, n int) { s.A[1] = n }, gen[S]{S{[2]int{1, 2}}})
	generics(func(p *int, n int) { *p = n }, gen[int]{1})
	generics(func(p *[]int, n int) { (*p)[0] = n }, gen[[]int]{[]int{1, 2}})
}
