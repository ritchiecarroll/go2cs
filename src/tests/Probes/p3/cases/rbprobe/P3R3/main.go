// Review probe: a number that never was a pointer, read.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()
	h := reflect.SliceHeader{Data: 0x7654321, Len: 1, Cap: 1}
	v := *(*[]byte)(unsafe.Pointer(&h))
	fmt.Println("built", len(v))
	fmt.Println("read", v[0])
}
