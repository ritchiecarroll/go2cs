package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func main() {
	fmt.Println(reflect.NewAt(reflect.TypeOf(0), nil).IsNil(), reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(nil)).Interface().(*int) == nil)
}
