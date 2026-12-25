package main

import (
	"fmt"
	"unsafe"
)

type key struct {
	A int
	B string
}
type mp map[string]any
type hold struct {
	N int
	M map[string]int
}

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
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
	n := 7
	m := map[string]any{"x": 1, "y": 2}
	q := mp{"x": 1}
	c := make(chan int, 3)
	s := []int{1, 2, 3}
	t := "text"
	var a any = 5
	var e error = fmt.Errorf("err")
	_, _, _, _ = s, t, a, e
	pn := &n
	pm := *(*unsafe.Pointer)(unsafe.Pointer(&m))
	pq := *(*unsafe.Pointer)(unsafe.Pointer(&q))
	pc := *(*unsafe.Pointer)(unsafe.Pointer(&c))
	pp := unsafe.Pointer(pn)
	for i, f := range []func(unsafe.Pointer) unsafe.Pointer{func(p unsafe.Pointer) unsafe.Pointer { return p }, noescape} {
		try("map", func() { r := *(*map[string]any)(f(unsafe.Pointer(&pm))); fmt.Println(i, "map", len(r), r["x"]) })
		try("named", func() { r := *(*mp)(f(unsafe.Pointer(&pq))); fmt.Println(i, "named", len(r), r["x"]) })
		try("chan", func() { r := *(*chan int)(f(unsafe.Pointer(&pc))); fmt.Println(i, "chan", cap(r)) })
		try("*int", func() { r := *(**int)(f(unsafe.Pointer(&pp))); fmt.Println(i, "*int", *r) })
		try("pointer", func() { r := *(*unsafe.Pointer)(f(unsafe.Pointer(&pp))); fmt.Println(i, "pointer", *(*int)(r)) })
		try("param", func() { inline(func(p unsafe.Pointer) { fmt.Println(i, "param", *(*int)(*(*unsafe.Pointer)(p))) }, f)(pp) })
		try("param map", func() { inline(func(p unsafe.Pointer) { fmt.Println(i, "param map", len(*(*map[string]any)(p))) }, f)(pm) })
	}
}

func inline(f func(unsafe.Pointer), hide func(unsafe.Pointer) unsafe.Pointer) func(unsafe.Pointer) {
	return func(p unsafe.Pointer) { f(hide(unsafe.Pointer(&p))) }
}
