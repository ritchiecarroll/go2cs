package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type step struct {
	At    float64
	Words [2]uint64
}

type steps [4]step

type record struct {
	Kind  int16
	Steps steps
}

// laid asks for an array field of a struct that lies over a slice's elements twice, from reflect and with unsafe.Add. The two
// pointers are one, in an interface, by themselves and as the key of a map, and each one's stores are seen in the struct. In
// 1.26.12.2 the comparisons are right, and the reads and stores through the second one panic or give an empty array.
func laid() {
	b := make([]uint64, 20)
	r := (*record)(unsafe.Pointer(&b[0]))
	p := reflect.ValueOf(r).Elem().FieldByName("Steps").Index(3).FieldByName("Words").Addr().Interface()
	q := any((*[2]uint64)(unsafe.Add(unsafe.Pointer(r), 88)))
	fmt.Println(p == q, map[any]int{p: 1}[q], map[any]int{q: 1}[p])
	v, w := p.(*[2]uint64), q.(*[2]uint64)
	fmt.Println(v == w, map[*[2]uint64]int{v: 1}[w], unsafe.Pointer(v) == unsafe.Pointer(w))
	switch q.(type) {
	case *[3]uint64:
		fmt.Println("three")
	case *[2]uint64:
		fmt.Println("two")
	}
	reflect.ValueOf(p).Elem().Index(1).SetUint(5)
	w[0] = 6
	fmt.Println(b[11:13], r.Steps[3].Words[1], *v, *w)
}
