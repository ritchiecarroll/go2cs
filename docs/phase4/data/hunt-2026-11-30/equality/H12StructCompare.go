package main

import (
	"fmt"
	"math"
)

type In struct {
	S string
	A [2]int8
}
type S struct {
	I  int
	F  float64
	In In
	P  *int
	E  any
}

func main() {
	x := 1
	a := S{1, 0.5, In{"a", [2]int8{1, 2}}, &x, 3}
	b := a
	fmt.Println(a == b)
	b.In.A[1] = 3
	fmt.Println(a == b)
	b = a
	b.F = math.NaN()
	fmt.Println(b == b)
	c := a
	c.F = math.Copysign(0, -1)
	d := a
	d.F = 0
	fmt.Println(c == d)
	e := a
	e.E = int64(3)
	fmt.Println(a == e)
	y := 1
	f := a
	f.P = &y
	fmt.Println(a == f)
	type E struct{}
	fmt.Println(E{} == E{})
}
