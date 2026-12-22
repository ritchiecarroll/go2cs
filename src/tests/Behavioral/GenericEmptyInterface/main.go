// A generic defined type over the empty interface holds any value, as interface{} does. C# has no generic alias, so each
// use is written as any.
package main

import (
	"fmt"

	"go2cs/GenericEmptyInterface/lib"
)

type E[T any] interface{}

type A[K comparable, V any] any

type node[T any] struct {
	value E[T]
	next  *node[T]
	all   []E[T]
	by    map[string]A[string, T]
	get   func(E[T]) A[int, T]
}

type getter[T any] interface {
	E[T]
	Get() T
}

type three struct{}

func (three) Get() int { return 3 }

func wrap[T any](v T) E[T] { return v }

func unwrap[T any](e E[T]) (T, bool) {
	v, ok := e.(T)
	return v, ok
}

func kind[T any](e E[T]) string {
	switch v := e.(type) {
	case nil:
		return "nil"
	case T:
		return fmt.Sprint("T ", v)
	case int:
		return "int"
	case E[string]:
		return "other"
	}

	return "never"
}

func count[T any, C E[T]](c ...C) int { return len(c) }

func read(g getter[int]) int { return g.Get() }

func pick(b bool) E[bool] {
	if b {
		return nil
	}

	return b
}

func main() {
	var zero E[int]
	fmt.Println(zero == nil, wrap(1) == E[int](1), wrap("a") == wrap("b"), wrap(1) == E[string](1))

	n := node[int]{value: 1, all: []E[int]{1, "a", nil, 2.5}, by: map[string]A[string, int]{"k": 7}}
	n.next = &node[int]{value: "next"}
	n.get = func(e E[int]) A[int, int] { return []any{e} }
	n.all = append(n.all, E[int](true), n.next.value)
	fmt.Println(n.value, n.next.value, n.all, len(n.by), n.by["k"], n.by["none"] == nil, n.get(4))

	v, ok := unwrap[int](n.value)
	s, no := unwrap[string](n.value)
	fmt.Println(v, ok, s == "", no)

	fmt.Println(kind[int](nil), kind[int](5), kind[string](5), kind[string]("x"), kind[string](2.5))
	fmt.Println(count[int](1, 2, 3), read(three{}), pick(true), pick(false))

	fmt.Println(alias(box[int]{4}), alias(&box[string]{}), alias(map[string]int{"a": 1}), alias(box[string]{}))

	var x lib.Value[int] = lib.Wrap(8)
	h := lib.Holder[string]{V: "held"}
	fmt.Println(x, h.V, x == lib.Value[string](8))

	p := new(E[int])
	*p = 6
	q := &n.value
	*q = "set"
	fmt.Printf("%v %v %T\n", *p, n.value, *p)
}

type box[T any] struct{ v T }

type same[T any] = box[T]

type pair[K comparable, V any] = map[K]V

func alias(x any) string {
	switch v := x.(type) {
	case same[int]:
		return fmt.Sprint("box ", v.v)
	case *same[string]:
		return "pointer"
	case pair[string, int]:
		return fmt.Sprint("map ", len(v))
	}

	return "no"
}
