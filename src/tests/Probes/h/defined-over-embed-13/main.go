package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }
func (i inner) Get() int   { return i.v }

// value embed
type base struct{ inner }

type defined base

// pointer embed
type pbase struct{ *inner }

type pdefined pbase

// two hops
type mid struct{ base }

type deep mid

// generic
type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

func main() {
	var d defined
	(&d).Set(8)
	fmt.Println(d.v, d.Get())
	d.Set(9)
	p := &d
	p.Set(10)
	fmt.Println(d.v)

	f := (&d).Set
	f(11)
	fmt.Println(d.v)

	pd := pdefined{&inner{}}
	(&pd).Set(12)
	pd.Set(13)
	fmt.Println(pd.v)

	var dp deep
	(&dp).Set(14)
	fmt.Println(dp.v)

	var g gdefined[string]
	(&g).Set(15)
	gf := (&g).Set
	gf(16)
	fmt.Println(g.v)

	var b base
	(&b).Set(17)
	fmt.Println(b.v)

	type local base
	var l local
	(&l).Set(18)
	fmt.Println(l.v)
}
