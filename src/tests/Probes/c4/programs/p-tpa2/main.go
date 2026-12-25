package main

import (
	"fmt"
)

func f[T any](v T) {
	type L [2]struct{ V T }
	var l L
	l[1].V = v
	fmt.Println(l, len(l))
}
func main() { f(3); f("x") }
