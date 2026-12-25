package main

import "fmt"

type inner struct{ v int }

type outer struct {
	base  struct{ inner inner }
	inner inner
	v     int
}

func locq[A ~[2]outer](v int) int {
	var a A
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

func locElem[A ~[2]outer](v int) int {
	var a A
	e := &a[0]
	e.v = v
	return a[0].v
}

func locBase[A ~[2]outer](v int) int {
	var a A
	b := &a[0].base
	b.inner.v = v
	return a[0].base.inner.v
}

func locLeaf[A ~[2]outer](v int) int {
	var a A
	p := &a[0].base.inner.v
	*p = v
	return a[0].base.inner.v
}

func locInner1[A ~[2]outer](v int) int {
	var a A
	p := &a[1].inner
	p.v = v
	return a[1].inner.v
}

func locRange[A ~[2]outer](v int) int {
	var a A
	for i := range 2 {
		q := &a[i].base.inner
		q.v = v + i
	}
	return a[0].base.inner.v + a[1].base.inner.v
}

func named[A ~[2]outer](v int) (a A) {
	q := &a[0].base.inner
	q.v = v
	return
}

func copyB[A ~[2]outer](v int) (int, int, bool) {
	var a A
	b := a
	kept := &b[1].inner
	kept.v = v
	return a[1].inner.v, b[1].inner.v, kept == &b[1].inner
}

func param[A ~[2]outer](a A, v int) int {
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

func paramCaller[A ~[2]outer](v int) (int, int) {
	var a A
	r := param(a, v)
	return r, a[0].base.inner.v
}

type arr [2]outer

func main() {
	fmt.Println("locq:", locq[arr](1))
	fmt.Println("elem:", locElem[arr](2))
	fmt.Println("base:", locBase[arr](3))
	fmt.Println("leaf:", locLeaf[arr](4))
	fmt.Println("inner1:", locInner1[arr](5))
	fmt.Println("range:", locRange[arr](6))
	n := named[arr](7)
	fmt.Println("named:", n[0].base.inner.v)
	fmt.Println(copyB[arr](8))
	fmt.Println("param:", param[arr](arr{}, 9))
	fmt.Println(paramCaller[arr](10))
}
