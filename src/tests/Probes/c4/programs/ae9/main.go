package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	var v any = append([]func(ss ...string) map[string]int{func(ss ...string) map[string]int { return counts }}, func(ss ...string) map[string]int { return counts })
	fmt.Printf("%T\n", v)
}
