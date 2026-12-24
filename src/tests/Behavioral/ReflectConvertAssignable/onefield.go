package main

import (
	"fmt"
	"reflect"
)

type count int
type counts []int
type oneInt struct{ N int }
type oneIntAgain struct{ N int }
type overOneInt oneInt
type oneSlice struct{ S []int }
type oneMap struct{ M map[string]int }
type oneAny struct{ I any }
type oneString struct{ s string }
type oneEmbedded struct{ oneInt }
type oneArray struct{ A [2]int }
type oneFunc struct{ F func() int }
type oneOf[T any] struct{ V T }

// A struct with one field is not a type defined over that field's type: Go neither converts nor assigns the field's value to
// it. Its constructor in C# takes the one field, as a defined type's takes its underlying value.
func oneField() {
	structs := []reflect.Type{
		reflect.TypeFor[oneInt](), reflect.TypeFor[overOneInt](), reflect.TypeFor[oneSlice](), reflect.TypeFor[oneMap](),
		reflect.TypeFor[oneAny](), reflect.TypeFor[oneString](), reflect.TypeFor[oneEmbedded](), reflect.TypeFor[oneArray](),
		reflect.TypeFor[oneFunc](), reflect.TypeFor[oneOf[int]](), reflect.TypeFor[oneOf[[]int]](),
		reflect.TypeFor[struct{ N int }](), reflect.TypeFor[struct{ S []int }](),
	}
	values := []any{7, 2.5, "s", []int{1}, map[string]int{"a": 1}, count(3), counts{4}, func() int { return 1 }, oneInt{5}, oneAny{6}}

	for _, value := range values {
		v := reflect.ValueOf(value)
		for _, t := range structs {
			attempt(fmt.Sprintf("%T converts to %v %t:", value, t, v.CanConvert(t)), func() any {
				return fmt.Sprintf("%+v", v.Convert(t))
			})

			if v.Type().AssignableTo(t) {
				continue
			}

			attempt(fmt.Sprintf("%T set to %v:", value, t), func() any {
				slot := reflect.New(t).Elem()
				slot.Set(v)
				return slot
			})
			attempt(fmt.Sprintf("%T appended to []%v:", value, t), func() any {
				return reflect.Append(reflect.Zero(reflect.SliceOf(t)), v)
			})
			attempt(fmt.Sprintf("%T as a value of map[string]%v:", value, t), func() any {
				m := reflect.MakeMap(reflect.MapOf(reflect.TypeFor[string](), t))
				m.SetMapIndex(reflect.ValueOf("k"), v)
				return m
			})
		}
	}

	// What Go does convert: between structs of the same fields, and between a defined type and its underlying type.
	fmt.Println(reflect.ValueOf(oneInt{8}).Convert(reflect.TypeFor[oneIntAgain]()).Interface().(oneIntAgain).N)
	fmt.Println(reflect.ValueOf(oneInt{9}).Convert(reflect.TypeFor[overOneInt]()).Interface().(overOneInt).N)
	fmt.Println(reflect.ValueOf(overOneInt{10}).Convert(reflect.TypeFor[oneInt]()).Interface().(oneInt).N)
	fmt.Println(reflect.ValueOf(struct{ N int }{11}).Convert(reflect.TypeFor[oneInt]()).Interface().(oneInt).N)
	fmt.Println(reflect.ValueOf(12.5).Convert(reflect.TypeFor[count]()).Interface().(count))
	fmt.Println(reflect.ValueOf([]int{13}).Convert(reflect.TypeFor[counts]()).Interface().(counts))
}
