package main

import "fmt"

type Set[T any] struct{ vals []T }

func (s Set[T]) Len() int { return len(s.vals) }

func kind(v any) string {
	switch x := v.(type) {
	case Set[interface{}]:
		return fmt.Sprint("set of any ", x.Len())
	case Set[int]:
		return "set of int"
	}
	return "other"
}

func main() {
	var v any = Set[any]{[]any{1, "a"}}
	_, ok := v.(Set[interface{}])
	_, ok2 := v.(Set[any])
	fmt.Println(ok, ok2, kind(v), kind(Set[int]{}))
	_, ok3 := any([]Set[interface{}]{}).([]Set[any])
	fmt.Println(ok3)
}
