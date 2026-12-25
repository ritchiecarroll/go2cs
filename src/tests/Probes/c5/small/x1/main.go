package main

import "fmt"

func id[T any](v T) T { return v }

func hold[T any](v T) any { return id(struct{ V T }{v}) }

func held[T ~int | ~string](v any) bool {
	id(struct{ V T }{})
	_, ok := v.(struct{ V T })
	return ok
}

func main() { fmt.Println(held[int](hold(1)), held[string](hold(1))) }
