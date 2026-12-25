package main

import "fmt"
import (
	"reflect"
	"unsafe"
)

func main() {
	f := 1.5
	v := reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(&f))
	fmt.Println(v.Elem().Uint())
	v.Elem().SetUint(0)
	fmt.Println(f)
}
