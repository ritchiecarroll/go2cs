package main

import (
	"fmt"
	"math"
)

const (
	a1 = 0.1
	b2 = 0.2
	c  = a1 + b2 // untyped, declared from an expression
	d  = c * 3
	e3 = 1.0 / 3
	n3 = 3
)

const tc float64 = a1 + b2

type Radians float64

func (r Radians) String() string { return fmt.Sprintf("%.3frad", float64(r)) }

const rc Radians = a1 + b2

func kind(v any) string { return fmt.Sprintf("%T", v) }

func main() {
	const lc = a1 + b2
	fmt.Println(c, d, lc, tc, rc)
	fmt.Println(c*1, c+0, c/1, 1*c, c-0.0)
	fmt.Println(c*2, c/2, lc*2, d/3, e3*3, e3+e3+e3)
	var y float64 = c * 2
	x := lc / 2
	fmt.Println(x, y, c == 0.3, c*2 == 0.6, d == 0.9)
	fmt.Println(Radians(c), kind(Radians(c)*2), Radians(c)*2, -Radians(a1+b2), kind(-Radians(a1+b2)))
	fmt.Println(math.Log2E, math.Log2E*2, math.Log10E/2, math.SmallestNonzeroFloat64*2, math.MaxFloat32/2)
	fmt.Println(-(a1 - a1), 0*-a1, -(c - c), a1*-0.0)
	fmt.Println(float64(c)*2, float64(a1+b2)*2, float64(-(a1+b2))/2, float64(n3)/10*3)
	fmt.Println(a1+b2-0.3, (a1+b2)*10, 3*(a1+b2), (a1+b2)/(a1+b2), a1*3+b2*3)
}
