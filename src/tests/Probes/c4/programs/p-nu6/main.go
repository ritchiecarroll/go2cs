package main

import "fmt"

func main() {
	const (
		A = iota
		B
	)
	iota := 5
	fmt.Println(A, B, iota)
}
