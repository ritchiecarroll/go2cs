// What Known issues says stays one type for every instantiation (a local pointer type, a local generic type), a generic
// type over the empty interface, an in-place method expression inside a generic function, a switch without a tag over
// an interface label.
package main

import (
	"fmt"
	"reflect"
)

type E[T any] interface{}
type Getter[T any] struct{ v T }

func (g Getter[T]) Get() T { return g.v }

func ptr[T any]() any {
	type p *int
	var x p
	return x
}

func inner[T any]() any {
	type box[K any] struct{ k K }
	return box[int]{1}
}

func inPlace[T any](v T) T {
	get := struct{ Getter[T] }.Get
	return get(struct{ Getter[T] }{Getter[T]{v}})
}

func label(i any) string {
	switch {
	case i:
		return "true"
	case i == nil:
		return "nil"
	}
	return "other"
}

func main() {
	fmt.Printf("01 %T %T %v\n", ptr[int](), ptr[string](), ptr[int]() == ptr[string]())
	fmt.Printf("02 %T %T %v\n", inner[int](), inner[string](), inner[int]() == inner[string]())
	var e E[int] = 3
	var e2 E[string] = "s"
	_, isInt := e.(int)
	fmt.Println("03", e, e2, isInt, e == any(3), reflect.TypeOf((*E[int])(nil)).Elem().String(), reflect.TypeOf((*E[int])(nil)).Elem().Kind())
	switch x := any(e).(type) {
	case E[int]:
		fmt.Printf("04 %T\n", x)
	}
	fmt.Println("05", inPlace(4), inPlace("s"), inPlace([]int{1}))
	fmt.Println("06", label(true), label(false), label(nil), label(1), label("true"))
}
