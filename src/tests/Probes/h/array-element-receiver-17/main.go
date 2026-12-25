package main

import "fmt"

var kept *inner

type inner struct{ v int }

func (i *inner) Keep(v int) { i.v = v; kept = i }

type mid struct{ inner inner }

type outer struct{ base mid }

func pk(ap *[2]outer, v int) { ap[1].base.inner.Keep(v) }

func pk1(ap *[2]outer, v int) { ap[1].base.inner.v = v }

func gk1[A ~[2]outer](p *A, v int) {
	q := &(*p)[1]
	q.base.inner.v = v
}

func main() {
	a := &[2]outer{}
	pk(a, 1)
	pk1(a, 2)
	gk1(a, 3)
	fmt.Println(a[1].base.inner.v)
}
