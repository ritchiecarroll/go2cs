// Arrays whose inner length is not carried: what a partly known length does to type identity (J252), one question a line.
package main

import (
	"fmt"
	"reflect"
)

func run(label string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	fmt.Println(label, "|", f())
}

type holder struct {
	A [0][2]int
	B [0][3]int
}

func gz[T any]() any {
	var a [2]T
	return a
}

func gz3[T any]() any {
	var a [3]T
	return a
}

func main() {
	a02, a03 := [0][2]int{}, [0][3]int{}
	T := reflect.TypeOf
	run("01 *[0][2]int == *[0][3]int", func() any { return T(&a02) == T(&a03) })
	run("02 [1][0][2]int == [1][0][3]int", func() any { return T([1][0][2]int{}) == T([1][0][3]int{}) })
	run("03 [0][0]int name", func() any { return T([0][0]int{}).String() })
	run("04 [0][2][3]int Len", func() any { return T([0][2][3]int{}).Len() })
	run("05 [2]T zero, T=[3]int, name", func() any { return T(gz[[3]int]()).String() })
	run("06 [2]T zero Len", func() any { return T(gz[[3]int]()).Len() })
	run("07 [2]T zero, T=[3]int == T=[4]int", func() any { return T(gz[[3]int]()) == T(gz[[4]int]()) })
	run("08 [2]T zero, T=[3]int == [2][3]int", func() any { return T(gz[[3]int]()) == T([2][3]int{}) })
	run("09 [3]T zero == [2]T zero", func() any { return T(gz3[[3]int]()) == T(gz[[3]int]()) })
	run("10 map of four types, Go has 3", func() any {
		m := map[reflect.Type]int{}
		m[T(gz[[3]int]())]++
		m[T(gz[[4]int]())]++
		m[T(gz3[[3]int]())]++
		m[T([2][3]int{})]++
		return len(m)
	})
	run("11 [2]T zero Elem Len", func() any { return T(gz[[3]int]()).Elem().Len() })
	run("12 [2]T zero value Index Len", func() any { return reflect.ValueOf(gz[[3]int]()).Index(1).Len() })
	run("13 [2]T zero %T", func() any { return fmt.Sprintf("%T %v", gz[[3]int](), gz[[3]int]()) })
	run("14 [2]T zero Size", func() any { return T(gz[[3]int]()).Size() })
	run("15 [2]T zero assert [2][3]int", func() any { _, ok := gz[[3]int]().([2][3]int); return ok })
	run("16 [2]T zero assert [2][4]int", func() any { _, ok := gz[[3]int]().([2][4]int); return ok })
	run("17 [2]T zero DeepEqual [2][3]int", func() any { return reflect.DeepEqual(gz[[3]int](), [2][3]int{}) })
	run("18 [2]T zero == [2][3]int in any", func() any { return gz[[3]int]() == any([2][3]int{}) })
	run("19 map of any, Go has 1", func() any {
		m := map[any]int{}
		m[gz[[3]int]()]++
		m[[2][3]int{}]++
		return len(m)
	})
	run("20 [][0][2]int{{}} name", func() any { return T([][0][2]int{{}}).String() })
	run("21 [][0][2]int{{}} == [][0][3]int{{}}", func() any { return T([][0][2]int{{}}) == T([][0][3]int{{}}) })
	run("22 [][0][2]int{} name", func() any { return T([][0][2]int{}).String() })
	run("23 [][0][2]int{{}} Elem Len", func() any { return T([][0][2]int{{}}).Elem().Len() })
	run("24 map[string][0][2]int name", func() any { return T(map[string][0][2]int{"a": {}}).String() })
	run("25 map[string][0][2]int Elem Len", func() any { return T(map[string][0][2]int{"a": {}}).Elem().Len() })
	run("26 map elem [0][2]int == [0][3]int", func() any { return T(map[string][0][2]int{"a": {}}) == T(map[string][0][3]int{"a": {}}) })
	run("27 nil *[0][2]int name", func() any { return T((*[0][2]int)(nil)).String() })
	run("28 nil *[0][2]int Elem Len", func() any { return T((*[0][2]int)(nil)).Elem().Len() })
	run("29 chan [0][2]int Elem Len", func() any { return T(make(chan [0][2]int)).Elem().Len() })
	run("30 kinds", func() any {
		return fmt.Sprint(T(a02).Kind(), T(a02).Elem().Kind(), T(a02).Comparable(), T(a02).Name() == "", T(a02).Align())
	})
	run("31 ArrayOf round trip by Zero", func() any {
		t := reflect.ArrayOf(0, T([2]int{}))
		return T(reflect.Zero(t).Interface()) == t
	})
	run("32 ArrayOf round trip by New", func() any {
		t := reflect.ArrayOf(0, T([2]int{}))
		return reflect.New(t).Elem().Type() == t
	})
	run("33 field type round trip", func() any {
		t := T(holder{}).Field(0).Type
		return T(reflect.Zero(t).Interface()) == t
	})
	run("34 field type == other field type by value", func() any {
		v := reflect.ValueOf(holder{})
		return T(v.Field(0).Interface()) == T(v.Field(1).Interface())
	})
	run("35 field value type name by Interface", func() any { return T(reflect.ValueOf(holder{}).Field(0).Interface()).String() })
	run("36 field addr type", func() any { return reflect.ValueOf(&holder{}).Elem().Field(0).Addr().Type().String() })
	run("37 [0][2]int assert message", func() any { return any(a02).(int) })
	run("38 [2]T zero assert message", func() any { return gz[[3]int]().(int) })
	run("39 ArrayOf(2, [0][2]int by value) name", func() any { return reflect.ArrayOf(2, T(a02)).String() })
	run("40 SliceOf, PointerTo by value", func() any { return reflect.SliceOf(T(a02)).String() + " " + reflect.PointerTo(T(a03)).String() })
	run("41 MapOf key [0][2]int and [0][3]int", func() any {
		return reflect.MapOf(T(a02), T(0)) == reflect.MapOf(T(a03), T(0))
	})
	run("42 MakeMap keyed by both", func() any {
		m := reflect.MakeMap(reflect.MapOf(T(a02), T(0)))
		m.SetMapIndex(reflect.ValueOf(a02), reflect.ValueOf(1))
		m.SetMapIndex(reflect.ValueOf(a03), reflect.ValueOf(2))
		return m.Len()
	})
	run("43 Convert [0][2]int to [0][3]int", func() any { return reflect.ValueOf(a02).Convert(T(a03)).Type().String() })
	run("44 [3][0]int name and Len", func() any {
		return fmt.Sprint(T([3][0]int{}).String(), T([3][0]int{}).Len(), T([3][0]int{}).Elem().Len())
	})
}
