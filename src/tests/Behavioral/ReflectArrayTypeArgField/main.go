// ReflectArrayTypeArgField: reflection over a struct field whose type is a type parameter with an unnamed array type
// argument. C# spells every Go [N]E as the one array<E>, so Plain[[3]lib.Item] and Plain[[5]lib.Item] are one C# type
// and the field's length is nowhere in it. Reflection read the length off the struct's zero instance, where the field
// is an array no initializer sized, and answered 0 for every length. It now refuses the length by name; Go answers it.
// Each arm recovers and prints its panic. The controls (an array field whose length the struct declares, and the
// value itself) run as in Go. The last arm, a type parameter's zero in generic code, is the conversion's own refusal
// and is not recovered: the program ends on it.
package main

import (
	"fmt"
	"reflect"

	"ReflectArrayTypeArgField/lib"
)

type Plain[T any] struct{ V T }

type Pair[T any] struct{ A [2]T }

type Outer struct{ P Plain[[3]int] }

type Fixed struct {
	Empty [0]int
	Three [3]lib.Item
}

type local struct{ S string }

func try(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label+":", "panic:", r)
		}
	}()
	fmt.Println(label+":", f())
}

func describe(t reflect.Type) string {
	return fmt.Sprint(t.Kind(), " ", t.Len())
}

// A method's `var z T`: the conversion's refusal for a type parameter's zero with an array type argument.
func (p Plain[T]) Zero() T {
	var z T
	return z
}

func main() {
	try("foreign zero", func() string { return describe(reflect.TypeOf(Plain[[3]lib.Item]{}).Field(0).Type) })
	try("local zero", func() string { return describe(reflect.TypeOf(Plain[[2]local]{}).Field(0).Type) })
	try("int zero", func() string { return describe(reflect.TypeOf(Plain[[4]int]{}).Field(0).Type) })
	try("field set", func() string {
		return describe(reflect.TypeOf(Plain[[3]lib.Item]{V: [3]lib.Item{}}).Field(0).Type)
	})
	try("var zero", func() string {
		var z Plain[[5]byte]
		return describe(reflect.TypeOf(z).Field(0).Type)
	})
	try("pointer elem", func() string { return describe(reflect.TypeOf(&Plain[[3]lib.Item]{}).Elem().Field(0).Type) })
	try("inside a struct", func() string {
		return describe(reflect.TypeOf(Outer{}).Field(0).Type.Field(0).Type)
	})
	try("array of the parameter", func() string { return describe(reflect.TypeOf(Pair[[3]int]{}).Field(0).Type) })
	try("array of the parameter, element", func() string {
		return describe(reflect.TypeOf(Pair[[3]int]{}).Field(0).Type.Elem())
	})
	try("kind only", func() string { return reflect.TypeOf(Plain[[3]int]{}).Field(0).Type.Kind().String() })

	// Controls: an array field whose length the struct declares, and a parameter that is not an array.
	try("declared [0]", func() string { return describe(reflect.TypeOf(Fixed{}).Field(0).Type) })
	try("declared [3]", func() string { return describe(reflect.TypeOf(Fixed{}).Field(1).Type) })
	try("slice argument", func() string { return reflect.TypeOf(Plain[[]int]{}).Field(0).Type.String() })
	try("value length", func() string { return fmt.Sprint(len(Plain[[3]int]{V: [3]int{1, 2, 3}}.V)) })

	fmt.Println("not reached in the conversion:", Plain[[2]int]{}.Zero())
}
