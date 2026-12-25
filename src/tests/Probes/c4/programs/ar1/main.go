package main

import "fmt"

type Gs[T any] []T

func main() {
	fmt.Printf("%T\n", Gs[[2]int]{{1, 2}})
	fmt.Printf("%T\n", []func() [2]int{nil})
}
