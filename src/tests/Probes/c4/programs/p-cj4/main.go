package main

import "fmt"

func main() {
	const (
		X = iota
		iota = 7
	)
	fmt.Println(X, iota)
}
