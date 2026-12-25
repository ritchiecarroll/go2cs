package main

import (
	"em3/lib"
	"em3/mid"
	"fmt"
)

type taker struct{}

func (*taker) Take(a string, b ...int) (int, error) { return 99, nil }

type fseal struct{ seal int }
type t0 struct{ lib.Counter }
type t1 struct {
	taker
	lib.Sealed
}
type s1 struct{ lib.Sealed }
type u_full[E any] struct {
	mid.GTwice[int]
	t0
	t1
	item E
}
type x_full struct {
	u_full[int]
	lib.PGen[string]
	fseal
}

func (*x_full) seal() string { return "own" }

type u_nofs[E any] struct {
	mid.GTwice[int]
	t0
	t1
	item E
}
type x_nofs struct {
	u_nofs[int]
	lib.PGen[string]
}

func (*x_nofs) seal() string { return "own" }

type u_nosl[E any] struct {
	mid.GTwice[int]
	t0
	t1
	item E
}
type x_nosl struct {
	u_nosl[int]
	lib.PGen[string]
	fseal
}
type u_nogt[E any] struct {
	t0
	t1
	item E
}
type x_nogt struct {
	u_nogt[int]
	lib.PGen[string]
	fseal
}

func (*x_nogt) seal() string { return "own" }

type u_not0[E any] struct {
	mid.GTwice[int]
	t1
	item E
}
type x_not0 struct {
	u_not0[int]
	lib.PGen[string]
	fseal
}

func (*x_not0) seal() string { return "own" }

type u_not1[E any] struct {
	mid.GTwice[int]
	t0
	item E
}
type x_not1 struct {
	u_not1[int]
	lib.PGen[string]
	fseal
}

func (*x_not1) seal() string { return "own" }

type u_nogen struct {
	mid.GTwice[int]
	t0
	t1
}
type x_nogen struct {
	u_nogen
	lib.PGen[string]
	fseal
}

func (*x_nogen) seal() string { return "own" }

type u_not0nofs struct {
	mid.GTwice[int]
	t1
}
type x_not0nofs struct {
	u_not0nofs
	lib.PGen[string]
}
type u_gts1 struct {
	mid.GTwice[int]
	s1
}
type x_gts1 struct {
	u_gts1
	lib.PGen[string]
}
type u_gts struct {
	mid.GTwice[int]
	lib.Sealed
}
type x_gts struct {
	u_gts
	lib.PGen[string]
}

func main() {
	show := func(n string, v any) { fmt.Println(n, lib.Ask(v)) }
	show("full", x_full{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("nofs", x_nofs{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("nosl", x_nosl{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("nogt", x_nogt{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("not0", x_not0{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("not1", x_not1{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("nogen", x_nogen{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("not0nofs", x_not0nofs{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("gts1", x_gts1{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
	show("gts", x_gts{PGen: lib.PGen[string]{Counter: &lib.Counter{Count: 1}}})
}
