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
var junk [][]byte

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
		junk = append(junk, make([]byte, 100+i))
		k, q, x := mk(i)
		keeps = append(keeps, k)
		qs = append(qs, q)
		xs = append(xs, x)
	}
	junk = nil
	churn()
	churn()
	badq, badx := 0, 0
	for i := range N {
		if !right(qs[i], i) {
			badq++
		}
		if xs[i] != 0 && *(*int32)(unsafe.Pointer(xs[i])) != int32(i) {
			badx++
		}
	}
	runtime.KeepAlive(keeps)
	fmt.Println(name, badq)
	_ = badx
}

func right(q unsafe.Pointer, i int) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			ok = false
			if len(said) < 3 {
				said = append(said, fmt.Sprint(e))
			}
		}
	}()
	return *(*int32)(q) == int32(i)
}

var said []string

func main() {
	for range 2 {
		all()
	}
	for _, s := range said {
		println(s)
	}
}

func all() {
	f := noescape
	count("element helper", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i, 0}
		return v, f(unsafe.Pointer(&v[1])), 0
	})
	count("element one expression", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i, 0}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v[1]))), 0
	})
	count("element one expression add", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i, 0}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v[0])) + 8), 0
	})
	count("element round", func(i int) (any, unsafe.Pointer, uintptr) {
		v := make([]int32, 100)
		for j := range v {
			v[j] = int32(i)
		}
		return v, unsafe.Pointer((uintptr(unsafe.Pointer(&v[0])) + 63) &^ 63), 0
	})
	count("element unsafe.Add", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i, 0}
		return v, unsafe.Add(unsafe.Pointer(&v[0]), 8), 0
	})
	count("element own pointer", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i, 0}
		return v, unsafe.Pointer(&v[1]), 0
	})
	count("plain struct helper", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &struct{ a, b int }{1, i}
		return v, f(unsafe.Pointer(&v.b)), 0
	})
	count("plain struct one expression", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &struct{ a, b int }{1, i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v.b))), 0
	})
	count("field helper", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, f(unsafe.Pointer(&v.w)), 0
	})
	count("field one expression", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(&v.w))), 0
	})
	count("field one expression add", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Pointer(uintptr(unsafe.Pointer(v)) + unsafe.Offsetof(v.w)), 0
	})
	count("field unsafe.Add zero", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Add(unsafe.Pointer(&v.w), 0), 0
	})
	count("field unsafe.Add", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Add(unsafe.Pointer(v), unsafe.Offsetof(v.w)), 0
	})
	count("field own pointer", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		return v, unsafe.Pointer(&v.w), 0
	})
	count("field typed", func(i int) (any, unsafe.Pointer, uintptr) {
		v := &node{name: "x", w: i}
		p := (*int32)(f(unsafe.Pointer(&v.w)))
		return v, unsafe.Pointer(p), 0
	})
	count("element typed", func(i int) (any, unsafe.Pointer, uintptr) {
		v := []int{0, i}
		p := (*int)(f(unsafe.Pointer(&v[1])))
		return v, unsafe.Pointer(p), 0
	})
}
