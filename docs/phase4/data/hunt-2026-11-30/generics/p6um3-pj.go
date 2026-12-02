package main

import "fmt"

type Pair [2]int

func (p Pair) Key() int { return p[0] }

type keyer[K comparable] interface {
	~[2]int
	Key() K
}

type keyerM[K comparable] interface {
	Key() K
}

func innerK[K comparable, T keyer[K]](v T) K { return v.Key() }

func innerM[K comparable, T keyerM[K]](v T) K { return v.Key() }

func main() {
	fmt.Println(innerK[int](Pair{5, 0}), innerM[int](Pair{6, 0}))
}
