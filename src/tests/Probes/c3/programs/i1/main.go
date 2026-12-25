package main

import "fmt"

type T struct {
	a int
	_ int
	b int
}

func main() {
	x := T{1, 7, 2}
	y := T{1, 8, 2}
	fmt.Println(x == y)
}
