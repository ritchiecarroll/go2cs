package main

import (
	"fmt"
	"iter"
)

type S interface {
	Path() iter.Seq[int]
}

func c[N S](n N) int {
	t := 0
	for p := range n.Path() {
		t += p
	}
	return t
}

type V [2]int

func (v V) Path() iter.Seq[int] { return func(y func(int) bool) { y(v[0]) } }

func main() { fmt.Println(c(V{})) }
