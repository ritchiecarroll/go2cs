package main

import "fmt"

type Hook func(names ...string) int
type Hooks []Hook

func main() {
	h := Hooks{func(names ...string) int { return len(names) }}
	h = append(h, func(names ...string) int { return 3 }, nil)
	for _, f := range h {
		if f != nil {
			fmt.Println(f("a", "b"))
		}
	}
	fmt.Printf("%T %T\n", h, h[0])
}
