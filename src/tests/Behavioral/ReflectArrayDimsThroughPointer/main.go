// ReflectArrayDimsThroughPointer guards an array type whose element reaches ANOTHER array through a
// pointer -- [4]*[4]T -- at every position the converter stamps array lengths for the reflection
// bridge: a nil pointer conversion, a live value, a struct field, a func parameter, and a slice and a
// channel element. A generic that receives the value is checked against the same descriptor.
//
// The one part of a Go array type the managed emission cannot hold is its LENGTH, so the bridge's
// descriptors carry it as positional dims cargo: an array consumes the head and hands the tail to its
// element, and a pointer hands its dims through unshifted. reflect.ArrayOf spells [4]*[4]T as [4, 4]
// on that rule. Every converter producer stopped its walk at the first inner pointer and spelled the
// same type [4], so one Go type had two descriptors: the inner Len read 0 and the type printed as
// [4]*[]T, and the identity against ArrayOf/PointerTo failed. json-iterator's type_tests are the
// measured consumer: their seven (*[4]*[4]T)(nil) types are the first block below.
//
// Each row prints String and Len at every level, then rebuilds the type from its leaf with
// ArrayOf/PointerTo and asserts the result IS the same reflect.Type.
//
// Boundary, not covered here: a LIVE [4]*[4]T value whose FIRST element is nil and which no static
// position stamps. Its inner length is measured from the value, and a nil first element has nothing to
// measure (the r39d rule: never invent what no source knows). A generic's own zero value of such a
// type parameter (`var z T`, `new(T)`) is that boundary too: its elements are nil pointers.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

// chain spells t level by level: each array with its length, each pointer, slice and channel by kind,
// down to the first type that is none of those.
func chain(t reflect.Type) string {
	var b strings.Builder
	for depth := 0; depth < 8; depth++ {
		switch t.Kind() {
		case reflect.Array:
			fmt.Fprintf(&b, "[%d]", t.Len())
		case reflect.Pointer:
			b.WriteString("*")
		case reflect.Slice:
			b.WriteString("[]")
		case reflect.Chan:
			b.WriteString("chan ")
		default:
			b.WriteString(t.Kind().String())
			return b.String()
		}
		t = t.Elem()
	}
	return b.String()
}

// rebuild constructs t again from its leaf with the run-time type constructors.
func rebuild(t reflect.Type) reflect.Type {
	switch t.Kind() {
	case reflect.Array:
		return reflect.ArrayOf(t.Len(), rebuild(t.Elem()))
	case reflect.Pointer:
		return reflect.PointerTo(rebuild(t.Elem()))
	}
	return t
}

func report(label string, t reflect.Type) {
	fmt.Printf("%-22s %-22v chain=%-28s rebuilt=%v\n", label, t, chain(t), rebuild(t) == t)
}

type holder struct {
	A [4]*[4]int16
	P *[4]*[4]int16
	S []*[4]*[4]int16
	C chan [2]*[3]int16
}

func take(p *[4]*[4]uint32, q [2]*[3]byte) {}

func typeOfValue[T any](x T) reflect.Type {
	return reflect.TypeOf(x)
}

func main() {
	fmt.Println("(a) nil pointer conversions -- json-iterator's seven:")
	oracle := []any{
		(*[4]*[4]bool)(nil),
		(*[4]*[4]byte)(nil),
		(*[4]*[4]float64)(nil),
		(*[4]*[4]int32)(nil),
		(*[4]*[4]*string)(nil),
		(*[4]*[4]string)(nil),
		(*[4]*[4]uint8)(nil),
	}
	for i, x := range oracle {
		report(fmt.Sprintf("oracle[%d]", i), reflect.TypeOf(x))
	}
	report("deeper", reflect.TypeOf((*[2]*[3]*[5]int8)(nil)))
	fmt.Println("byte==uint8:", reflect.TypeOf(oracle[1]) == reflect.TypeOf(oracle[6]))

	fmt.Println("(b) a live value:")
	v := [4]*[4]int{&[4]int{1, 2, 3, 4}, &[4]int{}, nil, nil}
	report("value", reflect.TypeOf(v))
	report("&value", reflect.TypeOf(&v))
	fmt.Println("value==nil-conversion.Elem:", reflect.TypeOf(v) == reflect.TypeOf((*[4]*[4]int)(nil)).Elem())

	fmt.Println("(c) struct fields:")
	ht := reflect.TypeOf(holder{})
	for i := 0; i < ht.NumField(); i++ {
		report("field "+ht.Field(i).Name, ht.Field(i).Type)
	}
	fmt.Println("field A==S.Elem.Elem:", ht.Field(0).Type == ht.Field(2).Type.Elem().Elem())

	fmt.Println("(d) func parameters:")
	ft := reflect.TypeOf(take)
	report("In(0)", ft.In(0))
	report("In(1)", ft.In(1))
	fmt.Println("In(0).Elem.Len==field A.Len:", ft.In(0).Elem().Len() == ht.Field(0).Type.Len())

	fmt.Println("(e) slice and channel elements:")
	s := make([][2]*[3]int64, 0)
	report("slice.Elem", reflect.TypeOf(s).Elem())
	arr := [3][2]*[3]int64{}
	report("arr[:].Elem", reflect.TypeOf(arr[:]).Elem())
	ch := make(chan [2]*[3]int64)
	report("chan.Elem", reflect.TypeOf(ch).Elem())
	fmt.Println("slice.Elem==chan.Elem:", reflect.TypeOf(s).Elem() == reflect.TypeOf(ch).Elem())

	fmt.Println("(f) a generic receiving the value:")
	report("typeOfValue(v)", typeOfValue(v))
	fmt.Println("generic==value:", typeOfValue(v) == reflect.TypeOf(v))
}
