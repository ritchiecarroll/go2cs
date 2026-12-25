package main

import "fmt"

type S1[T any] struct {
	A [2]T
	N int
	X T
}

func plain[T any]() { // a composite literal that leaves the T fields out
	s := S1[T]{N: 1}
	fmt.Println("lit", s, len(fmt.Sprint(s.X)))
}

func nested[T any]() {
	s := []S1[T]{{N: 2}, {N: 3}}
	fmt.Println("nest", s)
	var z S1[T]
	fmt.Println("var", z)
	m := make([]S1[T], 2)
	fmt.Println("make", m)
}

func main() {
	plain[int]()
	plain[[2]int]()
	nested[[2]int]()
	plain[S1[[2]int]]()
	nested[S1[[2]int]]()
	fmt.Println(S1[[2]int]{N: 1})
	fmt.Println(S1[S1[[2]int]]{N: 1})
}
