package main

import "fmt"

func main() {
	const (
		X = 2 * iota
		Y
	)
	const iota = iota
	fmt.Println(X, Y, iota)
}
