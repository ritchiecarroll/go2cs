package main

import "fmt"

type Ref struct{ s string }

func (r *Ref) Conv(s string) string { r.s += s; return r.s }
func (r *Ref) Put(k, v int)         { r.s += fmt.Sprint(k, "=", v, ";") }

type Conv[A any, T any] interface {
	*T
	Conv(A) A
}

type ConvPlus[T any] interface {
	*T
	Conv(string) string
}

func convOne[A any, T any, PT Conv[A, T]](p PT, a A) A { return p.Conv(a) }

func Concrete[T any, PT ConvPlus[T]](p PT) string { return convOne[string, T, PT](p, "x") }

type KV[K comparable, V any, T any] interface {
	*T
	Put(K, V)
}

type VK[V any, K comparable, T any] interface {
	*T
	Put(K, V)
}

func pairOne[K comparable, V any, T any, PT KV[K, V, T]](p PT, k K, v V) { p.Put(k, v) }

func Repeated[X comparable, T any, PT VK[X, X, T]](p PT, x X) { pairOne[X, X, T, PT](p, x, x) }

type stringish interface{ String() string }

type tag struct{ s string }

func (t *tag) String() string { return t.s }

func ext[U interface{ String() string }](u U) string { return u.String() }

func stringer[U fmt.Stringer](u U) string { return "<" + u.String() + ">" }

func labels[T stringish](x T) []T {
	fmt.Println(x.String(), ext(x), stringer(x))
	return []T{x}
}

func main() {
	var r Ref
	fmt.Println(Concrete[Ref](&r), Concrete[Ref](&r))
	Repeated[int, Ref](&r, 1)
	fmt.Println(r.s)
	fmt.Println(len(labels(&tag{"t"})))
}
