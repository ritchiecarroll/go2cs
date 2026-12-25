package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

var kept *inner

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

type base struct{ inner }

type outer struct{ base }

func loc(v int) (int, bool, int, int) {
	var a [2]outer
	a[1].base.inner.Keep(v)
	k := kept == &a[1].inner
	q := &a[0].base.inner
	q.v = v + 1
	f := a[1].base.inner.Set
	f(v + 3)
	return a[1].v, k, a[0].v, a[1].v
}

func dset(p *[2]outer, v int) {
	defer (*p)[1].base.inner.Set(v)
}

func main() {
	k1, kk, a0, a1 := loc(1)
	fmt.Println("local:", k1, kk, a0, a1)
	var arr [2]outer
	dset(&arr, 14)
	fmt.Println("defer set:", arr[1].v)
}
