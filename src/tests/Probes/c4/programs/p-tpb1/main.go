package main

import (
	"fmt"
)

type G[T any] struct{ v T }

func main() {
	type loc struct{ n int }
	fmt.Printf("%T %T %T\n", G[loc]{}, loc{}, []G[loc]{})
}
