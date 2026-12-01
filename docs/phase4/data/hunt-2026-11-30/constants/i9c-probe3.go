package main

import (
	"fmt"
	"math"
)

const width = 2.5
const height = 4.0
const n1 = 3
const n2 = 4
const a1 = 0.1
const b2 = 0.2

func show(v any) {
	switch t := v.(type) {
	case float64:
		fmt.Println("float64", t)
	case int:
		fmt.Println("int", t)
	default:
		fmt.Printf("other %T\n", v)
	}
}

func area() float64 { return width * height }

func main() {
	a := width * height
	k := n1 + n2
	c := math.Pi * 2
	d := math.Pi / 180 * width
	g := a1 + b2
	show(a)
	show(k)
	show(c)
	show(d)
	show(g)
	var e any = a
	_, ok := e.(float64)
	fmt.Println(ok, a, k, c, g, area())
	h := a * 2
	show(h)
	lo := min(a, 3.0)
	show(lo)
	var s float64
	s = a1 + b2
	s += a1 + b2
	fmt.Println(s, []float64{a1 + b2}, map[string]float64{"x": a1 + b2}, g+s)
}
