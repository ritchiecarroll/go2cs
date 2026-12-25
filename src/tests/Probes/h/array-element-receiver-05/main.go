package main

import "fmt"

type inner struct{ v int }

type base struct{ inner inner }

type outer struct {
	base  base
	inner inner
	v     int
}

// An element's address is the array's FIRST use: nothing else boxes it first.
func tpaFieldChain[A ~[2]outer](v int) int {
	var a A
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

func tpaElem[A ~[2]outer](v int) int {
	var a A
	e := &a[0]
	e.v = v
	return a[0].v
}

func tpaLeaf[A ~[2]outer](v int) int {
	var a A
	p := &a[0].base.inner.v
	*p = v
	return a[0].base.inner.v
}

func tpaRange[A ~[2]outer](v int) int {
	var a A
	for i := range 2 {
		q := &a[i].base.inner
		q.v = v + i
	}
	return a[0].base.inner.v + a[1].base.inner.v
}

func tpaNamed[A ~[2]outer](v int) (a A) {
	q := &a[0].base.inner
	q.v = v
	return
}

func tpaCopy[A ~[2]outer](v int) (int, int, bool) {
	var a A
	b := a
	kept := &b[1].inner
	kept.v = v
	return a[1].inner.v, b[1].inner.v, kept == &b[1].inner
}

func tpaParam[A ~[2]outer](a A, v int) int {
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

// Controls: a type parameter's array whose element is only read stays unboxed, a parameter alike.
func tpaReadOnly[A ~[2]outer]() int {
	var a A
	return a[1].base.inner.v
}

func tpaParamReadOnly[A ~[2]outer](a A) int { return a[0].v }

type arr [2]outer

func main() {
	fmt.Println(tpaFieldChain[arr](1), tpaElem[arr](2), tpaLeaf[arr](3), tpaRange[arr](4))
	n := tpaNamed[arr](5)
	fmt.Println(n[0].base.inner.v)
	fmt.Println(tpaCopy[arr](6))
	a := arr{}
	fmt.Println(tpaParam(a, 7), a[0].base.inner.v, tpaReadOnly[arr](), tpaParamReadOnly(a))
}
