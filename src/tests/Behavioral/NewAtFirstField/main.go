package main

// reflect.NewAt over a pointer to a struct's FIRST field, read as the struct, answers the struct itself, as in Go: the
// field and the struct start at one address, and NewAt's type says how to read what is there. Each line takes
// `unsafe.Pointer(&s.f)` (or an interface header's Data word over &s.f) and reads it through NewAt as the struct, or as
// an enclosing struct whose first-field chain reaches it, or as a struct of the same fields. No pointer to the struct
// itself is taken first. A first field read as another type of its own size is still that field, viewed. A struct
// holding a string is numbered by an order token rather than an address, and its first field reads the same way.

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

type vec struct {
	X int
	Y int
}

type ovec struct {
	V vec
	W int
}

type named struct {
	Name string
	N    int
}

type label struct {
	Text  string
	Count int
}

type message struct {
	ID   *int
	Tags []string
	Next *label
}

type holder struct {
	Name string
	Msg  message
	Tail []int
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
	n := named{Name: "go", N: 5}
	pt, ot, st, nt := reflect.TypeOf(p), reflect.TypeOf(o), reflect.TypeOf(s), reflect.TypeOf(n)
	vt, ovt, lt := reflect.TypeOf(vec{}), reflect.TypeOf(ovec{}), reflect.TypeOf(label{})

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
	try("first field as a struct of the same fields", func() string {
		v := reflect.NewAt(vt, unsafe.Pointer(&p.A)).Elem()
		v.Field(1).SetInt(4)
		return fmt.Sprint(v.Interface(), " ", p)
	})
	try("nested first field as an outer of the same fields", func() string {
		v := reflect.NewAt(ovt, unsafe.Pointer(&o.In.A)).Elem()
		v.Field(1).SetInt(7)
		return fmt.Sprint(v.Interface(), " ", o)
	})
	try("string first field as its struct", func() string {
		v := reflect.NewAt(nt, unsafe.Pointer(&n.Name))
		return fmt.Sprint(v.Elem().Interface(), " ", v.Interface().(*named) == &n)
	})
	try("string first field as a struct of the same fields", func() string {
		v := reflect.NewAt(lt, unsafe.Pointer(&n.Name)).Elem()
		v.Field(1).SetInt(6)
		return fmt.Sprint(v.Interface(), " ", n)
	})

	// A message held by value: its fields found by offset from the pointer to IT, where no pointer to the holder was
	// ever a number (protobuf's reflection over a message embedded in a struct).
	id := 7
	h := &holder{Name: "h", Msg: message{ID: &id, Tags: []string{"a", "b"}, Next: &label{Text: "t", Count: 1}}}
	try("fields of a struct held by value", func() string {
		mt, base := reflect.TypeOf(h.Msg), unsafe.Pointer(&h.Msg)
		out := ""
		for i := 0; i < mt.NumField(); i++ {
			f := mt.Field(i)
			v := reflect.NewAt(f.Type, unsafe.Pointer(uintptr(base)+f.Offset)).Elem()
			out += fmt.Sprint(f.Name, " ", v.IsNil(), " ")
			if f.Name == "Tags" {
				v.Set(reflect.Append(v, reflect.ValueOf("c")))
			}
		}
		return out + fmt.Sprint(h.Msg.Tags)
	})
}
