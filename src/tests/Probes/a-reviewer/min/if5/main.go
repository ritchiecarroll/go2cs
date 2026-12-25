// Stores to an interface header's words from the places a statement can stand: an if's and a switch's first clause, a
// view reached through a kept unsafe.Pointer, a view kept in a struct, a returned view; and the same two-pointer struct
// used as an ordinary struct in the same package.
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
type wrap struct {
	e    *eface
	name string
}

func typeWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).rtype }
func viewOf(i *any) *eface          { return (*eface)(unsafe.Pointer(i)) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

var ptType = typeWord((*pt)(nil))

func main() {
	q := &pt{1, 2}
	try("01", func() {
		var i any
		e := (*eface)(unsafe.Pointer(&i))
		if e.rtype = ptType; e.rtype != nil {
			e.data = unsafe.Pointer(q)
		}
		fmt.Println("01 a store in an if's first clause", i.(*pt) == q)
	})
	try("02", func() {
		var i any
		e := (*eface)(unsafe.Pointer(&i))
		switch e.data = unsafe.Pointer(q); {
		case e.data != nil:
			e.rtype = ptType
		}
		fmt.Println("02 a store in a switch's first clause", i.(*pt) == q)
	})
	try("03", func() {
		var i any
		p := unsafe.Pointer(&i)
		e := (*eface)(p)
		e.rtype = ptType
		e.data = unsafe.Pointer(q)
		fmt.Println("03 the view through a kept unsafe.Pointer", i.(*pt) == q)
	})
	try("04", func() {
		var i any
		w := wrap{e: (*eface)(unsafe.Pointer(&i)), name: "w"}
		w.e.rtype = ptType
		w.e.data = unsafe.Pointer(q)
		ws := []*wrap{&w}
		ws[0].e.data = unsafe.Pointer(q)
		fmt.Println("04 the view kept in a struct", i.(*pt) == q, w.name)
	})
	try("05", func() {
		var i any
		viewOf(&i).rtype = ptType
		viewOf(&i).data = unsafe.Pointer(q)
		e := viewOf(&i)
		fmt.Println("05 a returned view", i.(*pt) == q, e.rtype == ptType, e.data == unsafe.Pointer(q))
	})
	try("06", func() {
		a, b := 1, 2
		n := &eface{}
		n.rtype = unsafe.Pointer(&a)
		n.data = unsafe.Pointer(&b)
		var v eface
		v.rtype = unsafe.Pointer(&b)
		v.data = n.rtype
		list := []eface{{}, {}}
		list[1].data = unsafe.Pointer(&a)
		fmt.Println("06 the same struct as an ordinary struct", *(*int)(n.rtype), *(*int)(n.data), *(*int)(v.rtype), v.data == unsafe.Pointer(&a), *(*int)(list[1].data), list[0].data == nil)
	})
	try("07", func() {
		var i any
		e := (*eface)(unsafe.Pointer(&i))
		for k := 0; k < 3; k++ {
			e.rtype = ptType
			e.data = unsafe.Pointer(&pt{k, k})
			if i.(*pt).x != k {
				fmt.Println("07 wrong at", k)
			}
			e.rtype, e.data = nil, nil
			if i != nil {
				fmt.Println("07 not nil at", k)
			}
		}
		func() {
			defer func() { e.data = unsafe.Pointer(q) }()
			e.rtype = ptType
		}()
		fmt.Println("07 stores in a loop and in a defer", i.(*pt) == q)
	})
	try("08", func() {
		var i any = q
		e := *(*eface)(unsafe.Pointer(&i))
		e.data = nil
		c := (*eface)(unsafe.Pointer(&i))
		copied := *c
		copied.rtype = nil
		fmt.Println("08 a copy of the header is a copy", i.(*pt) == q, e.rtype == ptType, copied.data == unsafe.Pointer(q))
	})
}
