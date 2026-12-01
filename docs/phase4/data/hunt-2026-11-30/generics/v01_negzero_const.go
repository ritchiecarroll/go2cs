package main

import "fmt"

func main() {
	fmt.Println(-0.0, min(0.0, -0.0), max(-0.0, -1))
	x := -0.0
	var y float64 = -0.0
	const c = -0.0
	fmt.Println(x, y, c, 1/x > 0)
	z := 0.0
	fmt.Println(-z, min(z, -z))
}
