package main

import (
	"fmt"
	"runtime"
	"unsafe"

	spl "go/namedunsafeptr"
)

// lazyNode mirrors protobuf's opaque-API message: a pointer field read and initialized through atomic helpers
// that take another package's defined type over unsafe.Pointer, spelled through an alias (protoimpl.Pointer).
type lazyNode struct {
	n      int
	nested *lazyNode
}

type pointer = spl.Ptr

// getNested is the generated getter's shape: the ADDRESS OF A POINTER FIELD and the address of a pointer local.
func (x *lazyNode) getNested() *lazyNode {
	var rv *lazyNode
	spl.LoadPtr(pointer(&x.nested), pointer(&rv))
	return rv
}

// getNestedAcrossGC holds the minted Pointer across a collection before loading through it: the Pointer keeps
// the box it was minted from alive (P3's seat read, NIT1).
func (x *lazyNode) getNestedAcrossGC() *lazyNode {
	var rv *lazyNode
	field := pointer(&x.nested)
	runtime.GC()
	spl.LoadPtr(field, pointer(&rv))
	return rv
}

func (x *lazyNode) initNested(v *lazyNode) *lazyNode {
	spl.InitPtr(pointer(&x.nested), pointer(&v))
	return v
}

func ptrFieldArm() {
	x := &lazyNode{n: 1, nested: &lazyNode{n: 2}}
	got := x.getNested()
	fmt.Println("ptrfield load", got.n, got == x.nested)

	// Initialize: an empty field takes the candidate, and a set field wins over a later one.
	y := &lazyNode{n: 3}
	c, d := &lazyNode{n: 4}, &lazyNode{n: 5}
	w := y.initNested(c)
	fmt.Println("ptrfield init empty", y.nested == c, w == c)
	w = y.initNested(d)
	fmt.Println("ptrfield init set", y.nested == c, w == c, w.n)
	runtime.GC()
	r := y.getNestedAcrossGC()
	fmt.Println("ptrfield after GC", r == c, r.n)

	// The other pointees the conversion accepts: an unsafe.Pointer, a uintptr and the defined type itself.
	var up unsafe.Pointer
	*(*unsafe.Pointer)(unsafe.Pointer(spl.Ptr(&up))) = unsafe.Pointer(d)
	u := uintptr(42)
	*(*uintptr)(unsafe.Pointer(spl.Ptr(&u))) = 43
	var q spl.Ptr
	*(*spl.Ptr)(unsafe.Pointer(spl.Ptr(&q))) = spl.Ptr(c)
	fmt.Println("ptrfield pointees", (*lazyNode)(up).n, u, (*lazyNode)(q).n)
}
