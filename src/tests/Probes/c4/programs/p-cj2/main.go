package main

import "fmt"

func main() {
	const (
		iota = iota
		Y
	)
	fmt.Println(iota, Y)
}
