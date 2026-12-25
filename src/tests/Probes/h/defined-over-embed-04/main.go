package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }
func (i inner) Get() int   { return i.v }

type base struct{ inner }

type defined base

type pbase struct{ *inner }

type pdefined pbase

type mid struct{ base }

type deep mid

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

type holder struct{ d defined }

func run(h *holder) {
	(&h.d).Set(21)
	fmt.Println(h.d.v, (&h.d).Get())
}

func main() {
	var d defined
	(&d).Set(8)
	fmt.Println(d.v, (&d).Get())
	f := (&d).Set
	f(11)
	fmt.Println(d.v)
	func() {
		defer (&d).Set(19)
	}()
	fmt.Println(d.v)
	(&d).inner.Set(31)
	fmt.Println(d.v)

	pd := pdefined{&inner{}}
	(&pd).Set(12)
	fmt.Println(pd.v)

	var dp deep
	(&dp).Set(14)
	fmt.Println(dp.v)

	var g gdefined[string]
	(&g).Set(15)
	fmt.Println(g.v)

	var b base
	(&b).Set(17)
	fmt.Println(b.v)

	type local base
	var l local
	(&l).Set(18)
	fmt.Println(l.v)

	var h holder
	(&h.d).Set(20)
	fmt.Println(h.d.v)
	run(&h)

	fv := (&d).inner.Set
	fv(41)
	fmt.Println(d.v)

	w1 := func(v int) { g.Set(v) }
	w1(42)
	fmt.Println(g.v)
	w2 := g.inner.Set
	w2(43)
	fmt.Println(g.v)

	arr := [2]defined{}
	(&arr[1]).Set(22)
	fmt.Println(arr[1].v)
}
