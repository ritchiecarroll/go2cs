package main

import "fmt"

type S struct{ A [2]int }

func id[T any](x T) T { return x }

func main() {
	s := S{[2]int{1, 2}}
	t := id(s)
	t.A[0] = 9
	fmt.Println(s, t)
}
