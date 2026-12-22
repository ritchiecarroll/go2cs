package main

import (
	"fmt"
	"reflect"
	"sort"
)

// A type declared inside a generic function is a distinct type for each instantiation of that function, and Go
// names it with all of the function's type arguments, whether or not the type uses them.

func names[K comparable, V any](k K, v V) []any {
	type none struct{ n int }
	type onlyV struct{ v V }
	type both struct {
		k K
		v V
	}
	type vs []V
	type fn func(int) int
	type ier interface{ m() }
	return []any{none{1}, onlyV{v}, both{k, v}, vs{v}, fn(nil), (*ier)(nil)}
}

func show(xs []any) {
	for _, x := range xs {
		t := reflect.TypeOf(x)
		fmt.Printf("%T | %s | %s\n", x, t.Name(), t.String())
	}
	fmt.Printf("%#v\n", xs[0])
}

func mk[T any]() any {
	type plain struct{ n int }
	return plain{}
}

func probe[T any](x any) (any, string) {
	type plain struct{ n int }
	switch x.(type) {
	case plain:
		return plain{}, "mine"
	}
	return plain{}, "other"
}

func identity() {
	a, b, c := mk[int](), mk[string](), mk[int]()
	fmt.Println("equal across instantiations", a == b, "within one", a == c)
	pi, _ := probe[int](nil)
	_, same := probe[int](pi)
	_, cross := probe[string](pi)
	fmt.Println("type switch", same, cross)
	m := map[any]int{}
	m[mk[int]()]++
	m[mk[string]()]++
	m[mk[int]()]++
	var counts []int
	for _, v := range m {
		counts = append(counts, v)
	}
	sort.Ints(counts)
	fmt.Println("map keys", len(m), counts)
	fmt.Println("reflect types equal", reflect.TypeOf(mk[int]()) == reflect.TypeOf(mk[string]()))
}

func main() {
	show(names(1, "s"))
	show(names("k", 2.5))
	identity()
}
