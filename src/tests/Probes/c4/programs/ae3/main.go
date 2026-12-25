package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	v := append([]func(ss ...string) int{func(ss ...string) int { panic("no") }}, func(ss ...string) int { return len(ss) }); _ = v
	fmt.Printf("%T\n", v)
}
