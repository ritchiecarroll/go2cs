package main

import "fmt"

type box[T any] struct{ v T }

func (b box[T]) count() int {
	type L []map[string]struct{ V T }
	l := L{{"k": {V: b.v}}}
	return len(l)
}

func main() { fmt.Println(box[int]{2}.count()) }
