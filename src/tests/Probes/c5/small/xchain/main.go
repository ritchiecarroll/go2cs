package main

import (
	"fmt"

	"example.com/xchain/dep"
)

type local dep.Grid

func main() {
	a := [2]int{1, 2}
	z := [2]int{0, 2}
	l := local{1, 2}
	g := dep.Grid{1, 2}
	b := dep.Board{1, 2}
	fmt.Println(l == a, a == l, l == z, l != z)
	fmt.Println(b == a, a == b, b == z, b != z)
	fmt.Println(g == a, a == g, g == z, g != z)
}
