package main

import "fmt"

type node struct{ v int }

func (n *node) Set(v int) { n.v = v }

type SetAny[T any] interface {
	*T
	any
	Set(int)
}

func applyAny[T any, P SetAny[T]](p P, v int) { p.Set(v) }

type SetOnly[T any] interface {
	*T
	Set(int)
}

func applyOnly[T any, P SetOnly[T]](p P, v int) { p.Set(v) }

func main() {
	n := &node{}
	applyAny(n, 2)
	fmt.Println(n.v)
	applyOnly(n, 3)
	fmt.Println(n.v)
}
