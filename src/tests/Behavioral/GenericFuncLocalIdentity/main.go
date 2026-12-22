// A defined type in a generic function is a type of its own for each instantiation of the function, whether or not it
// names a type parameter. Two values from two instantiations are never equal, are two keys of a map and do not match each
// other's type assertions.
package main

import "fmt"

func key[T any]() any {
	type key struct{}
	return key{}
}

func num[T any](n int) any {
	type num int
	return num(n)
}

func used[T any](v T) any {
	type box struct{ v T }
	return box{v}
}

func isMine[T any](v any) bool {
	type key struct{}
	_, ok := v.(key)
	return ok
}

type G[T any] struct{ v T }

func (g G[T]) mark() any {
	type mark struct{ n int }
	return mark{1}
}

func (g G[T]) twice() (any, func() any) {
	type t struct{ n int }
	return t{1}, func() any { type t struct{ n int }; return t{1} }
}

func iface[T any](v any) string {
	type local interface{ Get() T }
	switch v.(type) {
	case local:
		return "local"
	}
	return "no"
}

func main() {
	fmt.Println(key[int]() == key[int](), key[int]() == key[string]())
	fmt.Println(num[int](1) == num[int](1), num[int](1) == num[string](1))
	fmt.Println(G[int]{}.mark() == G[int]{}.mark(), G[int]{}.mark() == G[string]{}.mark())
	m := map[any]int{key[int](): 1, key[string](): 2, key[bool](): 3}
	fmt.Println(len(m), m[key[int]()], m[key[string]()])
	a, f := G[int]{}.twice()
	fmt.Println(a == f(), f() == f())
	fmt.Printf("%T %T %T %T\n", key[int](), num[string](1), used(1), G[bool]{}.mark())
	fmt.Printf("%T %T\n", used("a"), used(G[int]{}))
	fmt.Println(isMine[int](key[int]()), isMine[string](nil), iface[int](3))
	kindsMain()
	usesMain()
}
