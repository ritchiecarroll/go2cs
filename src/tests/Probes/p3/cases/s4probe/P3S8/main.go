package main

import "fmt"

type cell struct {
	x  int
	in [2]int
}

func getE[P *[3]int](p P) P { return p }

type boxE[P *[3]int] struct{ p P }

func (b boxE[P]) get() int { return b.p[1] }

func readSliceE[P *[3]int](ps []P) int { return ps[0][1] }

func readCallE[P *[3]int](p P) int { return getE(p)[1] }

func readMapE[P *[3]int](m map[string]P) int { return m["a"][2] }

func writeSliceE[P *[3]int](ps []P) { ps[0][1] = 50 }

func nestedE[P *[2][3]int](p P) int {
	q := &p[1][2]
	*q = 9
	return p[1][2]
}

func innerE[P *[2]cell](p P) int {
	q := &p[1].in[0]
	*q = 3
	return p[1].in[0]
}

func main() {
	a := [3]int{1, 2, 3}
	fmt.Println(readSliceE([]*[3]int{&a}), readCallE(&a), readMapE(map[string]*[3]int{"a": &a}), boxE[*[3]int]{&a}.get())
	writeSliceE([]*[3]int{&a})
	fmt.Println(a)
	g := [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(nestedE(&g), g)
	c := [2]cell{{x: 1}, {x: 3}}
	fmt.Println(innerE(&c), c)
}
