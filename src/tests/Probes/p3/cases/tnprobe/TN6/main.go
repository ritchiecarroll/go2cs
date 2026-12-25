package main

import (
	"fmt"

	"P3TN6/lib"
)

type Plain[T any] struct{ v T }

type Agent interface{ ID() string }

type pod struct{}

func (*pod) ID() string { return "pod" }

type Funcs[T Agent] struct{ Items []T }

func (f Funcs[T]) Count() int {
	n := 0
	for _, it := range f.Items {
		if it.ID() != "" {
			n++
		}
	}
	return n
}

func main() {
	fmt.Printf("%T\n%T\n%T\n", Plain[*lib.Item]{}, Plain[lib.Item]{}, Plain[[]lib.Item]{})
	fmt.Printf("%T\n%T\n", Plain[map[string]*lib.Item]{}, lib.Pair[lib.Item, *lib.Item]{})
	fmt.Printf("%T\n", Funcs[*pod]{})
}
