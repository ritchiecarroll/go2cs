// A package that never writes (*eface)(unsafe.Pointer(&i)) with i an interface: its views come through a pointer to
// the interface or a kept unsafe.Pointer.
package main

import (
	"fmt"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}
type pt struct{ x, y int }

func viewOf(i *any) *eface { return (*eface)(unsafe.Pointer(i)) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	q := &pt{1, 2}
	var src any = q
	var t, d unsafe.Pointer
	try("01", func() {
		t, d = viewOf(&src).rtype, viewOf(&src).data
		fmt.Println("01 read through a pointer to the interface", d == unsafe.Pointer(q), t != nil, (*pt)(d).y)
	})
	try("02", func() {
		var i any
		e := viewOf(&i)
		e.rtype = t
		e.data = d
		fmt.Println("02 stored a word at a time", i != nil)
		fmt.Println("02 the value", i.(*pt) == q)
	})
	try("03", func() {
		var j any
		p := unsafe.Pointer(&j)
		e := (*eface)(p)
		e.rtype = t
		e.data = d
		fmt.Println("03 through a kept unsafe.Pointer", j != nil)
		fmt.Println("03 the value", j.(*pt) == q)
	})
	try("04", func() {
		var k any
		*viewOf(&k) = *viewOf(&src)
		fmt.Println("04 stored whole", k != nil)
		fmt.Println("04 the value", k.(*pt) == q)
	})
}
