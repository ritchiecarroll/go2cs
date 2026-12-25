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
	h := hold{4, map[string]int{"z": 9}}
	pn := &n
	up := unsafe.Pointer(&n)
	fn := func() int { return 5 }
	try("map", func() { r := *(*map[string]any)(noescape(unsafe.Pointer(&m))); fmt.Println("map", len(r), r["x"]) })
	try("named map", func() { r := *(*mp)(noescape(unsafe.Pointer(&q))); fmt.Println("named map", len(r), r["x"]) })
	try("map as named", func() { r := *(*mp)(noescape(unsafe.Pointer(&m))); fmt.Println("map as named", len(r), r["x"]) })
	try("chan", func() { r := *(*chan int)(noescape(unsafe.Pointer(&c))); fmt.Println("chan", cap(r)) })
	try("slice", func() { r := *(*[]int)(noescape(unsafe.Pointer(&s))); fmt.Println("slice", r) })
	try("string", func() { r := *(*string)(noescape(unsafe.Pointer(&t))); fmt.Println("string", r) })
	try("any", func() { r := *(*any)(noescape(unsafe.Pointer(&a))); fmt.Println("any", r) })
	try("error", func() { r := *(*error)(noescape(unsafe.Pointer(&e))); fmt.Println("error", r) })
	try("struct", func() { r := *(*hold)(noescape(unsafe.Pointer(&h))); fmt.Println("struct", r) })
	try("struct map", func() { r := *(*map[string]int)(unsafe.Add(noescape(unsafe.Pointer(&h)), 8)); fmt.Println("struct map", r) })
	try("*int", func() { r := *(**int)(noescape(unsafe.Pointer(&pn))); fmt.Println("*int", *r) })
	try("pointer", func() { r := *(*unsafe.Pointer)(noescape(unsafe.Pointer(&up))); fmt.Println("pointer", *(*int)(r)) })
	try("func", func() { r := *(*func() int)(noescape(unsafe.Pointer(&fn))); fmt.Println("func", r()) })
	var x unsafe.Pointer = up
	try("map over pointer", func() {
		r := *(*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))
		fmt.Println("map over pointer", r == up, *(*int)(r))
	})
}
