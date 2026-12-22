package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// Two pointee types that only reflect brings together: no conversion in this program names the pair, so a Native AOT
// program has no code made for it. Each line reads and writes one variable through both pointers, as Go does.

type count int

type point struct{ X, Y int }

type vector struct{ A, B int }

type pair struct {
	Name string
	N    int
}

type label struct {
	Text  string
	Count int
}

type intPtr *int

type slot struct {
	N int
	T intPtr
	U wrapped
}

type wrapped unsafe.Pointer

func newAt(zero any, p unsafe.Pointer) reflect.Value {
	return reflect.NewAt(reflect.TypeOf(zero), p).Elem()
}

func runTimePairs() {
	n, m := 7, 8

	c := newAt(count(0), unsafe.Pointer(&n))
	fmt.Println("count over an int:", c.Int(), c.Type())
	c.SetInt(70)
	fmt.Println("written:", n)

	f := 1.5
	bits := newAt(uint64(0), unsafe.Pointer(&f))
	bits.SetUint(bits.Uint() + 1<<52)
	fmt.Println("bits of a float64:", f)

	p := point{1, 2}
	v := newAt(vector{}, unsafe.Pointer(&p))
	v.Field(1).SetInt(20)
	fmt.Println("vector over a point:", v.Interface(), p)

	q := pair{"a", 1}
	l := newAt(label{}, unsafe.Pointer(&q))
	l.Field(0).SetString("b")
	fmt.Println("label over a pair:", l.Interface(), q)

	s := []int{1, 2, 3}
	newAt(count(0), unsafe.Pointer(&s[1])).SetInt(22)
	fmt.Println("count over an element:", s)

	raw := unsafe.Pointer(&n)
	w := newAt(wrapped(nil), unsafe.Pointer(&raw))
	fmt.Println("a defined unsafe.Pointer over a plain one:", *(*int)(w.UnsafePointer()))
	w.SetPointer(unsafe.Pointer(&m))
	fmt.Println("written:", *(*int)(raw))

	h := slot{T: &n}
	inside := (**int)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.T)))
	fmt.Println("a defined pointer in a field:", **inside)
	*inside = &m
	fmt.Println("written:", *h.T)

	k := reflect.ValueOf(&n).Convert(reflect.TypeOf((*count)(nil)))
	k.Elem().SetInt(71)
	fmt.Println("converted:", n, k.Type(), k.UnsafePointer() == unsafe.Pointer(&n))

	r := reflect.ValueOf(&vector{3, 4}).Convert(reflect.TypeOf((*named)(nil)))
	r.Elem().Field(0).SetInt(30)
	fmt.Println("converted struct pointer:", r.Elem().Interface(), r.Type())

	d := reflect.ValueOf(&n).Convert(reflect.TypeOf(intPtr(nil)))
	fmt.Println("converted to a defined pointer:", d.Type(), d.Elem().Int())
}

type named vector
