package main

import "fmt"

var counts = map[string]int{"a": 1}

func main() {
	v := []func(ss ...string) int{func(ss ...string) int { panic("no") }}
	fmt.Printf("%T\n", v)
}
