package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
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

// getNestedAcrossGC holds the minted Pointer across allocation churn and a collection before loading through it
// (P3's seat read, NIT1). The loaded value cannot show a lost referent: a mint that keeps no box still reads the
// bytes its storage left behind. The liveness arms below count finalizers instead (G's NOTE).
func (x *lazyNode) getNestedAcrossGC() *lazyNode {
	var rv *lazyNode
	field := pointer(&x.nested)
	churn()
	spl.LoadPtr(field, pointer(&rv))
	return rv
}

func (x *lazyNode) initNested(v *lazyNode) *lazyNode {
	spl.InitPtr(pointer(&x.nested), pointer(&v))
	return v
}

// finalized counts the finalizers that ran on referents a minted pointer still reaches. Go never runs one while
// the pointer is live, so the count stays 0. A mint that keeps no box lets the referent be collected, and the
// finalizer then runs.
var finalized atomic.Int32

// mintNestedField returns the only reference to a fresh node: a Pointer to its nested field.
func mintNestedField(v *lazyNode) pointer {
	x := &lazyNode{n: 6}
	x.initNested(v)
	runtime.SetFinalizer(x, func(*lazyNode) { finalized.Add(1) })
	return pointer(&x.nested)
}

// mintWatched returns the only reference to a fresh cell, as fromNew does, with a finalizer on the cell.
func mintWatched(n int) stringptr {
	c := &cell{n: n}
	runtime.SetFinalizer(c, func(*cell) { finalized.Add(1) })
	return stringptr(c)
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

	// Liveness: each Pointer below is the only reference to what it points at.
	field := mintNestedField(c)
	cells := make([]stringptr, 64)
	for i := range cells {
		cells[i] = mintWatched(i)
	}
	for i := 0; i < 3; i++ {
		churn()
	}
	lost := 0
	for i, p := range cells {
		if (*cell)(p).n != i {
			lost++
		}
	}
	fmt.Println("ptrfield cells", lost, "finalized", finalized.Load())
	var rv *lazyNode
	spl.LoadPtr(field, pointer(&rv))
	fmt.Println("ptrfield only reference", rv == c, "finalized", finalized.Load())
	runtime.KeepAlive(field)
	runtime.KeepAlive(cells)

	// The other pointees the conversion accepts: an unsafe.Pointer, a uintptr and the defined type itself.
	var up unsafe.Pointer
	*(*unsafe.Pointer)(unsafe.Pointer(spl.Ptr(&up))) = unsafe.Pointer(d)
	u := uintptr(42)
	*(*uintptr)(unsafe.Pointer(spl.Ptr(&u))) = 43
	var q spl.Ptr
	*(*spl.Ptr)(unsafe.Pointer(spl.Ptr(&q))) = spl.Ptr(c)
	fmt.Println("ptrfield pointees", (*lazyNode)(up).n, u, (*lazyNode)(q).n)
}
