package main

import (
	"fmt"
	"math"
)

const a1 = 0.1
const b2 = 0.2
const sum = a1 + b2
const deg = math.Pi / 180
const typed float64 = a1 + b2
const ln = math.Ln2 / math.Ln10

func rad(d float64) float64 { return d * deg }

func main() {
	fmt.Println(sum, deg, typed, ln)
	fmt.Println(sum == 0.3, rad(90), math.Pi/180, math.Ln2/math.Ln10)
	var d float64 = math.Pi / 180
	e := math.E / 3
	fmt.Println(d, e, math.Float64bits(deg), math.Float64bits(math.Pi/180))
	x, y := 0.1, 0.2
	fmt.Println(x+y, math.Float64bits(math.Pi)/1, math.Pi/180 == d)
	pd := math.Pi
	fmt.Println(pd/180, math.Float64bits(pd/180), math.Ln2/math.Ln10 == func() float64 { a, b := math.Ln2, math.Ln10; return a / b }())
}
