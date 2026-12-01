package main

import (
	"fmt"
	"math"
)

const width = 2.5
const height = 4.0
const cc = 2 + 3i

func main() {
	best := -math.MaxFloat64
	tau := 2 * math.Pi
	area := width * height
	neg := -width
	par := (width)
	v := cc + cc
	w := cc * 2
	a, b := width*height, 1
	for _, x := range []float64{1, 5, 3} {
		if x > best {
			best = x
		}
	}
	if q := width * height; q > 1 {
		fmt.Println(q)
	}
	for i := width * height; i < 11; i++ {
		fmt.Println(i)
	}
	var d float64 = width * height
	e := float64(width * height)
	fmt.Println(best, tau, area, neg, par, v, w, a, b, d, e)
	fmt.Printf("%T %T %T %v\n", best, tau, v, area)
	var i any = best
	_, ok := i.(float64)
	fmt.Println(ok)
}
