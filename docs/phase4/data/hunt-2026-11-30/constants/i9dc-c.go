package main

import (
	"fmt"
	"math"
)

const g = 9.81
const tenth = 0.1

func take(f float32) float32 { return f }

func main() {
	var a float32 = tenth * 0.3
	var b float32 = tenth + 0.6
	var c float32 = g / 3.3
	var d float32 = g * tenth
	var e float32 = 2 * math.Pi / 360
	f := float32(tenth * 0.3)
	h := take(tenth / 0.6)
	var x float32 = 2
	i := x * (tenth * 0.3)
	j := x * tenth * 0.3
	fmt.Println(a, b, c, d, e, f, h, i, j)
	// what float arithmetic on the float32 literal gives, for comparison
	fmt.Println(float32(float64(tenth)*float64(float32(0.3))), float32(float64(tenth)+float64(float32(0.6))), float32(float64(g)/float64(float32(3.3))), float32(float64(tenth)/float64(float32(0.6))))
}
