package main

import (
	"fmt"
	"unsafe"
)

type step struct {
	n    uint64
	a    uint32
	b    [5]uint32
	c    uint64
	d, e uint32
}

type stair struct {
	in  step
	arr [3]step
}

type house struct {
	n  uint16
	w  stair
	ws [2]stair
}

func from(p, base unsafe.Pointer) uintptr { return uintptr(p) - uintptr(base) }

// distances prints how far an array, an element, a field of an element and what lies below it are from their struct.
func distances() {
	w := &stair{}
	fmt.Println(uintptr(unsafe.Pointer(&w.in.a))-uintptr(unsafe.Pointer(w)), uintptr(unsafe.Pointer(&w.arr[0].a))-uintptr(unsafe.Pointer(w)), uintptr(unsafe.Pointer(&w.arr[2].a))-uintptr(unsafe.Pointer(w)))

	for i := range w.arr {
		r := &w.arr[i]
		fmt.Println(from(unsafe.Pointer(r), unsafe.Pointer(w)), from(unsafe.Pointer(&r.b), unsafe.Pointer(w)), from(unsafe.Pointer(&r.b[i]), unsafe.Pointer(w)), from(unsafe.Pointer(&w.arr[i].b[1]), unsafe.Pointer(r)))
	}

	fmt.Println(from(unsafe.Pointer(&w.arr), unsafe.Pointer(w)), from(unsafe.Pointer(&w.arr[1]), unsafe.Pointer(&w.arr)), from(unsafe.Pointer(&w.arr[2].c), unsafe.Pointer(&w.arr[1].c)))

	var v stair
	s := make([]stair, 3)
	fmt.Println(from(unsafe.Pointer(&v.arr[1].d), unsafe.Pointer(&v)), from(unsafe.Pointer(&s[1].arr[1].a), unsafe.Pointer(&s[0])), from(unsafe.Pointer(&s[2]), unsafe.Pointer(&s[1].arr[2])))

	h := &house{}
	fmt.Println(from(unsafe.Pointer(&h.w.arr[1].a), unsafe.Pointer(h)), from(unsafe.Pointer(&h.ws[1].arr[2].b[3]), unsafe.Pointer(h)), from(unsafe.Pointer(&h.ws[1]), unsafe.Pointer(h)))

	*(*uint32)(unsafe.Add(unsafe.Pointer(w), unsafe.Offsetof(w.arr)+unsafe.Offsetof(w.in.a))) = 7
	places := map[uintptr]string{uintptr(unsafe.Add(unsafe.Pointer(w), unsafe.Offsetof(w.arr))): "arr"}
	fmt.Println(w.arr[0].a, places[uintptr(unsafe.Pointer(&w.arr))], places[uintptr(unsafe.Pointer(&w.arr[0]))])
}
