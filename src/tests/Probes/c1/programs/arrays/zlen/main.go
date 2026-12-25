package main

import (
	"fmt"
	"reflect"
)

type Z [0]int
type N [2]int

func try(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "PANIC", e)
		}
	}()
	fmt.Println(n, f())
}

type S struct {
	A [0]Z
	B [0]N
	C [0][0]int
	D [0][2]int
	E [2]Z
}

func gen[T any](name string) {
	z := struct{ in [0]T }{}
	var v [0]T
	try(name+" field", func() any { return reflect.TypeOf(z.in).Len() })
	try(name+" var", func() any { return reflect.TypeOf(v).Len() })
	try(name+" elem", func() any { return reflect.TypeOf(v).String() })
}

func main() {
	var s S
	try("A", func() any { return fmt.Sprint(reflect.TypeOf(s.A), reflect.TypeOf(s.A).Len()) })
	try("B", func() any { return fmt.Sprint(reflect.TypeOf(s.B), reflect.TypeOf(s.B).Len()) })
	try("C", func() any { return fmt.Sprint(reflect.TypeOf(s.C), reflect.TypeOf(s.C).Len()) })
	try("D", func() any { return fmt.Sprint(reflect.TypeOf(s.D), reflect.TypeOf(s.D).Len()) })
	try("E", func() any { return fmt.Sprint(reflect.TypeOf(s.E), reflect.TypeOf(s.E).Len()) })
	try("lit", func() any { return reflect.TypeOf([0]Z{}).Len() })
	try("litN", func() any { return reflect.TypeOf([0]N{}).Len() })
	fmt.Printf("%T %T %v %+v\n", s.A, s.B, s.A, s)
	gen[int]("int")
	gen[Z]("Z")
	gen[N]("N")
	gen[string]("string")
	gen[[0]int]("[0]int")
}
