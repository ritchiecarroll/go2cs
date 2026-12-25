package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type SI struct {
	s string
	i int
}

func main() {
	b := []byte("abcdef")
	s := "foo"
	(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = uintptr(unsafe.Pointer(&b[0]))
	fmt.Println(s, len(s), SI{s, 1} == SI{"abc", 1})
	h := *(*reflect.StringHeader)(unsafe.Pointer(&s))
	fmt.Println(h.Len, h.Data == uintptr(unsafe.Pointer(&b[0])))
}
