package main

import "fmt"

type G[T any] map[string]struct{ V []T }

func main() {
	g := G[int]{"a": {V: []int{7}}}
	fmt.Println(g["a"].V[0])
}
