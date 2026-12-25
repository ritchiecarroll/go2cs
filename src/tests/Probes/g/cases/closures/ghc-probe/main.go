package main

import "fmt"

type Inner struct{ hits int }

func (i *Inner) Add(k int) { i.hits += k }

type Mid struct{ in Inner }
type S struct {
	n   int
	mid Mid
}

func main() {
	var s S
	f := func() { s.mid.in.Add(1) }
	f()
	f()
	fmt.Println("deep", s.mid.in.hits)
	arr := [2]Inner{}
	g := func() { arr[0].Add(2) }
	g()
	fmt.Println("idx", arr[0].hits)
}
