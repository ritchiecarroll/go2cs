package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

// noescape returns p through a number, as the runtime, strings.Builder and many packages do.
func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type plain struct{ a, b int }

type node struct {
	name string
	w    int
	next *node
	u    uintptr
	arr  [3]int32
}

var junk [][]byte
var sink [][]*node

// move leaves holes in the heap and collects, so that what can move does.
func move() {
	junk = nil
	for i := range 3000 {
		sink = append(sink, make([]*node, 1+i%50))
	}
	sink = nil
	runtime.GC()
	runtime.GC()
}

// kept makes 200 pointers, keeps them across collections, and counts those that no longer read their own value.
func kept(name string, make1 func(i int) (keep any, q unsafe.Pointer)) {
	const n = 200
	var keeps []any
	var qs []unsafe.Pointer

	for i := range n {
		junk = append(junk, make([]byte, 100+i))
		keep, q := make1(i)
		keeps = append(keeps, keep)
		qs = append(qs, q)
	}

	move()
	move()
	wrong := 0

	for i, q := range qs {
		if *(*int32)(q) != int32(i) {
			wrong++
		}

		*(*int32)(q) = int32(-i)
	}

	runtime.KeepAlive(keeps)
	fmt.Println(name, wrong)
}

func keptPointers() {
	kept("variable", func(i int) (any, unsafe.Pointer) { v := i; return &v, noescape(unsafe.Pointer(&v)) })
	kept("element", func(i int) (any, unsafe.Pointer) { v := []int{0, i}; return v, noescape(unsafe.Pointer(&v[1])) })
	kept("element, one expression", func(i int) (any, unsafe.Pointer) {
		v := []int{0, i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v[1])))
	})
	kept("element, moved", func(i int) (any, unsafe.Pointer) {
		v := []int{0, i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v[0])) + 8)
	})
	kept("field of numbers", func(i int) (any, unsafe.Pointer) { v := &plain{1, i}; return v, noescape(unsafe.Pointer(&v.b)) })
	kept("field beside a string", func(i int) (any, unsafe.Pointer) {
		v := &node{name: "x", w: i}
		return v, noescape(unsafe.Pointer(&v.w))
	})
	kept("field beside a string, one expression", func(i int) (any, unsafe.Pointer) {
		v := &node{name: "x", w: i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v.w)))
	})
	kept("field beside a string, typed", func(i int) (any, unsafe.Pointer) {
		v := &node{name: "x", w: i}
		p := (*int32)(noescape(unsafe.Pointer(&v.w)))
		return v, unsafe.Pointer(p)
	})
	kept("field of an element", func(i int) (any, unsafe.Pointer) {
		v := []node{{}, {w: i}}
		return v, noescape(unsafe.Pointer(&v[1].w))
	})
	kept("array field", func(i int) (any, unsafe.Pointer) {
		v := &node{arr: [3]int32{int32(i)}}
		return v, noescape(unsafe.Pointer(&v.arr))
	})
}

// The same pointer, used at once: reads and writes reach the field.
func used() {
	v := &node{name: "x", w: 7, u: 9}
	*(*int)(noescape(unsafe.Pointer(&v.w))) = 8
	*(*int32)(noescape(unsafe.Pointer(&v.w)))++
	fmt.Println(v.w, *(*uint8)(noescape(unsafe.Pointer(&v.w))), noescape(unsafe.Pointer(&v.w)) == unsafe.Pointer(&v.w))

	q := noescape(unsafe.Pointer(&v.u))
	word := (*unsafe.Pointer)(q)
	fmt.Println(uintptr(*word), uintptr(atomic.LoadPointer(word)), atomic.CompareAndSwapPointer(word, nil, nil))
	fmt.Println(uintptr(atomic.SwapPointer(word, nil)), v.u, atomic.CompareAndSwapPointer(word, nil, nil))
	v.u = 11
	fmt.Println(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&v.u))))
	atomic.StorePointer(word, unsafe.Pointer(v))
	fmt.Println(v.u == uintptr(unsafe.Pointer(v)), *word == unsafe.Pointer(v))
	*word = nil
	fmt.Println(v.u, *word == nil)
	fmt.Println(v.name, v.next == nil)

	// Go lets such a pointer walk an array.
	s := []uint16{1, 2, 3, 4}
	p := noescape(unsafe.Pointer(&s[1]))
	fmt.Println(*(*uint16)(unsafe.Add(p, 2)), unsafe.Slice((*uint16)(p), 3), *(*uint32)(p) == 2|3<<16)
}

func main() {
	keptPointers()
	used()
}
