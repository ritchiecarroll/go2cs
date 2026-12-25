package main

import (
	"fmt"
	"reflect"
)

func f[T any]() any {
	type fixed struct {
		N int
		_ [0]T
	}
	return fixed{N: 1}
}

func is[T any](v any) bool {
	type fixed struct{ N int }
	if v == nil {
		return is[T](fixed{1})
	}
	_, ok := v.(fixed)
	return ok
}

func half[K, V any](v V) any {
	type half struct{ V V }
	return half{v}
}

func g[T any]() any {
	type fixed struct{ N int }
	return fixed{1}
}

type list[T any] struct{ _ T }

func cross[T any](prev any) (any, bool) {
	type fixed struct{ N int }
	_, ok := prev.(fixed)
	return fixed{1}, ok
}

func main() {
	fmt.Printf("%T %T\n", f[int](), f[string]())
	fmt.Println(reflect.TypeOf(f[int]()) == reflect.TypeOf(f[string]()))
	fmt.Println(is[int](nil))
	fmt.Printf("%T\n", half[int]("a"))
	fmt.Println(reflect.TypeOf(g[int]()) == reflect.TypeOf(g[string]()))
	v, _ := cross[int](nil)
	_, ok := cross[string](v)
	fmt.Println(ok)
}
