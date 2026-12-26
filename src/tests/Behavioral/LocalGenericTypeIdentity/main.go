// LocalGenericTypeIdentity guards a type with parameters of its own that a GENERIC function declares. Go makes a type of it for
// each instantiation of the function: the box[int] of boxOf[int] is not the box[int] of boxOf[string], and `%T` writes the
// function's arguments before a semicolon, `main.box[string;int]`. The lifted C# type had the type's own parameters alone, so
// the two were one type, and a type that names the function's parameter, or is used in a slice, a map or a pointer, did not
// build. forms.go holds interfaces, embeds, a type inside a func literal and Go's numbers, `main.G[main.loc·1]`, for a local type in
// a type argument.
package main

import (
	"fmt"
	"reflect"
)

type pair[A, B any] struct {
	a A
	b B
}

func boxOf[T any]() any {
	type box[K any] struct{ k K }
	return box[int]{1}
}

func withOuter[T any](t T) (any, any) {
	type box[K any] struct {
		k    K
		t    T
		next *box[K]
	}
	b := box[string]{k: "k", t: t}
	b.next = &box[string]{k: "n", t: t}
	bs := []box[string]{b, {k: "x"}}
	m := map[string]box[bool]{"a": {k: true}}
	fmt.Println(b.k, b.t, b.next.k, len(bs), bs[1].k, m["a"].k, m["b"].k)
	return b, &b
}

func kinds[T any]() []any {
	type list[E any] []E
	type dict[K comparable, V any] map[K]V
	type num[E any] int
	type fn[E any] func(E) T
	type iface[E any] interface{ Get() (E, T) }
	l := list[int]{1, 2}
	l = append(l, 3)
	d := dict[string, T]{}
	n := num[string](4)
	n++
	var f fn[int] = func(int) (t T) { return }
	var i iface[int]
	return []any{l, d, n, f, &i, pair[list[int], T]{a: l}}
}

type holder[H any] struct{ h H }

func (h holder[H]) local() any {
	type box[K any] struct{ k K }
	return box[H]{h.h}
}

func zeroed[T any](v any) bool {
	type box[K any] struct{ k K }
	_, ok := v.(box[int])
	switch v.(type) {
	case box[string]:
		return true
	case *box[int]:
		return true
	}
	return ok
}

func self[T any](n int) any {
	type box[K any] struct{ k K }
	if n == 0 {
		return box[int]{7}
	}
	return self[T](n - 1)
}

func same(a, b any) {
	fmt.Printf("%v %T %T\n", reflect.TypeOf(a) == reflect.TypeOf(b), a, b)
}

func plain() any {
	type box[K any] struct{ k K }
	return box[int]{1}
}

func main() {
	fmt.Println(boxOf[int]() == boxOf[string](), boxOf[int]() == boxOf[int]())
	same(boxOf[int](), boxOf[string]())
	a, ap := withOuter(1)
	b, bp := withOuter("s")
	same(a, b)
	same(ap, bp)
	for i, k := range kinds[int]() {
		same(k, kinds[string]()[i])
		same(k, kinds[int]()[i])
	}
	same(holder[int]{1}.local(), holder[string]{"a"}.local())
	fmt.Println(zeroed[int](boxOf[int]()), self[int](0) == self[int](1), self[int](2) == self[[]int](0))
	same(plain(), plain())
	fmt.Printf("%v %+v\n", boxOf[int](), plain())

	forms()
}
