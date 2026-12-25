package main

import "fmt"

const (
	A = iota
	B
)

type Kind int

const KB Kind = 1

func main() {
	x := [...][2]int{A: {1, 2}, B: {3, 4}}
	y := [2][2]int{A: {1, 2}, B: {3, 4}}
	z := [][2]int{KB: {3, 4}}
	w := [][2]string{B: {"a", "b"}}
	a := [2]int{}
	v := [][2]int{B: a}
	fmt.Println(x, y, len(z), z[1], w[1], v[1])
}
