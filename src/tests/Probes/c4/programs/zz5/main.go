package main

import "fmt"

type holder[S comparable] struct{ v S }

func kind[S comparable](v any) S {
	switch x := v.(type) {
	case holder[S]:
		return x.v
	}
	var z S
	return z
}

func main() { fmt.Println(kind[int](holder[int]{4}), kind[[2]int](holder[[2]int]{[2]int{1, 2}})) }
