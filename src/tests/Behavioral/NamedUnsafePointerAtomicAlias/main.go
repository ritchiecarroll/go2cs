package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

// Pointer is a defined type over unsafe.Pointer, as in protobuf's
// internal/impl (pointer_unsafe_opaque.go). A *Pointer converted to
// *unsafe.Pointer must alias the same storage.
type Pointer unsafe.Pointer

// Pointer2 is a defined type over the defined type.
type Pointer2 Pointer

// Pointer3 is a third level, and ViaAlias is a defined type over an alias of unsafe.Pointer.
type Pointer3 Pointer2

type UP = unsafe.Pointer

type ViaAlias UP

type atomicInfo struct{ p Pointer }

func (mi *atomicInfo) Get() Pointer {
	return Pointer(atomic.LoadPointer((*unsafe.Pointer)(&mi.p)))
}

func (mi *atomicInfo) SetIfNil(p Pointer) Pointer {
	if atomic.CompareAndSwapPointer((*unsafe.Pointer)(&mi.p), nil, unsafe.Pointer(p)) {
		return p
	}
	return mi.Get()
}

func main() {
	var mi atomicInfo
	x, y := 42, 7
	p := Pointer(unsafe.Pointer(&x))
	q := Pointer(unsafe.Pointer(&y))
	fmt.Println("cas", mi.Get() == nil, mi.SetIfNil(p) == p, mi.Get() == p, *(*int)(unsafe.Pointer(mi.Get())))
	fmt.Println("cas2", mi.SetIfNil(q) == p, *(*int)(unsafe.Pointer(mi.Get())))

	// A held derived pointer aliases the field both ways.
	pp := (*unsafe.Pointer)(&mi.p)
	mi.p = q
	fmt.Println("read-through", *pp == unsafe.Pointer(q))
	*pp = unsafe.Pointer(p)
	fmt.Println("write-through", mi.p == p)
	atomic.StorePointer(pp, unsafe.Pointer(q))
	fmt.Println("store", mi.p == q, *(*int)(unsafe.Pointer(mi.p)))

	// A pointer parameter source.
	var mj atomicInfo
	setVia(&mj.p, q)
	fmt.Println("param", mj.p == q)

	// Other storage kinds: a heap local, a slice element, new(Pointer).
	var local Pointer
	lp := &local
	atomic.StorePointer((*unsafe.Pointer)(lp), unsafe.Pointer(p))
	fmt.Println("local", local == p)
	s := make([]Pointer, 2)
	atomic.StorePointer((*unsafe.Pointer)(&s[1]), unsafe.Pointer(q))
	fmt.Println("element", s[0] == nil, s[1] == q)
	np := new(Pointer)
	atomic.StorePointer((*unsafe.Pointer)(np), unsafe.Pointer(p))
	fmt.Println("new", *np == p)

	// The indirect form, through unsafe.Pointer(&x), and a defined type over the defined type.
	var mk atomicInfo
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&mk.p)), unsafe.Pointer(p))
	fmt.Println("indirect", mk.p == p)
	var mp struct{ p Pointer2 }
	atomic.StorePointer((*unsafe.Pointer)(&mp.p), unsafe.Pointer(q))
	fmt.Println("defined2", mp.p == Pointer2(q), Pointer(mp.p) == q, *(*int)(unsafe.Pointer(mp.p)))
	var m3 struct{ p Pointer3 }
	atomic.StorePointer((*unsafe.Pointer)(&m3.p), unsafe.Pointer(p))
	fmt.Println("defined3", m3.p == Pointer3(p), Pointer(m3.p) == p, Pointer2(m3.p) == Pointer2(p), *(*int)(unsafe.Pointer(m3.p)))
	var mv struct{ p ViaAlias }
	fmt.Println("via-alias nil", mv.p == nil)
	atomic.StorePointer((*unsafe.Pointer)(&mv.p), unsafe.Pointer(q))
	fmt.Println("via-alias", mv.p == ViaAlias(q), Pointer(mv.p) == q, *(*int)(unsafe.Pointer(mv.p)))
}

func setVia(slot *Pointer, v Pointer) {
	atomic.StorePointer((*unsafe.Pointer)(slot), unsafe.Pointer(v))
}
