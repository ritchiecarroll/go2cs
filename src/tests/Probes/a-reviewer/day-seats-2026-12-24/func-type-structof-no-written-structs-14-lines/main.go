// The smallest program for one thing: reflect.StructOf with a func field over an array of two, and another over an
// array of three. A func read back from the second struct's field must still be a func over three.
// ORDER=three makes the struct over three first.
package main

import (
	"fmt"
	"os"
	"reflect"
)

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

// kind: the case over three stands first.
func kind(x any) string {
	switch f := x.(type) {
	case func([3]int) int:
		return fmt.Sprint("three=", f([3]int{1, 2, 3}))
	case func([2]int) int:
		return fmt.Sprint("two=", f([2]int{1, 2}))
	case func(chan<- int) int:
		return "send"
	case func(<-chan int) int:
		return "recv"
	}
	return fmt.Sprintf("other %T", x)
}

// kindTwoFirst: the case over two stands first.
func kindTwoFirst(x any) string {
	switch f := x.(type) {
	case func([2]int) int:
		return fmt.Sprint("two=", f([2]int{1, 2}))
	case func([3]int) int:
		return fmt.Sprint("three=", f([3]int{1, 2, 3}))
	case func(<-chan int) int:
		return "recv"
	case func(chan<- int) int:
		return "send"
	}
	return fmt.Sprintf("other %T", x)
}

func toAny[T any](x T) any { return x }

func both(x any) string { return fmt.Sprintf("%s / %s / %T", kind(x), kindTwoFirst(x), x) }

func field(t reflect.Type) reflect.Type {
	return reflect.StructOf([]reflect.StructField{{Name: "F", Type: t}})
}

func main() {
	two := func(a [2]int) int { return a[0] + a[1] }
	three := func(a [3]int) int { return a[0] + a[1] + a[2] }
	recv := func(c <-chan int) int { return 1 }
	send := func(c chan<- int) int { return 2 }
	t2, t3 := reflect.TypeOf(two), reflect.TypeOf(three)

	show("1 before: the two values, here and through a generic function", func() string {
		return both(two) + " | " + both(three) + " | " + both(toAny(two)) + " | " + both(toAny(three))
	})
	var s2, s3 reflect.Type
	show("2 the two made structs", func() string {
		if os.Getenv("ORDER") == "three" {
			s3 = field(t3)
			s2 = field(t2)
		} else {
			s2 = field(t2)
			s3 = field(t3)
		}
		return fmt.Sprint(s2, " | ", s3, " | one type ", s2 == s3, " | fields ", s2.Field(0).Type == t2, " ", s3.Field(0).Type == t3)
	})
	var x2, x3 any
	show("3 a func over three read back from the struct over three", func() string {
		v := reflect.New(s3).Elem()
		v.Field(0).Set(reflect.ValueOf(three))
		x3 = v.Field(0).Interface()
		_, is3 := x3.(func([3]int) int)
		_, is2 := x3.(func([2]int) int)
		return fmt.Sprintf("%T | asserts as three %v, as two %v | by reflect %v, in %v", x3, is3, is2, reflect.TypeOf(x3), reflect.TypeOf(x3).In(0).Len())
	})
	show("4 the same, through the switches", func() string { return both(x3) })
	show("5 a func over two read back from the struct over two", func() string {
		v := reflect.New(s2).Elem()
		v.Field(0).Set(reflect.ValueOf(two))
		x2 = v.Field(0).Interface()
		_, is3 := x2.(func([3]int) int)
		_, is2 := x2.(func([2]int) int)
		return fmt.Sprintf("%T | asserts as three %v, as two %v | by reflect %v, in %v", x2, is3, is2, reflect.TypeOf(x2), reflect.TypeOf(x2).In(0).Len())
	})
	show("6 the same, through the switches", func() string { return both(x2) })
	show("7 after: the program's own three, here", func() string { return both(three) })
	show("8 after: the program's own three, through a generic function", func() string { return both(toAny(three)) })
	show("9 after: the program's own two, here", func() string { return both(two) })
	show("10 after: the program's own two, through a generic function", func() string { return both(toAny(two)) })
	show("11 the whole struct value read by fmt and by reflect", func() string {
		v := reflect.New(s3).Elem()
		v.Field(0).Set(reflect.ValueOf(three))
		return fmt.Sprintf("%T | %v", v.Interface(), reflect.TypeOf(v.Interface()).Field(0).Type)
	})
	show("12 one-way channels: a send func read back from its made struct", func() string {
		sr, ss := field(reflect.TypeOf(recv)), field(reflect.TypeOf(send))
		v := reflect.New(ss).Elem()
		v.Field(0).Set(reflect.ValueOf(send))
		x := v.Field(0).Interface()
		return fmt.Sprintf("%v | %v | one type %v | %s", sr, ss, sr == ss, both(x)) + " | own after: " + both(send) + " " + both(toAny(send))
	})
	show("13 ArrayOf over the func type", func() string {
		a2, a3 := reflect.ArrayOf(2, t2), reflect.ArrayOf(2, t3)
		v := reflect.New(a3).Elem()
		v.Index(0).Set(reflect.ValueOf(three))
		return fmt.Sprint(a2, " | ", a3, " | elems ", a2.Elem() == t2, " ", a3.Elem() == t3, " | written ", a2 == reflect.TypeOf([2]func([2]int) int{}), " ", a3 == reflect.TypeOf([2]func([3]int) int{}), " | one type ", a2 == a3, " | ") + both(v.Index(0).Interface())
	})
	show("14 SliceOf and MapOf over the func type, the value read back", func() string {
		sv := reflect.MakeSlice(reflect.SliceOf(t2), 1, 1)
		_ = sv
		s := reflect.MakeSlice(reflect.SliceOf(t3), 1, 1)
		s.Index(0).Set(reflect.ValueOf(three))
		_ = reflect.MapOf(reflect.TypeOf(""), t2)
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(""), t3))
		m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(three))
		return both(s.Index(0).Interface()) + " | " + both(m.MapIndex(reflect.ValueOf("k")).Interface())
	})
}
