package main

import "fmt"

func gen[T any](v T) any {
	type L [2]struct{ V T }
	var l L
	l[1].V = v
	return l[1].V
}
func main() { fmt.Println(gen(3)) }
