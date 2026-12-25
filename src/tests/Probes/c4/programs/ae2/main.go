package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	var v any = append([]func(ss ...string) int{func(ss ...string) int { panic("no") }}, func(ss ...string) int { return len(ss) })
	fmt.Printf("%T\n", v)
}
