package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type node struct {
	name string
	w    int
	next *node
	arr  [3]int32
}

var sink [][]*node

func churn() {
	for i := range 3000 {
		sink = append(sink, make([]*node, 1+i%50))
	}
	sink = nil
	runtime.GC()
	runtime.GC()
}

func count(name string, mk func(i int) (keep any, q unsafe.Pointer, x uintptr)) {
	const N = 200
	var keeps []any
	var qs []unsafe.Pointer
	var xs []uintptr
	for i := range N {
		_ = make([]byte, 100+i)
		k, q, x := mk(i)
		keeps = append(keeps, k)
		qs = append(qs, q)
		xs = append(xs, x)
	}
	churn()
	churn()
	badq, badx := 0, 0
	for i := range N {
		if qs[i] != nil && *(*int32)(qs[i]) != int32(i) {
			badq++
		}
		if xs[i] != 0 && *(*int32)(unsafe.Pointer(xs[i])) != int32(i) {
			badx++
		}
	}
	runtime.KeepAlive(keeps)
	fmt.Println(name, "pointer kept wrong", badq, "number kept wrong", badx)
}

func main() {
	f := noescape
	num := func(p unsafe.Pointer) uintptr { return uintptr(p) }
	count("variable", func(i int) (any, unsafe.Pointer, uintptr) {
		v := new(int)
		*v = i
		return v, f(unsafe.Pointer(v)), num(unsafe.Pointer(v))
	})
	count("variable direct", func(i int) (any, unsafe.Pointer, uintptr) {
		v := new(int)
		*v = i
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(v))), uintptr(unsafe.Pointer(v))
	})
	count("plain struct field", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &struct{ a, b int }{1, i}
		return v, f(unsafe.Pointer(&v.b)), num(unsafe.Pointer(&v.b))
	})
	count("field beside a pointer", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, f(unsafe.Pointer(&v.w)), num(unsafe.Pointer(&v.w))
	})
	count("field beside a pointer direct", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v.w))), uintptr(unsafe.Pointer(&v.w))
	})
	count("element", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i}
		return v, f(unsafe.Pointer(&v[1])), num(unsafe.Pointer(&v[1]))
	})
	count("element field beside a pointer", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []node{{}, {w: i}}
		return v, f(unsafe.Pointer(&v[1].w)), num(unsafe.Pointer(&v[1].w))
	})
	count("array field", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{arr: [3]int32{int32(i)}}
		return v, f(unsafe.Pointer(&v.arr)), num(unsafe.Pointer(&v.arr))
	})
}
