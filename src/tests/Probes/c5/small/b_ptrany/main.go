package main

import "fmt"
import (
	"reflect"
	"unsafe"
)

type P unsafe.Pointer

func main() {
	x := 1
	u := unsafe.Pointer(&x)
	fmt.Println(reflect.ValueOf(u).UnsafePointer() == u)
	fmt.Println(reflect.TypeOf(P(u)).Kind())
	type arr [2]int
	a := [2]int{}
	q := (*arr)(&a)
	q[0] = 4
	fmt.Println(a, (*[2]int)(q) == &a)
}
