package main

import "fmt"

func a(x int) {
	switch {
	case x < 3:
		fmt.Print("small ")
	default:
		fmt.Print("default ")
		fallthrough
	case x < 6:
		fmt.Print("middle ")
	case x < 7:
		fmt.Print("large ")
	}
	fmt.Println(x)
}

func main() {
	for x := range 9 {
		a(x)
	}
}
