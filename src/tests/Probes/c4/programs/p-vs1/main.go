package main

import "fmt"

type Hooks []func(names ...string) int

func main() {
	var h Hooks
	h = append(h, func(names ...string) int { return len(names) })
	for _, f := range h {
		fmt.Println(f("a", "b"))
	}
}
