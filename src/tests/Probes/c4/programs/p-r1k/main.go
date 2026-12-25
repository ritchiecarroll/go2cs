package main

import "fmt"

func lead(v any, rest ...int) { fmt.Println(v, rest) }
func gen[T any](v T, rest ...int) T { return v }

func main() {
	n, xs := 1, []int{1, 2}
	lead("abc"[n:], xs...)
	fmt.Println(gen("abc"[n:], xs...))
}
