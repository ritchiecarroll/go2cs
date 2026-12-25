package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}
func main() {
	try("nil ptr", func() any { return reflect.TypeOf((*[2][3]int32)(unsafe.Pointer(nil))).Elem().Len() })
	u := uintptr(0)
	try("number", func() any { return reflect.TypeOf((*[2]string)(unsafe.Pointer(u))).Elem().Len() })
	var p *[2][3]int32 = (*[2][3]int32)(unsafe.Pointer(nil))
	try("var", func() any { return reflect.TypeOf(p).Elem().Elem().Len() })
}
