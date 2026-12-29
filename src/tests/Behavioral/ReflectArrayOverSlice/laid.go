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
// pointers are one, in an interface, by themselves and as the key of a map, and a store through the first is seen in the struct.
func laid() {
	b := make([]uint64, 20)
	r := (*record)(unsafe.Pointer(&b[0]))
	p := reflect.ValueOf(r).Elem().FieldByName("Steps").Index(3).FieldByName("Words").Addr().Interface()
	q := (*[2]uint64)(unsafe.Add(unsafe.Pointer(r), 88))
	fmt.Println(p == any(q), map[any]int{p: 1}[any(q)])
	w := p.(*[2]uint64)
	fmt.Println(w == q, map[*[2]uint64]int{w: 1}[q], unsafe.Pointer(w) == unsafe.Pointer(q))
	reflect.ValueOf(p).Elem().Index(1).SetUint(5)
	fmt.Println(b[12], r.Steps[3].Words[1])
}
