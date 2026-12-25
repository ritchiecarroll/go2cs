package main

import "fmt"

func gen[T any](t T) int {
	type L map[struct{ A int }]struct{ V T }
	l := L{{A: 1}: {V: t}}
	return len(l)
}

func main() { fmt.Println(gen(1)) }
