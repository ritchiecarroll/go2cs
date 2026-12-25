package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type S struct{ p unsafe.Pointer }
type PS []unsafe.Pointer
type A = []unsafe.Pointer

func f(s []unsafe.Pointer) int { return len(s) }

func get() PS { x := 1; return PS{unsafe.Pointer(&x)} }

func main() {
	var i any = ([]unsafe.Pointer)(nil)
	fmt.Printf("%T %v\n", i, i.([]unsafe.Pointer) == nil)
	ps := get()
	q := []unsafe.Pointer(ps)
	fmt.Println(len(q), q[0] == ps[0], f([]unsafe.Pointer(ps)), f(A(nil)), f(A(ps)))
	r := &ps
	t := []unsafe.Pointer(*r)
	t[0] = nil
	fmt.Println(ps[0] == nil)
	fs := []func(unsafe.Pointer) int(nil)
	fmt.Println(fs == nil, len(fs))
	m := []map[string]unsafe.Pointer(nil)
	fmt.Println(m == nil, reflect.TypeOf(m))
	u := []struct{ p unsafe.Pointer }(nil)
	fmt.Println(u == nil, reflect.TypeOf(u), reflect.TypeOf([]*unsafe.Pointer(nil)))
	v := []unsafe.Pointer(get())
	fmt.Println(len(v), *(*int)(v[0]))
	b := []unsafe.Pointer(([]unsafe.Pointer)(ps))
	fmt.Println(len(b), []S(nil) == nil)
}
