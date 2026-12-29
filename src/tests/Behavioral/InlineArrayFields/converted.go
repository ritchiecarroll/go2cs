package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// key is a defined array type; slot holds it inline, first and behind another field.
type key [8]int32

type slot struct {
	First key
	mark  uint16
	Last  key
	Keys  [2]key
}

// converted asks reflect for the pointer to an array field as a *[8]int32: it is the pointer that the program makes itself.
func converted() {
	s := new(slot)
	*(*uint16)(unsafe.Add(unsafe.Pointer(s), 32)) = 7
	v := reflect.ValueOf(s).Elem()

	same("First", v.Field(0), unsafe.Pointer(s))
	same("Last", v.Field(2), unsafe.Add(unsafe.Pointer(s), 36))
	same("Keys", v.Field(3).Index(1), unsafe.Add(unsafe.Pointer(s), 100))

	var k key
	same("variable", reflect.ValueOf(&k).Elem(), unsafe.Pointer(&k))
	fmt.Println(s.mark, s.Last[1], s.Keys[1][1], k[1])
}

func same(name string, field reflect.Value, at unsafe.Pointer) {
	of := reflect.TypeFor[*[8]int32]()
	named, plain := (*key)(at), (*[8]int32)(at)
	p := field.Addr().Convert(of).Interface().(*[8]int32)
	p[1]++

	fmt.Println(name, p == plain, (*key)(p) == named, any(p) == any(plain))
	fmt.Println(name, map[*[8]int32]int{p: 1}[plain], p == field.Addr().Convert(of).Interface().(*[8]int32), plain[1])
}
