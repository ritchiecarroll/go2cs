package main

import "fmt"

func main() {
	const n = 1e1000
	const d = 1e999
	x := n / d
	fmt.Println(x, n/1e998)
	const p, q = 1e6464569, 1e6464568
	y := p / q
	fmt.Println(y)
}
