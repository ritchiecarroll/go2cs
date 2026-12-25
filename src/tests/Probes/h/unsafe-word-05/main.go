package main

import (
	"fmt"
	"unsafe"
	"weak"
)

type T struct {
	n int
	s string
}

// The view go-deadlock takes of an interface: a local type, a blank first field.
func blankLocal(i interface{}) *byte {
	type eface struct {
		_    uintptr
		data unsafe.Pointer
	}
	return (*byte)((*eface)(unsafe.Pointer(&i)).data)
}

func namedLocal(i interface{}) *byte {
	type eface struct {
		typ  uintptr
		data unsafe.Pointer
	}
	return (*byte)((*eface)(unsafe.Pointer(&i)).data)
}

type blankFace struct {
	_    uintptr
	data unsafe.Pointer
}

func blankPackage(i interface{}) *byte { return (*byte)((*blankFace)(unsafe.Pointer(&i)).data) }

type ptrFace struct {
	typ, data unsafe.Pointer
}

func twoPointers(i interface{}) *byte { return (*byte)((*ptrFace)(unsafe.Pointer(&i)).data) }

func try(name string, f func(interface{}) *byte) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic %.90v\n", name, r)
		}
	}()
	a, b := &T{n: 1}, &T{n: 2}
	fmt.Println(name, "same:", f(a) == f(a), "other:", f(a) == f(b), "is a:", unsafe.Pointer(f(a)) == unsafe.Pointer(a))
	wa, wa2, wb := weak.Make(f(a)), weak.Make(f(a)), weak.Make(f(b))
	fmt.Println(name, "weak same:", wa == wa2, "weak other:", wa == wb, "live:", wa.Value() != nil)
	m := map[weak.Pointer[byte]]int{wa: 1}
	m[wa2]++
	fmt.Println(name, "map:", len(m), m[wa])
	fmt.Println(a.n + b.n)
}

func main() {
	try("blankLocal", blankLocal)
	try("namedLocal", namedLocal)
	try("blankPackage", blankPackage)
	try("twoPointers", twoPointers)
}
