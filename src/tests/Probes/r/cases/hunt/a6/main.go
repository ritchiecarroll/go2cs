package main

import "fmt"

type node struct {
	buf [4]byte
	n   int
}

type nodes [3]*node

type cell[T any] struct {
	buf [4]byte
	v   T
}

type cells[T any] [3]*cell[T]

func main() {
	var a nodes
	var c cells[string]
	a[1] = &node{n: 5}
	c[2] = &cell[string]{v: "x"}
	fmt.Println(a[0] == nil, a[1].n, c[0] == nil, c[2].v, len(c[2].buf))
}
