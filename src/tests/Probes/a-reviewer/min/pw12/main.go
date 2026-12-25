// The atomics over a pointer slot read as *unsafe.Pointer: written in the call, held in a variable, and through an
// unsafe.Pointer kept in a struct, over a variable of the pointer's own type and over a field of another pointer type.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type Enum int32
type msg struct {
	e *Enum
	n *int32
}
type pointer struct{ p unsafe.Pointer }

func (p pointer) atomicSet(v unsafe.Pointer) { atomic.StorePointer((*unsafe.Pointer)(p.p), v) }
func (p pointer) atomicGet() unsafe.Pointer  { return atomic.LoadPointer((*unsafe.Pointer)(p.p)) }
func (p pointer) atomicSetIfNil(v unsafe.Pointer) bool {
	return atomic.CompareAndSwapPointer((*unsafe.Pointer)(p.p), nil, v)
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
	a, b, c := int32(1), int32(2), int32(3)
	old := Enum(100)
	try("01 own type, in the call", func() {
		x := &msg{n: &a}
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&x.n)), unsafe.Pointer(&b))
		fmt.Println("01 store", *x.n)
		was := (*int32)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&x.n)), unsafe.Pointer(&c)))
		fmt.Println("01 swap", *was, *x.n)
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&x.n)), unsafe.Pointer(&c), unsafe.Pointer(&a))
		fmt.Println("01 cas", ok, *x.n)
	})
	try("02 own type, held in a variable", func() {
		x := &msg{n: &a}
		up := (*unsafe.Pointer)(unsafe.Pointer(&x.n))
		atomic.StorePointer(up, unsafe.Pointer(&b))
		fmt.Println("02 store", *x.n)
		was := (*int32)(atomic.SwapPointer(up, unsafe.Pointer(&c)))
		fmt.Println("02 swap", *was, *x.n)
		ok := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&c), unsafe.Pointer(&a))
		fmt.Println("02 cas", ok, *x.n)
		x.n = &b
		fmt.Println("02 load after a direct store", *(*int32)(atomic.LoadPointer(up)), *(*int32)(*up))
		*up = unsafe.Pointer(&c)
		fmt.Println("02 plain store", *x.n)
	})
	try("03 own type, a local variable, held", func() {
		p := &a
		up := (*unsafe.Pointer)(unsafe.Pointer(&p))
		atomic.StorePointer(up, unsafe.Pointer(&b))
		fmt.Println("03 store", *p)
		ok := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&b), unsafe.Pointer(&c))
		fmt.Println("03 cas", ok, *p)
	})
	try("04 own type, through an unsafe.Pointer kept in a struct", func() {
		x := &msg{}
		pp := pointer{unsafe.Pointer(&x.n)}
		fmt.Println("04 set if nil", pp.atomicSetIfNil(unsafe.Pointer(&a)), *x.n)
		fmt.Println("04 set if nil again", pp.atomicSetIfNil(unsafe.Pointer(&b)), *x.n)
		pp.atomicSet(unsafe.Pointer(&c))
		fmt.Println("04 set", *x.n)
		x.n = &b
		fmt.Println("04 get after a direct store", *(*int32)(pp.atomicGet()))
	})
	try("05 another pointer type, in the call", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		was := (*Enum)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a)))
		fmt.Println("05 swap", *was, *x.e)
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a), unsafe.Pointer(&b))
		fmt.Println("05 cas", ok, *x.e, **vp)
		ok = atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a), unsafe.Pointer(&c))
		fmt.Println("05 cas with a stale old", ok, *x.e)
	})
	try("06 another pointer type, held in a variable", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		up := (*unsafe.Pointer)(unsafe.Pointer(vp))
		atomic.StorePointer(up, unsafe.Pointer(&a))
		fmt.Println("06 store", *x.e)
		was := (*Enum)(atomic.SwapPointer(up, unsafe.Pointer(&b)))
		fmt.Println("06 swap", *was, *x.e)
	})
	try("07 another pointer type, through an unsafe.Pointer kept in a struct", func() {
		x := &msg{}
		pp := pointer{unsafe.Pointer(&x.e)}
		fmt.Println("07 set if nil", pp.atomicSetIfNil(unsafe.Pointer(&old)), *x.e)
		pp.atomicSet(unsafe.Pointer(&a))
		fmt.Println("07 set", *x.e)
		e2 := Enum(5)
		x.e = &e2
		fmt.Println("07 get after a direct store", *(*Enum)(pp.atomicGet()))
	})
}
