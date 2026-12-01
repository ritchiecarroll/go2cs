package main

import "fmt"

func set[T any](dst *T, v T) { *dst = v }

func main() {
	src := [2]int{1, 2}
	var dst [2]int
	set(&dst, src)
	src[0] = 9
	fmt.Println(dst, src)
}
