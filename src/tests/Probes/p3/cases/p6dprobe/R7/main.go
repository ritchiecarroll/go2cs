package main

import "fmt"

type G[T any] map[string]struct{ F func(T) int }

func main() {
	g := G[int]{"a": {F: func(x int) int { return x + 1 }}}
	fmt.Println(g["a"].F(7))
}
