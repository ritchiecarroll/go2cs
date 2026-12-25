package main

import "fmt"

type H1[T any] struct{ V T }
type H2[T any] struct{ V T }
type GA[T any] struct{ In struct{ V T } }
type GB[T any] struct{ In struct{ V T } }
type FA[T any] struct{ In struct{ N int } }
type FB[T any] struct{ In struct{ N int } }

func main() {
	h := H1[string]{"h"}
	h2 := H2[string](h)
	h2.V += "+"
	fmt.Println(h, h2, H1[string](h2))
	fa := FA[int]{}
	fa.In.N = 1
	fb := FB[int](fa)
	fb.In.N++
	fmt.Println(fa, fb, FA[int](fb))
	ga := GA[string]{}
	ga.In.V = "g"
	gb := GB[string](ga)
	gb.In.V += "+"
	fmt.Println(ga, gb, GA[string](gb))
}
