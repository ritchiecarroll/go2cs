package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type UP unsafe.Pointer

type node struct {
	s    string
	next *node
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n9 := 9
	u9 := unsafe.Pointer(&n9)
	try("H1 Convert", func() string {
		v := reflect.ValueOf(u9).Convert(reflect.TypeOf(UP(nil)))
		return fmt.Sprint(v.Kind() == reflect.UnsafePointer)
	})
	try("H2 named value", func() string {
		v := reflect.ValueOf(UP(u9))
		got := v.UnsafePointer()
		return fmt.Sprint(got == u9, " ", *(*int)(got))
	})
	try("H3 named Interface", func() string {
		v := reflect.ValueOf(UP(u9))
		back := v.Interface().(UP)
		return fmt.Sprint(unsafe.Pointer(back) == u9)
	})
	n12 := 12
	u12 := unsafe.Pointer(&n12)
	try("J2a Set", func() string {
		var dst unsafe.Pointer
		reflect.ValueOf(&dst).Elem().Set(reflect.ValueOf(u12))
		return fmt.Sprint(dst == u12)
	})
	try("J2b Zero", func() string {
		z := reflect.Zero(reflect.TypeOf(u12)).UnsafePointer()
		return fmt.Sprint(z == nil)
	})
	try("J2c New", func() string {
		nv := reflect.New(reflect.TypeOf(u12)).Elem()
		return fmt.Sprint(nv.UnsafePointer() == nil)
	})
	try("J2d SetPointer", func() string {
		nv := reflect.New(reflect.TypeOf(u12)).Elem()
		nv.SetPointer(u12)
		return fmt.Sprint(nv.UnsafePointer() == u12, " ", nv.Interface().(unsafe.Pointer) == u12)
	})
	nd := node{s: "s"}
	und := unsafe.Pointer(&nd)
	try("M1 struct", func() string {
		g := reflect.ValueOf(und).UnsafePointer()
		return fmt.Sprint(g == und)
	})
	try("M2 struct read", func() string {
		g := reflect.ValueOf(und).UnsafePointer()
		return fmt.Sprint((*node)(g).s)
	})
	k := 12
	pk := &k
	upk := unsafe.Pointer(&pk)
	try("M3 pointer slot", func() string {
		g2 := reflect.ValueOf(upk).UnsafePointer()
		return fmt.Sprint(g2 == upk)
	})
	try("M4 pointer slot read", func() string {
		g2 := reflect.ValueOf(upk).UnsafePointer()
		return fmt.Sprint(**(**int)(g2))
	})
	try("M5 round trip after token", func() string {
		_ = reflect.ValueOf(und).Pointer()
		q := unsafe.Pointer(uintptr(und))
		return fmt.Sprint(q == und, " ", (*node)(q).s)
	})
}
