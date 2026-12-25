package main

import "fmt"

func main() {
	x := []byte{'a'}
	switch string(x) {
	case func() string { x[0] = 'b'; return "b" }():
		fmt.Println("b")
	default:
		fmt.Println("default", string(x))
	}
	n := 3
	switch n {
	case func() int { return n + 0 }(), 9:
		fmt.Println("n")
	}
	switch {
	case func() bool { n++; return n == 4 }():
		fmt.Println("n is", n)
	}
}
