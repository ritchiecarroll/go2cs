package main

import "fmt"

func main() {
	x := 0
	next := func() int { x++; return x }
	x, y := next(), next()
	fmt.Println(x, y)
	x, z := 100, next()
	fmt.Println(x, z)
}
