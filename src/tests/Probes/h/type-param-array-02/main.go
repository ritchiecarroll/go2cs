package main

import "fmt"

func cswap() [2][3]int {
	var a [2][3]int
	a[0][0], a[1][0] = 1, 2
	a[1], a[0] = a[0], a[1]
	return a
}

func tswap[A ~[2]B, B ~[3]int]() A {
	var a A
	a[0][0], a[1][0] = 1, 2
	a[1], a[0] = a[0], a[1]
	return a
}

func main() {
	fmt.Println(cswap(), tswap[[2][3]int]())
}
