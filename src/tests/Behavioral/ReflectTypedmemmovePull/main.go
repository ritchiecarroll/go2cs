// Guards the reflect.typedmemmove pull that github.com/modern-go/reflect2 makes
// (`//go:linkname typedmemmove reflect.typedmemmove`, unsafe_link.go) for
// UnsafeStructField.Set and UnsafeSet, which json-iterator reaches. reflect's own
// typedmemmove is bodyless (the runtime pushes it), so the pull must forward to a
// managed bridge, not a throwing stub. The type word is reflect2's: the Data word
// of a reflect.Type interface, read through the eface header view.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj interface{}) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

//go:linkname typedmemmove reflect.typedmemmove
func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)

func rtypeOf(t reflect.Type) unsafe.Pointer {
	return unpackEFace(t).data
}

type T struct {
	A int64
	B string
	C []int
}

type Outer struct {
	N  int
	In T
}

func main() {
	tT := rtypeOf(reflect.TypeOf(T{}))

	src := T{1, "x", []int{3}}
	var dst T
	typedmemmove(tT, unsafe.Pointer(&dst), unsafe.Pointer(&src))
	fmt.Println("1 struct copy:", dst.A, dst.B, dst.C)

	src.B = "changed"
	fmt.Println("2 the copy is a value:", dst.B)

	n, m := int64(7), int64(0)
	typedmemmove(rtypeOf(reflect.TypeOf(n)), unsafe.Pointer(&m), unsafe.Pointer(&n))
	fmt.Println("3 int64 copy:", m)

	s := make([]T, 3)
	typedmemmove(tT, unsafe.Pointer(&s[1]), unsafe.Pointer(&dst))
	fmt.Println("4 into a slice element:", s[0].B == "", s[1].B, s[2].B == "")

	var o Outer
	typedmemmove(tT, unsafe.Pointer(&o.In), unsafe.Pointer(&dst))
	fmt.Println("5 into a struct field:", o.N, o.In.A, o.In.B)
}
