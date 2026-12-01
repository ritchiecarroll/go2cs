package main

import "fmt"

func Eq[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(Eq[any](1, 1), Eq[any]("a", 1), Eq[any](nil, nil))
	defer func() { fmt.Println("recovered:", recover()) }()
	fmt.Println(Eq[any]([]int{1}, []int{1}))
}
