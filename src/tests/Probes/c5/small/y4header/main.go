package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	b := []byte("hello")
	h := reflect.StringHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 4}
	fmt.Printf("%q\n", *(*string)(unsafe.Pointer(&h)))
	sh := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 3, Cap: 5}
	fmt.Println(*(*[]byte)(unsafe.Pointer(&sh)))
}
