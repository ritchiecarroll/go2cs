package main

import "fmt"

type T struct {
	a int
	_ int
}

func main() { x, y := T{1, 7}, T{1, 8}; fmt.Println(x == y, len(map[T]int{x: 1, y: 2}), x) }
