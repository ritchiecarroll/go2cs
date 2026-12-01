package main

import "fmt"

var sink [][]int

func main() {
	a := make([]int, 3, 10)
	b := append(a, 1)
	c := append(a, 2)
	fmt.Println(a, b, c, b[3])
	d := []int{1, 2, 3}
	e := append(d, 4)
	e[0] = 99
	fmt.Println(d, e)
	f := make([]int, 2, 3)
	g := append(f, 7)
	g[0] = 5
	h := append(g, 8)
	h[1] = 6
	fmt.Println(f, g, h)
	sink = append(sink, a, b, d, e, f, g, h)
	fmt.Println(len(a), cap(a), len(e), len(h))
}
