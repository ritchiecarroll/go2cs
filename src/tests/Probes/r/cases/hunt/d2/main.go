package main

import "fmt"

type anyOrString interface{ any | string }

type nested interface{ anyOrString }

type celsius float64

func inline[T any | string](m map[string]T, key string) (T, bool) { v, ok := m[key]; return v, ok }

func last[T string | any](v T) T { return v }

func named[T anyOrString](v T) []T { return []T{v, v} }

func through[T nested](v T) (z T) { return z }

func ints[T any | int](v ...T) int { return len(v) }

func slices[T any | []int](v T) string { return fmt.Sprint(v) }

func many[T ~int | any | ~string](v T) T { return v }

func bytes[T any | string | []byte](v T) string { return fmt.Sprintf("%v", v) }

func boxed[T interface{ any | string }](v T) any { return v }

type pair[K comparable, V any | string] struct {
	k K
	v V
}

func (p pair[K, V]) value() V { return p.v }

func main() {
	a, ok := inline(map[string]any{"a": 3}, "a")
	s, _ := inline(map[string]string{"a": "b"}, "a")
	c, _ := inline(map[string]celsius{"a": 1.5}, "a")
	fmt.Println(a, ok, s, c)
	fmt.Println(last(any(4)), last("x"), last(celsius(2)), last([]int{1}))
	fmt.Println(named[any](5), named("y"), named(6), through(7), through("gone") == "")
	fmt.Println(ints[any](1, "2"), ints(1, 2, 3), ints("a"))
	fmt.Println(slices[any](8), slices([]int{1, 2}), slices("s"), slices(true))
	fmt.Println(many[any](9), many("z"), many(1.5), many(celsius(3)))
	fmt.Println(bytes[any](10), bytes("b"), bytes([]byte("c")), bytes(11))
	fmt.Println(boxed[any](12), boxed("d"), boxed(struct{ n int }{13}))
	fmt.Println(pair[string, any]{"k", 14}.value(), pair[int, string]{1, "v"}.value(), pair[int, celsius]{1, 4}.value())
}
