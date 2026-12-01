package main

import "fmt"

type Wrap[E any] struct{ V E }

func Hold[E any](p Wrap[E]) *Wrap[E] { return &p }

func Keep[E any](v E) *E { return &v }

func Apply[E any](f func(E) *E, v E) *E { return f(v) }

func Last[E any](xs ...E) *E { return &xs[len(xs)-1] }

func Ident[E any](v E) E { return v }

type Num interface{ ~int | ~[2]int }

func KeepN[E Num](v E) *E { return &v }

func KeepC[E comparable](v E) *E { return &v }

type T struct{ Arr [2]int }

func main() {
	a := [2]int{1, 2}
	w := Wrap[[2]int]{a}
	h := Hold(w)
	w.V[0] = 9
	fmt.Println(h.V)

	k := Keep[[2]int](a)
	kf := Keep[[2]int]
	k2 := kf(a)
	k3 := Apply(Keep[[2]int], a)
	l := Last(a, a)
	n := KeepN(a)
	c := KeepC(a)
	id := Ident(a)
	t := T{a}
	kt := Keep(t)
	pa := &a
	kp := Keep(*pa)
	ks := Keep(t.Arr)
	a[0] = 7
	t.Arr[0] = 8
	fmt.Println(*k, *k2, *k3, *l, *n, *c, id, *kt, *kp, *ks)
}
