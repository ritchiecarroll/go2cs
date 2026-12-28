package main

import (
	"fmt"
	"unsafe"
)

type opaqueHeader struct {
	typ *struct{}
	ptr unsafe.Pointer
}

type faceWords struct{ typ, ptr unsafe.Pointer }

type speaker interface{ Speak() string }

type dog struct {
	name string
	age  int
}

func (d *dog) Speak() string { return d.name }

type cat string

func (c cat) Speak() string { return string(c) }

type holder struct {
	a int
	e opaqueHeader
}

func (h *holder) value() any { return *(*any)(unsafe.Pointer(&h.e)) }

type pair[T any] struct {
	typ *T
	ptr unsafe.Pointer
}

func gen[T any](v any) any {
	q := *(*pair[T])(unsafe.Pointer(&v))
	return *(*any)(unsafe.Pointer(&q))
}

var table = map[*struct{}]string{}

func forms() {
	d := &dog{"rex", 3}
	var v any = d
	t := (*opaqueHeader)(unsafe.Pointer(&v)).typ
	try("speaker", func() {
		var s speaker = d
		w := *(*faceWords)(unsafe.Pointer(&s))
		w.ptr = unsafe.Pointer(&dog{"max", 1})
		r := *(*speaker)(unsafe.Pointer(&w))
		fmt.Println(r.Speak())
		var c speaker = cat("tom")
		*(*speaker)(unsafe.Pointer(&w)) = c
		fmt.Println((*(*speaker)(unsafe.Pointer(&w))).Speak())
	})
	try("new", func() {
		h := new(opaqueHeader)
		h.typ, h.ptr = t, unsafe.Pointer(d)
		fmt.Println((*(*any)(unsafe.Pointer(h))).(*dog) == d)
	})
	try("holder", func() {
		h := &holder{1, opaqueHeader{t, unsafe.Pointer(d)}}
		fmt.Println(h.value().(*dog) == d)
		h.e.ptr = unsafe.Pointer(&dog{"b", 2})
		fmt.Println(h.value().(*dog).name)
	})
	try("slice", func() {
		hs := []opaqueHeader{{t, unsafe.Pointer(d)}, {}}
		vs := *(*any)(unsafe.Pointer(&hs[0]))
		fmt.Println(vs == v, *(*any)(unsafe.Pointer(&hs[1])))
	})
	try("generic", func() { fmt.Println(gen[int](7), gen[byte]("x"), gen[int](d).(*dog) == d) })
	try("table", func() { table[t] = "dog"; fmt.Println(table[(*opaqueHeader)(unsafe.Pointer(&v)).typ]) })
	try("switch", func() {
		h := opaqueHeader{t, unsafe.Pointer(d)}
		switch x := (*(*any)(unsafe.Pointer(&h))).(type) {
		case speaker:
			fmt.Println("speaker", x.Speak())
		default:
			fmt.Println("other")
		}
	})
	try("copyvalue", func() {
		n := 5
		var a any = n
		h := *(*opaqueHeader)(unsafe.Pointer(&a))
		h.ptr = unsafe.Pointer(&n)
		b := *(*any)(unsafe.Pointer(&h))
		n = 6
		c := *(*any)(unsafe.Pointer(&h))
		fmt.Println(c, b != nil)
	})
	try("sliceelem", func() {
		vs := []any{1, d, "s"}
		p := unsafe.Pointer(&vs[0])
		q := *(*any)(unsafe.Add(p, 16))
		fmt.Println(q == v)
	})
}
