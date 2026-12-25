// The smallest program for one thing. The program writes two unnamed struct types that differ only in the length of
// the array their func field takes, and asks reflect.StructOf for the second one. A func read back from that
// struct's field must still be a func over three, and so must the program's own variable afterwards.
// No type switch here, so that a converter that cannot build a switch over two lengths can still take it.
package main

import (
	"fmt"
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

func kind(x any) string {
	if f, ok := x.(func([3]int) int); ok {
		return fmt.Sprint("three=", f([3]int{1, 2, 3}))
	}
	if f, ok := x.(func([2]int) int); ok {
		return fmt.Sprint("two=", f([2]int{1, 2}))
	}
	return fmt.Sprintf("other %T", x)
}

func toAny[T any](x T) any { return x }

func main() {
	two := func(a [2]int) int { return a[0] + a[1] }
	three := func(a [3]int) int { return a[0] + a[1] + a[2] }
	// longer never looks past the first element, so a call with the wrong length does not stop it.
	quiet := func(a [3]int) int { return len(a)*100 + a[0] }
	w2 := reflect.TypeOf(struct{ F func([2]int) int }{})
	w3 := reflect.TypeOf(struct{ F func([3]int) int }{})
	t3 := reflect.TypeOf(three)

	show("1 the written structs", func() string {
		return fmt.Sprint(w2, " | ", w3, " | one type ", w2 == w3, " | ", w2.Field(0).Type, " | ", w3.Field(0).Type)
	})
	show("2 before: the program's own funcs", func() string {
		return kind(two) + " " + kind(three) + " " + kind(quiet) + " " + kind(toAny(three)) + fmt.Sprintf(" %T %T", three, quiet)
	})
	var s3 reflect.Type
	show("3 StructOf with a func over three", func() string {
		s3 = reflect.StructOf([]reflect.StructField{{Name: "F", Type: t3}})
		return fmt.Sprint(s3, " | it is the written one over three ", s3 == w3, ", over two ", s3 == w2, " | its field is the type ", s3.Field(0).Type == t3, ", ", s3.Field(0).Type)
	})
	show("4 the func over three, read back from it", func() string {
		v := reflect.New(s3).Elem()
		v.Field(0).Set(reflect.ValueOf(three))
		x := v.Field(0).Interface()
		_, is3 := x.(func([3]int) int)
		_, is2 := x.(func([2]int) int)
		return fmt.Sprintf("%T | asserts as three %v, as two %v | %s", x, is3, is2, kind(x))
	})
	show("5 a func that does not look past the first element, read back from it", func() string {
		v := reflect.New(s3).Elem()
		v.Field(0).Set(reflect.ValueOf(quiet))
		x := v.Field(0).Interface()
		return fmt.Sprintf("%T | %s", x, kind(x))
	})
	show("6 after: the program's own three", func() string { return fmt.Sprintf("%T | %s", three, kind(three)) })
	show("7 after: the program's own three, through a generic function", func() string { return kind(toAny(three)) })
	show("8 after: the program's own quiet func", func() string { return fmt.Sprintf("%T | %s", quiet, kind(quiet)) })
	show("9 after: the program's own three by reflect", func() string {
		return fmt.Sprint(reflect.TypeOf(three), " | is the type from before ", reflect.TypeOf(three) == t3, " | in ", reflect.TypeOf(three).In(0).Len())
	})
	show("10 after: the program's own two", func() string { return fmt.Sprintf("%T | %s", two, kind(two)) })
}
