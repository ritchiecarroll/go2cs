package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type UP unsafe.Pointer

type cell struct {
	name string
	p    unsafe.Pointer
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n9 := 9
	u9 := unsafe.Pointer(&n9)
	try("H Convert", func() string {
		v := reflect.ValueOf(u9).Convert(reflect.TypeOf(UP(nil)))
		got := v.UnsafePointer()
		back := v.Interface().(UP)
		return fmt.Sprint(got == u9, " ", unsafe.Pointer(back) == u9, " ", *(*int)(got))
	})
	n10 := 10
	u10 := unsafe.Pointer(&n10)
	try("I addressable", func() string {
		v := reflect.ValueOf(&u10).Elem()
		got := v.UnsafePointer()
		pu := (*unsafe.Pointer)(v.Addr().UnsafePointer())
		return fmt.Sprint(got == u10, " ", *pu == u10, " ", pu == &u10, " ", v.Interface().(unsafe.Pointer) == u10)
	})
	n11 := 11
	u11 := unsafe.Pointer(&n11)
	c11 := cell{"x", u11}
	var e11 any = u11
	try("J field", func() string {
		got := reflect.ValueOf(c11).Field(1).UnsafePointer()
		g2 := reflect.ValueOf(&e11).Elem().Elem().UnsafePointer()
		return fmt.Sprint(got == u11, " ", got == c11.p, " ", g2 == u11)
	})
	n12 := 12
	u12 := unsafe.Pointer(&n12)
	try("J2 set", func() string {
		var dst unsafe.Pointer
		reflect.ValueOf(&dst).Elem().Set(reflect.ValueOf(u12))
		z := reflect.Zero(reflect.TypeOf(u12)).UnsafePointer()
		nv := reflect.New(reflect.TypeOf(u12)).Elem()
		nv.SetPointer(u12)
		return fmt.Sprint(dst == u12, " ", z == nil, " ", nv.UnsafePointer() == u12, " ", nv.Interface().(unsafe.Pointer) == u12)
	})
}
