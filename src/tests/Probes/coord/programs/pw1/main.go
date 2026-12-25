package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type node struct {
	v    int64
	next *node
}

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

//go:noinline
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

//go:noinline
func same(p unsafe.Pointer) unsafe.Pointer { return p }

var sink [][]byte
var glob unsafe.Pointer

func churn(gc bool) {
	if !gc {
		return
	}
	for range 3 {
		for range 200 {
			sink = append(sink, make([]byte, 4096))
		}
		sink = nil
		runtime.GC()
	}
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	for _, gc := range []bool{false, true} {
		t := fmt.Sprintf("gc=%v ", gc)
		// (a) the plain load, three spellings, over unsafe.Pointer, *int64 and *node
		try(t+"a1 load one expression", func() any {
			a := int64(11)
			x := unsafe.Pointer(&a)
			w := *(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&x))))
			return *(*int64)(w)
		})
		try(t+"a2 load kept", func() any {
			a := int64(11)
			x := unsafe.Pointer(&a)
			p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return *(*int64)(w)
		})
		try(t+"a3 load noescape kept", func() any {
			a := int64(11)
			x := unsafe.Pointer(&a)
			p := noescape(unsafe.Pointer(&x))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return *(*int64)(w)
		})
		try(t+"a4 load of a *int64", func() any {
			a := int64(11)
			x := &a
			p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return *(*int64)(w)
		})
		try(t+"a5 load of a *node", func() any {
			x := &node{v: 11}
			p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return (*node)(w).v
		})
		try(t+"a6 global", func() any {
			a := int64(11)
			glob = unsafe.Pointer(&a)
			p := unsafe.Pointer(uintptr(unsafe.Pointer(&glob)))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return *(*int64)(w)
		})
		try(t+"a7 element", func() any {
			a := int64(11)
			xs := []unsafe.Pointer{nil, unsafe.Pointer(&a)}
			p := unsafe.Pointer(uintptr(unsafe.Pointer(&xs[1])))
			churn(gc)
			w := *(*unsafe.Pointer)(p)
			return *(*int64)(w)
		})
		// stores through the number, over a field between a number and a string
		field := func(store func(p unsafe.Pointer)) func() any {
			return func() any {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)))
				churn(gc)
				store(p)
				churn(gc)
				if h.up == nil {
					return fmt.Sprint(h.pad, " nil ", h.s)
				}
				if uintptr(h.up) == 1234 {
					return fmt.Sprint(h.pad, " 1234 ", h.s)
				}
				return fmt.Sprint(h.pad, " ", *(*int64)(h.up), " ", h.s, " ", a)
			}
		}
		b := int64(8)
		try(t+"s1 write through the load", field(func(p unsafe.Pointer) { *(*int64)(*(*unsafe.Pointer)(p)) = 9 }))
		try(t+"s2 a number", field(func(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = unsafe.Pointer(uintptr(1234)) }))
		try(t+"s3 nil", field(func(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = nil }))
		try(t+"s4 a pointer", field(func(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = unsafe.Pointer(&b) }))
		try(t+"s5 StorePointer nil", field(func(p unsafe.Pointer) { q := (*unsafe.Pointer)(p); atomic.StorePointer(q, nil) }))
		try(t+"s6 SwapPointer nil", field(func(p unsafe.Pointer) { q := (*unsafe.Pointer)(p); atomic.SwapPointer(q, nil) }))
		try(t+"s7 CompareAndSwap", field(func(p unsafe.Pointer) {
			q := (*unsafe.Pointer)(p)
			fmt.Print(atomic.CompareAndSwapPointer(q, nil, unsafe.Pointer(&b)), " ")
		}))
		try(t+"s8 LoadPointer", field(func(p unsafe.Pointer) { q := (*unsafe.Pointer)(p); fmt.Print(*(*int64)(atomic.LoadPointer(q)), " ") }))
		// (c) what must stay right
		direct := func(store func(p unsafe.Pointer)) func() any {
			return func() any {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := same(unsafe.Pointer(&h.up))
				churn(gc)
				store(p)
				churn(gc)
				if h.up == nil {
					return fmt.Sprint(h.pad, " nil ", h.s)
				}
				return fmt.Sprint(h.pad, " ", *(*int64)(h.up), " ", h.s, " ", a)
			}
		}
		try(t+"c1 direct write", direct(func(p unsafe.Pointer) { *(*int64)(*(*unsafe.Pointer)(p)) = 9 }))
		try(t+"c2 direct store", direct(func(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = unsafe.Pointer(&b) }))
		try(t+"c3 direct nil", direct(func(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = nil }))
		try(t+"c4 direct atomics", direct(func(p unsafe.Pointer) {
			q := (*unsafe.Pointer)(p)
			old := atomic.LoadPointer(q)
			fmt.Print(atomic.CompareAndSwapPointer(q, old, unsafe.Pointer(&b)), atomic.CompareAndSwapPointer(q, old, nil), " ")
		}))
		try(t+"c5 noescape in the expression", func() any {
			a := int64(11)
			x := unsafe.Pointer(&a)
			w := *(*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))
			return *(*int64)(w)
		})
		try(t+"c6 noescape, q kept", func() any {
			a, c := int64(11), int64(12)
			x := unsafe.Pointer(&a)
			q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))
			churn(gc)
			*q = unsafe.Pointer(&c)
			return *(*int64)(x)
		})
		try(t+"c7 words in a byte buffer", func() any {
			buf := make([]uintptr, 64)
			p := unsafe.Pointer(&buf[8])
			*(*uintptr)(p) = 77
			q := unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + 8*unsafe.Sizeof(buf[0]))
			churn(gc)
			return *(*uintptr)(q)
		})
		try(t+"c8 pointer word in plain memory", func() any {
			buf := make([]uintptr, 64)
			a := int64(21)
			p := (*unsafe.Pointer)(unsafe.Pointer(&buf[8]))
			*p = unsafe.Pointer(&a)
			q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + 8*unsafe.Sizeof(buf[0])))
			v := *(*int64)(*q)
			runtime.KeepAlive(&a)
			return v
		})
	}
}
