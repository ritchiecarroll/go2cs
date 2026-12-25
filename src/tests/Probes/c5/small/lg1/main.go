package main

import "fmt"

type Code int32

func main() {
	x := 3
	f := func() Code {
		if x > 2 {
			return 5
		}
		return 7
	}
	fmt.Println(f())
	fmt.Println(func() Code { return 1 }())
	g := func(b bool) uint8 {
		switch {
		case b:
			return 1
		default:
			return 2
		}
	}
	fmt.Println(g(true))
}
