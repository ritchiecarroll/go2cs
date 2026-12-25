package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Point struct{ A, B int }
type Vec struct{ X, Y int }

func main() {
	p := &Point{3, 4}
	v := (*Vec)(unsafe.Pointer(&p.A))
	v.Y = 9
	fmt.Println(v.X, v.Y, p.B, unsafe.Pointer(v) == unsafe.Pointer(p))
	n := reflect.NewAt(reflect.TypeOf(Vec{}), unsafe.Pointer(&p.A)).Elem()
	fmt.Println(n.Field(0).Int(), n.Field(1).Int())
}
