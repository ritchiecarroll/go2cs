package main

import "fmt"

type name string

func (n name) String() string { return "N:" + string(n) }

type Tagged[T any] struct {
	fmt.Stringer
	Val T
}

func main() {
	t := Tagged[int]{name("x"), 3}
	fmt.Println(t.String(), t.Val)
	var s fmt.Stringer = t
	fmt.Println(s.String())
}
