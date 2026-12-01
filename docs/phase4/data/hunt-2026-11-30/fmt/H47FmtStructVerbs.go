package main

import "fmt"

type In struct {
	N string
	V []int
}
type S struct {
	A  int
	B  string
	C  In
	D  *In
	E  map[string]int
	F  [2]bool
	G  any
	H  error
	i  float64
	Bs []byte
}

func main() {
	s := S{A: 1, B: "x", C: In{"in", []int{1, 2}}, E: map[string]int{"b": 2, "a": 1}, F: [2]bool{true, false}, G: 3, i: 2.5, Bs: []byte("hi")}
	fmt.Printf("%v\n%+v\n%#v\n%T\n", s, s, s, s)
	var z S
	fmt.Printf("%v\n%+v\n%#v\n", z, z, z)
	fmt.Printf("%v %+v\n", &s.C, &s.C)
}
