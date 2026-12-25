package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	v := append([]func(n int) int{func(n int) int { panic("no") }}, func(n int) int { return n })
	fmt.Printf("%T\n", v)
}
