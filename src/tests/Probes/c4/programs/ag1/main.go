package main

import "fmt"

type Gs[T any] []func() T

func main() {
	some := []func() [2]int{nil}
	v := append(some, func() [2]int { return [2]int{1, 1} })
	fmt.Printf("%T %T\n", v, append(Gs[[2]int]{}, func() [2]int { return [2]int{1, 2} }))
}
