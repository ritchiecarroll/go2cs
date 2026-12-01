package main

import "fmt"

type In struct{ V [2]int }
type S struct {
	A int
	B In
	C []int
}

func main() {
	s := S{A: 1, B: In{[2]int{1, 2}}, C: []int{1, 2}}
	t := s
	t.A = 2
	t.B.V[0] = 9
	t.C[0] = 9
	fmt.Printf("%+v\n%+v\n", s, t)
}
