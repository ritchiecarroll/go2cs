package main

import "fmt"

type Pair struct{ A, B int }

type Swapped Pair

type holder struct {
	Swapped
	Name string
}

func main() {
	h := holder{Swapped: Swapped{A: 1, B: 2}, Name: "n"}
	h.A = 5
	fmt.Println(h.A, h.Swapped.B, h.Name)
}
