package main

import "fmt"

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type base struct{ inner }
type outer struct{ base }

func recvLocal[A ~[2]outer](v int) int {
	var a A
	a[0].Add(v)
	a[1].base.inner.Add(v + 1)
	return a[0].v*100 + a[1].v
}

func recvRange[A ~[2]outer](v int) int {
	var a A
	for i := range a {
		a[i].Add(v + i)
	}
	return a[0].v*100 + a[1].v
}

func recvClosure[A ~[2]outer](v int) int {
	var a A
	f := func() { a[0].Add(v) }
	f()
	f()
	return a[0].v
}

func main() {
	fmt.Println(recvLocal[[2]outer](1), recvRange[[2]outer](5), recvClosure[[2]outer](6))
}
