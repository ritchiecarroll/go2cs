// Pointer values through reflect, one question per line: which address a Value reports, and what setting one does.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type S struct {
	A int
	B string
	C [3]int
	D *int
	E any
}

type num struct{ A, B int }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	k := 3
	s := &S{1, "b", [3]int{1, 2, 3}, &k, 4}
	n := &num{1, 2}
	v, w := reflect.ValueOf(s).Elem(), reflect.ValueOf(n).Elem()
	try("Addr().Pointer(), struct with references", func() any { return v.Field(0).Addr().Pointer() == uintptr(unsafe.Pointer(&s.A)) })
	try("UnsafeAddr(), struct with references", func() any { return v.Field(0).UnsafeAddr() == uintptr(unsafe.Pointer(&s.A)) })
	try("Addr().Pointer(), struct of numbers", func() any { return w.Field(0).Addr().Pointer() == uintptr(unsafe.Pointer(&n.A)) })
	try("UnsafeAddr(), struct of numbers", func() any { return w.Field(1).UnsafeAddr() == uintptr(unsafe.Pointer(&n.B)) })
	try("Addr().UnsafePointer(), struct with references", func() any { return v.Field(0).Addr().UnsafePointer() == unsafe.Pointer(&s.A) })
	try("Addr().Interface()", func() any { return v.Field(0).Addr().Interface() == any(&s.A) })

	up := unsafe.Pointer(&k)
	u := reflect.ValueOf(up)
	try("UnsafePointer", func() any { return u.UnsafePointer() == unsafe.Pointer(&k) })
	try("Pointer", func() any { return u.Pointer() == uintptr(unsafe.Pointer(&k)) })
	try("Interface", func() any { return u.Interface() == any(unsafe.Pointer(&k)) })
	try("Kind", func() any { return u.Kind() })
	try("DeepEqual", func() any { return reflect.DeepEqual(u.Interface(), any(unsafe.Pointer(&k))) })
	z := reflect.ValueOf(&up).Elem()
	try("SetPointer", func() any { z.SetPointer(unsafe.Pointer(&n.A)); return *(*int)(up) })
	try("SetPointer(nil)", func() any { z.SetPointer(nil); return up == nil })
	try("IsNil after", func() any { return z.IsNil() })
	try("Set(Zero)", func() any { up = unsafe.Pointer(&k); z.Set(reflect.Zero(z.Type())); return up == nil })
	try("SetZero", func() any { up = unsafe.Pointer(&k); z.SetZero(); return up == nil })
}
