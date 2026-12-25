package main

import "fmt"

type cur struct{ i, n int }

func main() {
	for c := (cur{0, 3}); func() bool { return c.i < c.n }(); c.i++ {
		fmt.Print(c.i, " ")
	}
	fmt.Println()
}
