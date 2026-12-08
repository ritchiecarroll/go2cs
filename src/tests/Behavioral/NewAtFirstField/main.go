package main

// reflect.NewAt over a pointer to a struct's FIRST field, read as the struct, answers the struct itself, as in Go: the
// field and the struct start at one address, and NewAt's type says how to read what is there. Each line takes
// `unsafe.Pointer(&s.f)` (or an interface header's Data word over &s.f) and reads it through NewAt as the struct, or as
// an enclosing struct whose first-field chain reaches it. No pointer to the struct itself is taken first. A first field
// read as another type of its own size is still that field, viewed.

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

type point struct {
	A int
	B int
}

type outer struct {
	In point
	Z  int
}

type fpair struct {
	F float64
	G float64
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
	p := point{A: 3, B: 4}
	o := outer{In: point{A: 5, B: 6}, Z: 7}
	s := fpair{F: 1.5, G: 2}
	pt, ot, st := reflect.TypeOf(p), reflect.TypeOf(o), reflect.TypeOf(s)

	try("first field as its struct", func() string {
		return fmt.Sprint(reflect.NewAt(pt, unsafe.Pointer(&p.A)).Elem().Interface())
	})
	try("first field as its struct via Data", func() string {
		return fmt.Sprint(reflect.NewAt(pt, dataOf(&p.A)).Elem().Interface())
	})
	try("first field as its struct is the struct", func() string {
		return fmt.Sprint(reflect.NewAt(pt, unsafe.Pointer(&p.A)).Interface().(*point) == &p)
	})
	try("write through the struct read", func() string {
		reflect.NewAt(pt, unsafe.Pointer(&p.A)).Elem().Field(1).SetInt(9)
		return fmt.Sprint(p)
	})
	try("nested first field as the inner struct", func() string {
		v := reflect.NewAt(pt, unsafe.Pointer(&o.In.A))
		return fmt.Sprint(v.Elem().Interface(), " ", v.Interface().(*point) == &o.In)
	})
	try("nested first field as the outer struct", func() string {
		v := reflect.NewAt(ot, unsafe.Pointer(&o.In.A))
		return fmt.Sprint(v.Elem().Interface(), " ", v.Interface().(*outer) == &o)
	})
	try("inner struct as the outer struct", func() string {
		v := reflect.NewAt(ot, unsafe.Pointer(&o.In))
		v.Elem().Field(1).SetInt(8)
		return fmt.Sprint(o)
	})
	try("float first field as uint64 is the field", func() string {
		return fmt.Sprintf("%#x", reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(&s.F)).Elem().Uint())
	})
	try("float first field as its struct", func() string {
		return fmt.Sprint(reflect.NewAt(st, unsafe.Pointer(&s.F)).Elem().Interface())
	})
}
