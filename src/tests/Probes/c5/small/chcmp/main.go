package main

import "fmt"

type grid [2]int
type board grid

func main() {
	b := board{1, 2}
	z := board{}
	a := [2]int{1, 2}
	c := [2]int{0, 9}
	var n [2]int
	fmt.Println(b == a, a == b, b == c, b != c, z == n, z == c, c == z, z != a)
}
