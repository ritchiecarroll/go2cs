// A type declared inside a generic function is a type of its own for each instantiation, and Go writes the type
// arguments after its name: `main.item[int]`.
package main

import (
	"fmt"
	"reflect"
)

type box struct{ N int }

type holder[T any] struct{ v T }

func one[T any](v T) any {
	type item struct{ V T }
	return item{v}
}

func pointer[T any](v T) any {
	type item struct{ V T }
	return &item{v}
}

func two[K comparable, V any](k K, v V) any {
	type pair struct {
		K K
		V V
	}
	return []pair{{k, v}}
}

func getters[T any]() any {
	type getter interface{ Get() T }
	return []getter{}
}

func function[T any]() any {
	type change func(T) T
	return change(nil)
}

func table[T any](v T) any {
	type list []T
	return map[string]list{"a": {v}}
}

func (h holder[T]) local() any {
	type kept struct{ V T }
	return kept{h.v}
}

func literal[T any](v T) any {
	return func() any {
		type inner struct{ V T }
		return inner{v}
	}()
}

func ordinary() any {
	type item struct{ V int }
	return item{1}
}

func main() {
	for _, v := range []any{
		one(1), one("a"), one(box{1}), one([]int{1}), one(map[string]*box{}), one[any](1), one[error](nil),
		pointer(1), two("k", 1.5), getters[int](), function[string](), table(1), holder[int]{1}.local(), literal(1),
		ordinary(),
	} {
		t := reflect.TypeOf(v)
		fmt.Printf("%T | %#v | %s\n", v, v, t.Name())
	}

	fmt.Println(reflect.TypeOf(one(1)) == reflect.TypeOf(one(2)), reflect.TypeOf(one(1)) == reflect.TypeOf(one("a")))

	// A failed assertion names both types.
	defer func() { fmt.Println(recover()) }()
	_ = one(1).(box)
}
