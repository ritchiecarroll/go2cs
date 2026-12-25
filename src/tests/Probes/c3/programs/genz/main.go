package main

import "fmt"

type G[T any] struct {
	n   int
	val T
	arr [3]int
}

func main() {
	var g G[string]
	fmt.Println(g, G[string]{n: 1}, G[string]{val: "x"})
}
