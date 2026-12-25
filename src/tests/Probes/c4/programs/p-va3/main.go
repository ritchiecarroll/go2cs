package main

import "fmt"

func more[S ~[]E, E any](s S, e E) S { return append(s, e) }

func main() {
	h := more([]func(...string) int{}, func(a ...string) int { return len(a) })
	fmt.Printf("%T %d\n", h, len(h))
}
