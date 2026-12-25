package main

import "fmt"

func main() {
	var h []func(names ...string) int
	h = append(h, func(names ...string) int { return len(names) })
	fmt.Println(h[0]("a", "b"))
}
