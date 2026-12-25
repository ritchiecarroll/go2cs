package main

import "fmt"

type Kind uint8
type Num int

const (
	A Kind = iota + 1
	B
	C
)

const (
	U0 = iota + 5
	U1
	U2
)

const (
	N0 Num = iota
	N1
)

const base = 5

func main() {
	a := [...]string{A: "a", B: "b", C: "c"}
	b := [...]string{U0 - base: "u0", U1 - base: "u1", U2 - base: "u2"}
	c := [...]string{A - 1: "a", B - 1: "b"}
	d := [...]string{N0: "n0", N1 + 1: "n1"}
	e := []string{U1 & 3: "x", 5: "y"}
	f := [8]string{A * 2: "x", U0 % 3: "y"}
	g := [...]int{'c' - 'a': 3, 'd' - 'a': 4}
	h := []int{int(B): 1, int(C) + 1: 2}
	k := [...]string{(U1): "p", (A + B): "q"}
	fmt.Printf("%q %q %q %q %q %q %v %v %q\n", a, b, c, d, e, f, g, h, k)
}
