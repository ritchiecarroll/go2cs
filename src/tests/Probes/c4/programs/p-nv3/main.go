package main

import "fmt"

const X = 2

func main() {
	const (
		A = iota
		B
	)
	const C = 3
	var (
		x = iota1()
	)
	fmt.Println(A, B, C, x)
	for iota := range 2 {
		fmt.Println(iota)
	}
	const D = iota
	f := func(iota int) int { return iota }
	fmt.Println(D, f(4))
}
func iota1() int { return 1 }
