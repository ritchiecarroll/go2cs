package main

import "fmt"

type pair[A, B any] struct {
	a A
	b B
}
type wrap[K ~[4]byte] struct {
	p pair[K, int]
	k K
}

func zero[K ~[4]byte]() wrap[K] { var w wrap[K]; return w }

func main() {
	w := zero[[4]byte]()
	fmt.Println(len(w.p.a), len(w.k))
}
