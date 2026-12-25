package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type node struct{ v int64 }

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	a1, a2 := int64(11), int64(12)
	x := unsafe.Pointer(&a1)
	try("a one expression", func() any {
		w := *(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&x))))
		return *(*int64)(w)
	})
	try("a pointer kept", func() any {
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))
		return *(*int64)(*(*unsafe.Pointer)(p))
	})
	try("a noescape kept", func() any {
		p := noescape(unsafe.Pointer(&x))
		return *(*int64)(*(*unsafe.Pointer)(p))
	})
	try("a number kept", func() any {
		u := uintptr(unsafe.Pointer(&x))
		return *(*int64)(*(*unsafe.Pointer)(unsafe.Pointer(u)))
	})
	n := &node{21}
	try("a node", func() any {
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&n)))
		return (*node)(*(*unsafe.Pointer)(p)).v
	})
	i := &a1
	try("a int64", func() any {
		p := noescape(unsafe.Pointer(&i))
		return *(*int64)(*(*unsafe.Pointer)(p))
	})
	try("store nil number", func() any {
		y := unsafe.Pointer(&a1)
		*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&y)))) = nil
		return y == nil
	})
	try("cas fail number", func() any {
		y := unsafe.Pointer(&a1)
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&y)))
		return atomic.CompareAndSwapPointer((*unsafe.Pointer)(p), unsafe.Pointer(&a2), unsafe.Pointer(&a2))
	})
	// Right before.
	try("c direct", func() any { return *(*int64)(*(*unsafe.Pointer)(unsafe.Pointer(&x))) })
	try("c noescape inside", func() any { return *(*int64)(*(*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))) })
	try("c q kept", func() any { q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&x))); return *(*int64)(*q) })
	try("c q store", func() any {
		y := unsafe.Pointer(&a1)
		q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&y)))
		*q = unsafe.Pointer(&a2)
		return *(*int64)(y)
	})
	try("c q nil", func() any {
		y := unsafe.Pointer(&a1)
		q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&y)))
		*q = nil
		return y == nil
	})
	try("c q swap", func() any {
		y := unsafe.Pointer(&a1)
		q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&y)))
		old := atomic.SwapPointer(q, unsafe.Pointer(&a2))
		return *(*int64)(old) + 100**(*int64)(y)
	})
	try("c q cas", func() any {
		y := unsafe.Pointer(&a1)
		q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&y)))
		no := atomic.CompareAndSwapPointer(q, unsafe.Pointer(&a2), unsafe.Pointer(&a2))
		yes := atomic.CompareAndSwapPointer(q, unsafe.Pointer(&a1), unsafe.Pointer(&a2))
		return fmt.Sprint(no, yes, *(*int64)(y))
	})
	try("c q atomic", func() any {
		q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))
		return *(*int64)(atomic.LoadPointer(q))
	})
	try("c int64 inside", func() any { return *(*int64)(*(*unsafe.Pointer)(noescape(unsafe.Pointer(&i)))) })
	try("c int64 q", func() any { q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&i))); return *(*int64)(*q) })
	w := []uintptr{1, 2, 3}
	try("c word", func() any {
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&w[1])))
		return uintptr(*(*unsafe.Pointer)(p))
	})
	try("c word store", func() any {
		p := noescape(unsafe.Pointer(&w[2]))
		*(*unsafe.Pointer)(p) = nil
		return w[2]
	})
}
