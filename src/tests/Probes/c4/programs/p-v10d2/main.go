package main

import "fmt"

type B[T any] struct{ v T }

func (b B[T]) m() any { type L [2]struct{ V T }; l := L{{b.v}, {b.v}}; k := l; k[0].V = l[1].V; return k }
func f[T any](v T) any {
	type L [2]struct{ V T }
	type S []struct{ V T }
	type M map[string]struct{ N int }
	s := S{{v}}
	s = append(s, struct{ V T }{v})
	fmt.Println(len(s), M{"a": {1}})
	return L{1: {v}}
}

func main() { fmt.Println(f(1), f("x"), B[int]{3}.m()) }
