package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type rec struct {
	a, b, c int
}

type held struct {
	name string
	n, m int
}

func check(name string, ps ...*int) {
	bad := 0
	for i, p := range ps {
		for j, q := range ps {
			m := map[*int]int{p: 1}
			n := map[any]int{p: 1}
			if p != q || any(p) != any(q) || m[q] != 1 || n[q] != 1 {
				bad++
				fmt.Println(name, i, j, p == q, any(p) == any(q), m[q], n[q])
			}
		}
	}
	fmt.Println(name, len(ps), "pointers,", bad, "bad pairs")
}

func main() {
	const w = unsafe.Sizeof(int(0))
	a := [4]int{1, 2, 3, 4}
	check("array",
		&a[1],
		(*int)(unsafe.Add(unsafe.Pointer(&a[0]), w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&a[0]))+w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&a))+w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&a[3]))-2*w)),
		(*int)(unsafe.Pointer(reflect.ValueOf(&a).Elem().Index(1).UnsafeAddr())),
		(*int)(unsafe.Pointer(reflect.ValueOf(&a[1]).Pointer())),
		(*int)(reflect.ValueOf(&a[1]).UnsafePointer()))
	s := []int{1, 2, 3, 4}
	check("slice",
		&s[2],
		(*int)(unsafe.Add(unsafe.Pointer(&s[0]), 2*w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[0]))+2*w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.SliceData(s)))+2*w)))
	r := rec{1, 2, 3}
	check("field",
		&r.b,
		(*int)(unsafe.Add(unsafe.Pointer(&r), unsafe.Offsetof(r.b))),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&r))+unsafe.Offsetof(r.b))),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&r.a))+w)),
		(*int)(unsafe.Pointer(reflect.ValueOf(&r).Elem().Field(1).UnsafeAddr())))
	p := unsafe.Pointer(&s[0])
	p = unsafe.Pointer(uintptr(p) + w)
	q := unsafe.Pointer(uintptr(p) + w)
	check("in two steps", &s[2], (*int)(q), (*int)(unsafe.Add(p, w)))
	h := held{"x", 1, 2}
	check("beside a string",
		&h.n,
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&h))+unsafe.Offsetof(h.n))),
		(*int)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.n))))
	fmt.Println("unsafe.Pointer", unsafe.Pointer(uintptr(unsafe.Pointer(&a[0]))+w) == unsafe.Pointer(&a[1]),
		map[unsafe.Pointer]int{unsafe.Pointer(&a[1]): 1}[unsafe.Pointer(uintptr(unsafe.Pointer(&a[0]))+w)])
	_ = r.a + r.c + h.m
}
