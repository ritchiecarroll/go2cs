// Stores to an interface header's words in statements whose operands have an order: a call that returns both words, a
// call on the right that reads the interface, the interface read or assigned in the same statement.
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

func typeWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).rtype }

var ptType = typeWord((*pt)(nil))
var trace []string

func words(q *pt) (unsafe.Pointer, unsafe.Pointer) {
	trace = append(trace, "words")
	return ptType, unsafe.Pointer(q)
}
func seen(i *any, d unsafe.Pointer) unsafe.Pointer {
	trace = append(trace, fmt.Sprint("seen nil=", *i == nil))
	return d
}
func view(i *any) *eface {
	trace = append(trace, "view")
	return (*eface)(unsafe.Pointer(i))
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	q, r := &pt{1, 2}, &pt{3, 4}
	try("01", func() {
		var i any
		e := (*eface)(unsafe.Pointer(&i))
		e.rtype, e.data = words(q)
		fmt.Println("01 both words from one call", i.(*pt) == q)
	})
	try("02", func() {
		var i any
		e := (*eface)(unsafe.Pointer(&i))
		e.rtype = ptType
		e.data = seen(&i, unsafe.Pointer(q))
		p, ok := i.(*pt)
		fmt.Println("02 the right side reads the interface", ok, p == q, trace)
		trace = nil
	})
	try("03", func() {
		var i any = q
		e := (*eface)(unsafe.Pointer(&i))
		var old any
		e.data, old = unsafe.Pointer(r), i
		fmt.Println("03 the interface read in the same statement", old.(*pt) == q, i.(*pt) == r)
	})
	try("04", func() {
		var i any
		var other any = "s"
		e := (*eface)(unsafe.Pointer(&i))
		i, e.data = other, nil
		fmt.Println("04 the interface assigned in the same statement", i == nil, e.rtype == typeWord(""))
		e.rtype, i = nil, other
		fmt.Println("04 the other way round", i)
	})
	try("05", func() {
		var i any
		view(&i).rtype, view(&i).data = words(q)
		fmt.Println("05 two views and a call", i.(*pt) == q, trace)
		trace = nil
	})
	try("06", func() {
		is := make([]any, 2)
		k := 0
		next := func() int { k++; return k - 1 }
		e0, e1 := (*eface)(unsafe.Pointer(&is[0])), (*eface)(unsafe.Pointer(&is[1]))
		es := []*eface{e0, e1}
		es[next()].rtype, es[next()].rtype = ptType, ptType
		es[0].data, es[1].data = unsafe.Pointer(q), unsafe.Pointer(r)
		fmt.Println("06 two headers in one statement", is[0].(*pt) == q, is[1].(*pt) == r, k)
	})
	try("07", func() {
		var i, j any = q, r
		ei, ej := (*eface)(unsafe.Pointer(&i)), (*eface)(unsafe.Pointer(&j))
		ei.data, ej.data = ej.data, ei.data
		*ei, *ej = *ej, *ei
		ei.data, ej.data = ej.data, ei.data
		fmt.Println("07 swaps", i.(*pt) == r, j.(*pt) == q)
	})
}
