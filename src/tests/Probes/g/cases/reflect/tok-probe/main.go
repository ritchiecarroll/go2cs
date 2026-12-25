// Do golib's pointer-order tokens agree for one promoted field reached two ways (reflect's nested views against
// converted code's flat promoted accessor)? Go: the addresses are equal, so the comparisons print true.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Inner struct{ W, X int }

type Outer struct {
	Y int
	Inner
}

func main() {
	var o Outer
	viaReflect := reflect.ValueOf(&o).Elem().FieldByName("X").Addr().Pointer()
	viaCode := uintptr(unsafe.Pointer(&o.X))
	viaNested := uintptr(unsafe.Pointer(&o.Inner.X))
	fmt.Println("reflect==code:", viaReflect == viaCode, "code==nested:", viaCode == viaNested, "reflect==nested:", viaReflect == viaNested)
	fmt.Println("pointers: code==nested:", &o.X == &o.Inner.X)
}
