package main

import (
	"fmt"

	"example.com/anonpk/one"
)

func g[S any](v S, w struct {
	A [2]S
	N int
}) S {
	return w.A[w.N]
}

func main() {
	fmt.Println(g(1, struct {
		A [2]int
		N int
	}{N: 1}))
	fmt.Println(one.Get().N)
}
