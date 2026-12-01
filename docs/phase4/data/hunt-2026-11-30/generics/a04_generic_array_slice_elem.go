package main

import "fmt"

func first[T any](xs []T) T { return xs[0] }

func main() {
	xs := [][2]int{{1, 2}}
	v := first(xs)
	v[0] = 9
	fmt.Println(xs, v)
}
