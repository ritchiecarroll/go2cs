package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// vS is a struct value type: SliceAt over it needs the slice code for an element
// type this program names only here.
type vS struct {
	A int
	B string
}

// rSA is reached through a pointer element.
type rSA struct{ N int }

func main() {
	ints := [4]int{1, 2, 3, 4}
	s := reflect.SliceAt(reflect.TypeOf(0), unsafe.Pointer(&ints[0]), 4)
	s.Index(1).SetInt(20)
	fmt.Println("1 int:", s.Len(), s.Cap(), s.Interface(), ints[1])

	strs := [3]string{"a", "b", "c"}
	s = reflect.SliceAt(reflect.TypeOf(""), unsafe.Pointer(&strs[1]), 2)
	s.Index(0).SetString("B")
	fmt.Println("2 string:", s.Len(), s.Interface(), strs[1])

	vals := [3]vS{{1, "x"}, {2, "y"}, {3, "z"}}
	s = reflect.SliceAt(reflect.TypeOf(vS{}), unsafe.Pointer(&vals[0]), 3)
	s.Index(2).Field(0).SetInt(30)
	fmt.Println("3 struct:", s.Len(), s.Index(1).Interface(), vals[2].A)

	r0, r1 := &rSA{7}, &rSA{8}
	ptrs := [4]*rSA{r0, r1, nil, r0}
	s = reflect.SliceAt(reflect.TypeOf(r0), unsafe.Pointer(&ptrs[0]), 4)
	fmt.Println("4 pointer:", s.Len(), s.Index(1).Elem().Field(0).Int(), s.Index(2).IsNil(), s.Index(3).Interface() == r0)

	fmt.Println("5 nil, 0:", reflect.SliceAt(reflect.TypeOf(0), nil, 0).IsNil())

	func() {
		defer func() { fmt.Println("6 nil, 1 panics:", recover() != nil) }()
		reflect.SliceAt(reflect.TypeOf(0), nil, 1)
	}()

	// A write through a pointer element lands in the array the pointer addresses.
	s = reflect.SliceAt(reflect.TypeOf(r0), unsafe.Pointer(&ptrs[0]), 4)
	s.Index(2).Set(reflect.ValueOf(r1))
	fmt.Println("7 pointer write:", ptrs[2] == r1)
}
