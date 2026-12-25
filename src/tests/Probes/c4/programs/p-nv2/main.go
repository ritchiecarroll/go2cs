package main

import "fmt"

func b() {
	const (
		A = iota
		B = 1 << iota
	)
	var iota int
	iota++
	fmt.Println(A, B, iota)
}
func main() {
	b()
	const (
		A = iota + 1
	)
	iota := 5
	fmt.Println(A, iota)
}
