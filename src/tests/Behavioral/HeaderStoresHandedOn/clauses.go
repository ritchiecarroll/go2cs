package main

import (
	"fmt"
	"go2cs/HeaderStoresHandedOn/generic"
	"unsafe"
)

// Stores that a range or a select makes to its targets, each a pointer that views a variable of another type.
func clauses() {
	a, b := int32(3), int32(4)
	vs := []*int32{&a, &b}
	x := Enum(1)
	var m msg
	vp := field(&m)

	try := func(name string, f func()) {
		m.e = &x
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(name, "panic", r)
				}
			}()
			f()
		}()
		if m.e == nil {
			fmt.Println(name, "nil", x)
			return
		}
		fmt.Println(name, *m.e, x)
	}

	filled := func(values ...*int32) chan *int32 {
		c := make(chan *int32, len(values))
		for _, value := range values {
			c <- value
		}
		close(c)
		return c
	}

	try("range slice", func() {
		for _, *vp = range vs {
			fmt.Println("in", *m.e)
		}
	})
	try("range map", func() {
		for _, *vp = range map[string]*int32{"k": &b} {
		}
	})
	try("range keys", func() {
		for *vp = range map[*int32]bool{&a: true} {
		}
	})
	try("range channel", func() {
		for *vp = range filled(&a, &b) {
			fmt.Println("in", *m.e)
		}
	})
	try("range function", func() {
		for *vp = range func(yield func(*int32) bool) { _ = yield(&a) && yield(nil) } {
			fmt.Println("in", m.e == nil)
		}
	})
	try("range two", func() {
		for _, *vp = range func(yield func(int, *int32) bool) { yield(1, &a) } {
		}
	})
	try("select", func() {
		select {
		case *vp = <-filled(&b):
			fmt.Println("in", *m.e)
		}
	})
	try("select closed", func() {
		ok := true
		select {
		case *vp, ok = <-filled():
			fmt.Println("in", m.e == nil, ok)
		default:
		}
	})
	try("generic range", func() { generic.Last(vp, vs) })
	try("generic select", func() { fmt.Println(generic.Receive(vp, filled(&a))) })

	s, t := []byte("hello"), []byte("bye")
	for _, *(*sliceHeader)(unsafe.Pointer(&s)) = range []sliceHeader{*(*sliceHeader)(unsafe.Pointer(&t))} {
		fmt.Println(string(s))
	}
	h := (*sliceHeader)(unsafe.Pointer(&s))
	for h.Len = range 3 {
	}
	fmt.Println(string(s))
	for h.Len = range vs {
	}
	fmt.Println(string(s))

	// A field of an interface's header.
	y, z := "y", "z"
	var i any = "old"
	e := viewOf(&i)
	for _, e.data = range []unsafe.Pointer{unsafe.Pointer(&y)} {
		fmt.Println(i)
	}
	c := make(chan unsafe.Pointer, 1)
	c <- unsafe.Pointer(&z)
	select {
	case e.data = <-c:
		fmt.Println(i)
	}

	// Targets that view nothing: an array keeps its storage.
	arr := [2]int{1, 2}
	view := arr[:]
	arrays := make(chan [2]int, 1)
	arrays <- [2]int{3, 4}
	close(arrays)
	for arr = range arrays {
	}
	fmt.Println(arr, view)
	var n int
	for n = range vs {
	}
	fmt.Println(n)
}
