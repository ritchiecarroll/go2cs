package main

import (
	"fmt"
	"ws/lib"
	"ws/third"
)

type U struct{ lib.T }

func (U) X() int { return 1 }

type mid struct{ lib.O }

type Two struct {
	mid
	lib.T
}
type Conv struct {
	mid
	lib.T
}

var _ lib.I = Conv{}
var _ lib.I = &Conv{}

type G[E any] struct{ lib.T }

func main() {
	fmt.Println("U", lib.Ask(U{}), third.Ask(U{}))
	fmt.Println("*U", lib.Ask(&U{}), third.Ask(&U{}))
	fmt.Println("Two", lib.Ask(Two{}))
	fmt.Println("Conv", lib.Ask(Conv{}))
	fmt.Println("*Conv", lib.Ask(&Conv{}))
	fmt.Println("anon", lib.Ask(struct{ lib.T }{}))
	fmt.Println("G", lib.Ask(G[int]{}))
	fmt.Println("*G", lib.Ask(&G[int]{}))
}
