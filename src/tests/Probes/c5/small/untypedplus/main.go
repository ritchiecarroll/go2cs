package main

import "fmt"

const half = 0.5
const first = 'a'

func main() {
	var f float64 = +half
	fmt.Println(f, +half)
	next := first + 1
	fmt.Println(next, string(rune(next)))
}
