package main

import (
	"fmt"
	"math"
)

func main() {
	a, b := math.Ln2, math.Ln10
	fmt.Println(a/b, math.Ln2/math.Ln10)
	x, y := 0.1, 0.2
	fmt.Println(x+y, 0.1+0.2)
	p := math.Pi
	fmt.Println(p/180 == math.Pi/180, p*2/360 == math.Pi*2/360, p/4 == math.Pi/4, math.Sqrt2/2 == func() float64 { s := math.Sqrt2; return s / 2 }())
	e, t := math.E, 3.0
	fmt.Println(e/t == math.E/3, 1/t == 1.0/3)
}
