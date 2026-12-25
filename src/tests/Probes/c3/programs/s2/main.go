package main

import "fmt"

type Kind int

const (
	KA Kind = iota
	KB
	KC
)
const (
	A = iota
	B
	C
)
const D int = 1

type T struct{ a [2]int }

var g = []string{A: "a", C: "c"}
var h = [...]string{KA: "a", KC: "c"}
var gk = []string{KA: "a", KC: "c"}

func main() {
	fmt.Println("01", len(g), len(h), len(gk), g[2], h[2], gk[2])
	s := []int{D: 5}
	fmt.Println("02", s)
	t := []T{A: {[2]int{1, 2}}, B: {}}
	fmt.Println("03", t)
	u := [3]string{C: "c"}
	fmt.Println("04", len(u), u[2])
	v := [][]int{A: {1}, C: {2}}
	fmt.Println("05", v)
	w := []map[string]int{KB: {"a": 1}}
	fmt.Println("06", len(w), w[1])
	x := []func() int{KB: func() int { return 1 }}
	fmt.Println("07", x[1]())
	y := []byte{'a': 1, 'b': 2}
	fmt.Println("08", len(y))
}
