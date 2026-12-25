package main

import "fmt"

type O struct{ n int }

func (o O) Get() int { return o.n }

var saved func() int

func store(f func() int) int { saved = f; return 0 }

func main() {
	o := O{1}
	xs := []int{0}
	xs[store(o.Get)]++
	o.n = 9
	fmt.Println(saved(), xs)
}
