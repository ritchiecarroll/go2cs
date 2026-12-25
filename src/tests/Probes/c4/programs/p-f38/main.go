package main

import "fmt"

type Gen[E any] struct {
	M map[string]struct{ K E }
}

func main() {
	g := Gen[int]{M: map[string]struct{ K int }{"a": {3}}}
	fmt.Println(g.M["a"].K, g)
}
