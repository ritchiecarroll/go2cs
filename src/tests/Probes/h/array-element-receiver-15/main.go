package main

import "fmt"

type inner struct{ v int }

type base struct{ inner }

type outer struct{ base }

var kept *inner

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) *inner {
	i.v += n
	return i
}

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

func main() {
	var a [2]outer
	ap := &a
	ap[1].v = 13
	(*ap)[1].base.inner.Add(1)
	fmt.Println("index deref value call:", a[1].v)

	f := (*ap)[0].base.inner.Set
	f(15)
	fmt.Println("index deref method value:", a[0].v)

	(*ap)[1].base.inner.Keep(3)
	fmt.Println("index deref box void:", a[1].v, kept == &a[1].base.inner)

	(*ap)[1].base.inner.Set(5)
	fmt.Println("index deref by-ref void:", a[1].v)

	p := &(*ap)[0].base.inner
	p.v = 21
	fmt.Println("index deref field address:", a[0].v)

	q := &(*ap)[1]
	q.v = 22
	fmt.Println("index deref element address:", a[1].v)

	ap[0].base.inner.Add(1)
	fmt.Println("implicit value call:", a[0].v)

	(*ap)[1].Keep(7)
	fmt.Println("index deref element method:", a[1].v, kept == &a[1].base.inner)

	var aa [2][2]outer
	aap := &aa
	(*aap)[1][0].base.inner.Add(2)
	fmt.Println("index deref two indexes:", aa[1][0].v)

	(*ap)[0].base.inner.v = 30
	fmt.Println("index deref plain write:", a[0].v)

	s := make([]outer, 2)
	sp := &s
	(*sp)[1].base.inner.Add(1)
	g := (*sp)[0].base.inner.Set
	g(4)
	(*sp)[1].base.inner.Keep(6)
	fmt.Println("slice deref:", s[0].v, s[1].v, kept == &s[1].base.inner)
}
