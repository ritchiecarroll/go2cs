package main

import "fmt"

func main() {
	a, b, tag := true, false, false
	switch tag {
	case a && b:
		fmt.Println("and taken")
	default:
		fmt.Println("and missed")
	}
	switch tag {
	case b || a:
		fmt.Println("or taken")
	default:
		fmt.Println("or missed")
	}
}
