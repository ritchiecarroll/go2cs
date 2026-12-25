// A type defined over a generic struct, `type Over[T any] A[T]`, holds the storage of an array type argument as its base does: a
// copy of it, in generic code or not, and a conversion to or from the base own their array.
package main

import "fmt"

type A[T any] struct{ V T }
type Over[T any] A[T]
type Third[T any] Over[T]
type Num[T ~int | ~string] A[T]
type Fixed A[[2]int]
type Other[T any] struct{ V T }
type Two[K comparable, V any] struct {
	K K
	V V
}
type Swap[V any, K comparable] Two[K, V]

func (o Over[T]) Get() T   { return o.V }
func (o *Over[T]) Set(v T) { o.V = v }

func open[T any](a *A[T]) Over[T]                         { return Over[T](*a) }
func back[T any](a *Over[T]) A[T]                         { return A[T](*a) }
func id[T any](o *Over[T]) Over[T]                        { return *o }
func assign[T any](a *A[T]) (o Over[T])                   { o = Over[T](*a); return }
func third[T any](o *Over[T]) Third[T]                    { return Third[T](*o) }
func num[T ~int | ~string](a *A[T]) Num[T]                { return Num[T](*a) }
func swap[V any, K comparable](t *Two[K, V]) Swap[V, K]   { return Swap[V, K](*t) }
func unswap[V any, K comparable](s *Swap[V, K]) Two[K, V] { return Two[K, V](*s) }
func cross[T any](a *A[T]) Other[T]                       { return Other[T](*a) }
func uncross[T any](o *Other[T]) (a A[T])                 { a = A[T](*o); return }
func crossList[T any](a *A[T]) ([]Other[T], any)          { return []Other[T]{Other[T](*a)}, Other[T](*a) }
func list[T any](o *Over[T]) ([]Over[T], map[string]Over[T], any) {
	return []Over[T]{*o}, map[string]Over[T]{"k": *o}, *o
}

func main() {
	a := A[[2]int]{[2]int{1, 2}}
	o := open(&a)
	b, c, d, e := back(&o), id(&o), assign(&a), third(&o)
	l, m, x := list(&o)
	o.V[0], b.V[0], c.V[0], d.V[0], e.V[0] = 5, 6, 7, 8, 9
	l[0].V[1] = 10
	fmt.Println(a, o, b, c, d, e, l, m, x)
	g := o
	g.V[1] = 11
	g.Set([2]int{12, 13})
	v := g.Get()
	v[0] = 14
	fmt.Println(o, g, v)
	f := Fixed(a)
	f.V[0] = 15
	h := A[[2]int](f)
	h.V[1] = 16
	fmt.Println(a, f, h, num(&A[int]{17}), num(&A[string]{"s"}))
	t := Two[string, [2]int]{"t", [2]int{1, 2}}
	s := swap(&t)
	u := unswap(&s)
	s.V[0], u.V[0] = 18, 19
	fmt.Println(t, s, u)
	var z Over[[2]int]
	z = o
	z.V[0] = 20
	fmt.Println(o, z, o == z, open(&A[int]{3}), id(&Over[[]int]{[]int{4}}))
	w := A[[2]int]{[2]int{1, 2}}
	p := cross(&w)
	q := uncross(&p)
	ps, pa := crossList(&w)
	w.V[1], p.V[0], q.V[0], ps[0].V[0] = 21, 22, 23, 24
	fmt.Println(w, p, q, ps, pa, cross(&A[string]{"s"}))
}
