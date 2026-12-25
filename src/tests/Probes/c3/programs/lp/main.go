package main

import "fmt"

func g[T any](v T) int {
	type ptr *int
	n := 3
	var p ptr = &n
	*p++
	return n
}

func main() { fmt.Println(g("a")) }
