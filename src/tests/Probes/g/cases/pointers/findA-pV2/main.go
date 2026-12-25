package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type rec struct {
	a, b, c int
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
	a := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
	i := uintptr(1)
	check("rounded",
		&a[1],
		(*int)(unsafe.Add(unsafe.Pointer(&a[0]), w)),
		(*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[1])) + 7) &^ 7)),
		(*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[0])) + 9) &^ 7)))
	check("nested",
		&a[3],
		(*int)(unsafe.Add(unsafe.Pointer(&a[0]), 3*w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&a[0]))+i*w+2*w)),
		(*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&a[0]))+(i+2)*w)))
	v := reflect.ValueOf(&a).Elem()
	check("reflect",
		&a[2],
		(*int)(unsafe.Add(unsafe.Pointer(&a[0]), 2*w)),
		(*int)(unsafe.Pointer(v.UnsafeAddr()+2*w)),
		(*int)(unsafe.Pointer(v.Index(1).UnsafeAddr()+w)),
		(*int)(unsafe.Pointer(reflect.ValueOf(a[:]).Pointer()+2*w)))
	s := a[:]
	h := (*reflect.SliceHeader)(unsafe.Pointer(&s))
	check("header",
		&a[5],
		(*int)(unsafe.Add(unsafe.Pointer(&a[0]), 5*w)),
		(*int)(unsafe.Pointer(h.Data+5*w)))
	r := rec{1, 2, 3}
	check("reflect field",
		&r.c,
		(*int)(unsafe.Add(unsafe.Pointer(&r), unsafe.Offsetof(r.c))),
		(*int)(unsafe.Pointer(reflect.ValueOf(&r).Elem().UnsafeAddr()+unsafe.Offsetof(r.c))),
		(*int)(unsafe.Pointer(reflect.ValueOf(&r).Pointer()+unsafe.Offsetof(r.c))))
	_ = r.a + r.b
}
