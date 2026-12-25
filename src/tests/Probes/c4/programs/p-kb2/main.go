package main

import "fmt"

type Pair[T any] struct {
	T    string
	Held T
}

func main() {
	p := Pair[int]{Held: 1, T: "text"}
	fmt.Println(p.Held, p.T)
}
