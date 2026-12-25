package main

import "fmt"

type Option[T any] interface{ sealed() }
type Some[T any] struct{ val T }

func (Some[T]) sealed() {}

type None struct{}

func (None) sealed() {}

func find[T any](s []T, ok func(T) bool) Option[T] {
	for _, v := range s {
		if ok(v) {
			return Some[T]{v}
		}
	}
	return None{}
}

func main() {
	fmt.Println(find([]int{1, 2}, func(i int) bool { return i > 1 }), find([]string{"a"}, func(string) bool { return false }))
}
