// Review probe: ordinary structs whose shape is a header's, reached through their first field.
package main

import (
	"fmt"
	"unsafe"
)

type Inner struct {
	S string
	K int
}

type Named struct {
	Name string
	Age  uint
}

type Three struct {
	Title string
	A, B  int
}

type Label string

type Tagged struct {
	L Label
	N int
}

type Wrap struct {
	In Inner
}

type Emb struct {
	Inner
}

type Outer struct {
	Head Inner
	Tail int
}

type PtrCount struct {
	P *int32
	N int
}

type NumPair struct {
	Addr uintptr
	N    int
}

type Vec struct {
	Ptr      *int32
	Len, Cap int
}

var global = Inner{"global", 3}

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func setFirst(p unsafe.Pointer, s string) { *(*string)(p) = s }

func getFirst(p unsafe.Pointer) string { return *(*string)(p) }

func main() {
	show("01 read the first field", func() any {
		v := Inner{"hello", 2}
		return *(*string)(unsafe.Pointer(&v))
	})
	show("02 store the first field", func() any {
		v := Inner{"a", 1}
		p := unsafe.Pointer(&v)
		*(*string)(p) = "b"
		return v
	})
	show("03 store, direct form", func() any {
		v := Inner{"a", 1}
		*(*string)(unsafe.Pointer(&v)) = "bcd"
		return v
	})
	show("04 read and store through a helper", func() any {
		v := Inner{"first", 9}
		before := getFirst(unsafe.Pointer(&v))
		setFirst(unsafe.Pointer(&v), "second")
		return fmt.Sprint(before, " ", v, " ", getFirst(unsafe.Pointer(&v)))
	})
	show("05 the pointer follows the field", func() any {
		v := Inner{"one", 1}
		q := (*string)(unsafe.Pointer(&v))
		v.S = "changed"
		first := *q
		*q = "through"
		return fmt.Sprint(first, " ", v)
	})
	show("06 unsigned count", func() any {
		v := Named{"ann", 2}
		p := unsafe.Pointer(&v)
		r := *(*string)(p)
		*(*string)(p) = "bobby"
		return fmt.Sprint(r, " ", v)
	})
	show("07 a string and two ints", func() any {
		v := Three{"title", 1, 2}
		p := unsafe.Pointer(&v)
		r := *(*string)(p)
		*(*string)(p) = "t2"
		return fmt.Sprint(r, " ", v)
	})
	show("08 a defined string", func() any {
		v := Tagged{"lab", 1}
		p := unsafe.Pointer(&v)
		r := *(*Label)(p)
		*(*Label)(p) = "label2"
		s := *(*string)(p)
		*(*string)(p) = "label3"
		return fmt.Sprint(r, " ", s, " ", v)
	})
	show("09 a one-field wrapper", func() any {
		w := Wrap{Inner{"wrapped", 4}}
		p := unsafe.Pointer(&w)
		r := *(*string)(p)
		*(*string)(p) = "w2"
		return fmt.Sprint(r, " ", w)
	})
	show("10 an embedded struct", func() any {
		e := Emb{Inner{"embedded", 5}}
		p := unsafe.Pointer(&e)
		r := *(*string)(p)
		*(*string)(p) = "e2"
		return fmt.Sprint(r, " ", e)
	})
	show("11 the first field of the first field", func() any {
		o := Outer{Inner{"head", 6}, 7}
		p := unsafe.Pointer(&o)
		r := *(*string)(p)
		*(*string)(p) = "h2"
		q := unsafe.Pointer(&o.Head)
		*(*string)(q) = "h3"
		return fmt.Sprint(r, " ", o)
	})
	show("12 an element of a slice", func() any {
		vs := []Inner{{"x", 1}, {"y", 2}, {"z", 3}}
		p := unsafe.Pointer(&vs[1])
		r := *(*string)(p)
		*(*string)(p) = "why"
		return fmt.Sprint(r, " ", vs)
	})
	show("13 an element of an array, by unsafe.Add", func() any {
		vs := [3]Inner{{"x", 1}, {"y", 2}, {"z", 3}}
		p := unsafe.Add(unsafe.Pointer(&vs[0]), 2*unsafe.Sizeof(vs[0]))
		r := *(*string)(p)
		*(*string)(p) = "zed"
		return fmt.Sprint(r, " ", vs)
	})
	show("14 a map value copied out and back", func() any {
		m := map[string]Inner{"k": {"old", 1}}
		v := m["k"]
		*(*string)(unsafe.Pointer(&v)) = "new"
		m["k"] = v
		return m
	})
	show("15 a package variable", func() any {
		p := unsafe.Pointer(&global)
		r := *(*string)(p)
		*(*string)(p) = "g2"
		return fmt.Sprint(r, " ", global)
	})
	show("16 from new", func() any {
		v := new(Inner)
		v.S, v.K = "fresh", 2
		p := unsafe.Pointer(v)
		r := *(*string)(p)
		*(*string)(p) = "f2"
		return fmt.Sprint(r, " ", *v)
	})
	show("17 a pointer and a count, first field as a pointer", func() any {
		x, y := int32(1), int32(2)
		v := PtrCount{&x, 1}
		p := unsafe.Pointer(&v)
		r := **(**int32)(p)
		*(**int32)(p) = &y
		return fmt.Sprint(r, " ", *v.P, " ", v.N)
	})
	show("18 two numbers, first field as a number", func() any {
		v := NumPair{0x1000, 3}
		p := unsafe.Pointer(&v)
		r := *(*uintptr)(p)
		*(*uintptr)(p) = 0x2000
		return fmt.Sprintf("%#x %#x %d", r, v.Addr, v.N)
	})
	show("19 a vector type, first field as a pointer", func() any {
		xs := []int32{4, 5, 6}
		v := Vec{&xs[0], 3, 3}
		p := unsafe.Pointer(&v)
		r := **(**int32)(p)
		*(**int32)(p) = &xs[1]
		return fmt.Sprint(r, " ", *v.Ptr, " ", v.Len, " ", v.Cap)
	})
	show("20 the vector type read as the slice it is", func() any {
		xs := []int32{4, 5, 6}
		v := Vec{&xs[0], 2, 3}
		s := *(*[]int32)(unsafe.Pointer(&v))
		return fmt.Sprint(s, " ", len(s), " ", cap(s))
	})
	show("21 gin's string to bytes", func() any {
		s := "gin tonic"
		b := *(*[]byte)(unsafe.Pointer(&struct {
			string
			Cap int
		}{s, len(s)}))
		return fmt.Sprint(string(b), " ", len(b), " ", cap(b))
	})
	show("22 the same struct type, first field as a string", func() any {
		v := struct {
			string
			Cap int
		}{"plain", 5}
		p := unsafe.Pointer(&v)
		r := *(*string)(p)
		*(*string)(p) = "stored"
		return fmt.Sprint(r, " ", v.string, " ", v.Cap)
	})
	show("23 the address of the field itself", func() any {
		v := Inner{"field", 1}
		p := unsafe.Pointer(&v.S)
		r := *(*string)(p)
		*(*string)(p) = "f2"
		return fmt.Sprint(r, " ", v)
	})
	show("24 two pointers, struct and field", func() any {
		v := Inner{"same", 1}
		a, b := (*string)(unsafe.Pointer(&v)), &v.S
		*a = "one"
		x := *b
		*b = "two"
		return fmt.Sprint(a == b, " ", x, " ", *a, " ", v)
	})
	show("25 the string's own bytes through the first field", func() any {
		v := Inner{"bytes", 3}
		s := *(*string)(unsafe.Pointer(&v))
		return fmt.Sprint(len(s), " ", unsafe.StringData(s) == unsafe.StringData(v.S))
	})
}
