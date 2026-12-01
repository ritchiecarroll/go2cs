package main

import "fmt"

func id[T any](x T) T { return x }

func main() {
	a := [2]int{1, 2}
	b := id(a)
	b[0] = 9
	fmt.Println(a, b)
}
