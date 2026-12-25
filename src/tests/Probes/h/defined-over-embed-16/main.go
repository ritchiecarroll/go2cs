package main

import (
	"fmt"
	"sync"
)

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

var kept *inner

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

type base struct{ inner }

type outer struct {
	base
	mu sync.Mutex
}

type NP *[2]outer

func ek[P ~*[2]outer](p P, v int) { (*p)[1].base.inner.Keep(v) }

func ekTwin[P ~*[2]outer](p P, v int) { p[1].base.inner.Keep(v) }

func ekAddr[P ~*[2]outer](p P, v int) { q := &p[0].base.inner; q.v = v }

func loc[A ~[2]outer](v int) (int, bool, int, int) {
	var a A
	a[1].base.inner.Keep(v)
	k := kept == &a[1].inner
	q := &a[0].base.inner
	q.v = v + 1
	f := a[1].base.inner.Set
	f(v + 3)
	return a[1].v, k, a[0].v, a[1].v
}

func dset[A ~[2]outer](p *A, v int) {
	defer (*p)[1].base.inner.Set(v)
}

func main() {
	var arr [2]outer
	ek(&arr, 1)
	fmt.Println("SF1 keep:", arr[1].v, kept == &arr[1].inner)
	var np NP = &arr
	ekTwin(np, 5)
	fmt.Println("SF1 twin:", arr[1].v)
	ekAddr(np, 6)
	fmt.Println("SF1 addr:", arr[0].v)
	k1, kk, a0, a1 := loc[[2]outer](1)
	fmt.Println("SF2 local:", k1, kk, a0, a1)
	dset(&arr, 14)
	fmt.Println("defer set:", arr[1].v)
}
