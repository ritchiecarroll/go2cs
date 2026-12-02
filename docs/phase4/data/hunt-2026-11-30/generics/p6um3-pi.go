package main

import "fmt"

type Pair [2]int

func (p Pair) Key() int { return p[0] }

func inner[T interface{ Key() int }](v T) int { return v.Key() }

func outer[T interface{ Key() int }](v T) int { return inner(v) + 1 }

func innerK[K comparable, T interface{ Key() K }](v T) K { return v.Key() }

func outerK[K comparable, T interface{ Key() K }](v T) K { return innerK[K](v) }

func main() {
	fmt.Println(outer(Pair{3, 4}), outerK[int](Pair{5, 6}))
}
