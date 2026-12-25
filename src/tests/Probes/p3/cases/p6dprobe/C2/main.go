package main

import "fmt"

// The literals do not mention T: they lift inside a generic function.
func gen[T any](t T) int {
	type L map[struct{ A int }]struct{ B int }
	l := L{{A: 5}: {B: 6}}
	_ = t
	return l[struct{ A int }{5}].B
}

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

func (b box[T]) count() int {
	type L []map[string]struct{ N int }
	l := L{{"a": {N: 3}}}
	return l[0]["a"].N
}

func main() {
	fmt.Println(gen("s"), gen(1), box[int]{2}.count())
}
