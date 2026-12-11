package main

// reflect.NewAt over a pointer into storage of ANOTHER type reads and writes that storage, as in Go: the pointer
// names the variable it was taken from, and NewAt's type says how to read it. Each line takes `unsafe.Pointer(&x)`
// (or an interface header's Data word over &x) of one type and reads it through NewAt as another type with the same
// representation: a named int over an int, float64 bits as uint64, the low half of an int64 as int32, and a struct
// as another struct with the same fields (one holding a string). Every write lands in the original variable.

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj any) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func dataOf(obj any) unsafe.Pointer {
	return unpackEFace(obj).data
}

type myInt int

type point struct {
	A int
	B int
}

type vec struct {
	X int
	Y int
}

type named struct {
	Name string
	N    int
}

type label struct {
	Text  string
	Count int
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	x := 42
	f := 1.5
	w := int64(0x100000002)
	p := point{A: 3, B: 4}
	s := named{Name: "go", N: 5}

	try("int read as myInt", func() string {
		v := reflect.NewAt(reflect.TypeOf(myInt(0)), unsafe.Pointer(&x)).Elem()
		return fmt.Sprintf("%v %v", v.Interface(), v.Type())
	})
	try("int written as myInt", func() string {
		reflect.NewAt(reflect.TypeOf(myInt(0)), unsafe.Pointer(&x)).Elem().SetInt(7)
		return fmt.Sprint(x)
	})
	try("float64 bits as uint64", func() string {
		return fmt.Sprintf("%#x", reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(&f)).Elem().Uint())
	})
	// The low half of an int64 is its first four bytes on every target go2cs ships (all little-endian).
	try("int64 low half as int32", func() string {
		return fmt.Sprint(reflect.NewAt(reflect.TypeOf(int32(0)), unsafe.Pointer(&w)).Elem().Int())
	})
	try("struct read as a struct of the same fields", func() string {
		v := reflect.NewAt(reflect.TypeOf(vec{}), unsafe.Pointer(&p)).Elem()
		return fmt.Sprint(v.Field(0).Int(), v.Field(1).Int(), v.Type())
	})
	try("struct written as a struct of the same fields", func() string {
		reflect.NewAt(reflect.TypeOf(vec{}), unsafe.Pointer(&p)).Elem().Field(1).SetInt(9)
		return fmt.Sprint(p.A, p.B)
	})
	try("string-holding struct as a struct of the same fields", func() string {
		v := reflect.NewAt(reflect.TypeOf(label{}), unsafe.Pointer(&s)).Elem()
		v.Field(1).SetInt(6)
		return fmt.Sprint(v.Field(0).String(), v.Field(1).Int(), s.N)
	})
	try("int via a Data word read as myInt", func() string {
		return fmt.Sprint(reflect.NewAt(reflect.TypeOf(myInt(0)), dataOf(&x)).Elem().Int())
	})
}
