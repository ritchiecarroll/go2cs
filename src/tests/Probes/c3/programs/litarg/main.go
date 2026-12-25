package main

import (
	"fmt"

	"litarg/lib"
)

func a() any { return lib.Set[struct{ X, Y int }]{} }
func b() any { return lib.Set[interface{ Len() int }]{} }

func main() {
	_, o1 := lib.Any().(lib.Set[interface{}])
	_, o2 := lib.Empty().(lib.Set[struct{}])
	_, o3 := lib.Point().(lib.Set[struct{ X, Y int }])
	_, o4 := lib.Lener().(lib.Set[interface{ Len() int }])
	_, o5 := lib.Func().(lib.Set[func(interface{}) error])
	fmt.Println(o1, o2, o3, o4, o5)
	_, p3 := a().(lib.Set[struct{ X, Y int }])
	_, p4 := b().(lib.Set[interface{ Len() int }])
	fmt.Println(p3, p4)
	fmt.Println(lib.Has[interface{}](lib.Any()), lib.Has[struct{}](lib.Empty()), lib.Has[struct{ X, Y int }](lib.Point()), lib.Has[interface{ Len() int }](lib.Lener()), lib.Has[func(interface{}) error](lib.Func()))
	var v any = lib.Set[[]interface{}]{}
	_, q1 := v.(lib.Set[[]any])
	v = lib.Set[map[string]interface{}]{}
	_, q2 := v.(lib.Set[map[string]any])
	v = lib.Set[func(any) interface{}]{}
	_, q3 := v.(lib.Set[func(interface{}) any])
	v = lib.Set[chan interface{}]{}
	_, q4 := v.(lib.Set[chan any])
	v = lib.Set[*interface{}]{}
	_, q5 := v.(lib.Set[*any])
	v = lib.Set[[2]interface{}]{}
	_, q6 := v.(lib.Set[[2]any])
	v = lib.Set[lib.Set[interface{}]]{}
	_, q7 := v.(lib.Set[lib.Set[any]])
	v = lib.Set[interface{ error }]{}
	_, q8 := v.(lib.Set[error])
	v = lib.Set[struct{ V interface{} }]{}
	_, q9 := v.(lib.Set[struct{ V any }])
	fmt.Println(q1, q2, q3, q4, q5, q6, q7, q8, q9)
	switch lib.Point().(type) {
	case lib.Set[struct{ X int }]:
		fmt.Println("x")
	case lib.Set[struct{ X, Y int }]:
		fmt.Println("xy")
	}
	var f any = func(interface{}) interface{} { return nil }
	_, r1 := f.(func(any) any)
	var g any = []struct{ A interface{} }{}
	_, r2 := g.([]struct{ A any })
	fmt.Println(r1, r2)
}
