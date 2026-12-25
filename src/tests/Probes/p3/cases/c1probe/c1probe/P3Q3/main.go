package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type pair struct{ a, b int64 }

type node struct {
	s    string
	next *int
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
	p := pair{1, 2}
	ub := unsafe.Pointer(&p.b)
	ua := unsafe.Add(unsafe.Pointer(&p), 8)
	try("K interior", func() string {
		g1 := reflect.ValueOf(ub).UnsafePointer()
		g2 := reflect.ValueOf(ua).UnsafePointer()
		return fmt.Sprint(g1 == ub, " ", g2 == ua, " ", g1 == g2, " ", ua == ub, " ", *(*int64)(g1), " ", *(*int64)(g2))
	})
	arr := [3]int32{1, 2, 3}
	u0 := unsafe.Pointer(&arr[0])
	e1 := unsafe.Pointer(&arr[1])
	try("L elements", func() string {
		g0 := reflect.ValueOf(u0).UnsafePointer()
		g1 := reflect.ValueOf(e1).UnsafePointer()
		return fmt.Sprint(g0 == u0, " ", g1 == e1, " ", g0 == g1, " ", g0 == unsafe.Pointer(&arr), " ", *(*int32)(g1))
	})
	nd := node{s: "s"}
	und := unsafe.Pointer(&nd)
	k := 12
	pk := &k
	upk := unsafe.Pointer(&pk)
	try("M reference-bearing", func() string {
		g := reflect.ValueOf(und).UnsafePointer()
		g2 := reflect.ValueOf(upk).UnsafePointer()
		return fmt.Sprint(g == und, " ", (*node)(g).s, " ", g2 == upk, " ", **(**int)(g2))
	})
	var z unsafe.Pointer
	try("N nil", func() string {
		g := reflect.ValueOf(z).UnsafePointer()
		return fmt.Sprint(g == nil, " ", g == z, " ", reflect.ValueOf(z).Pointer())
	})
	n13 := 13
	u13 := unsafe.Pointer(&n13)
	try("O twice", func() string {
		g1 := reflect.ValueOf(u13).UnsafePointer()
		g2 := reflect.ValueOf(u13).UnsafePointer()
		g3 := reflect.ValueOf(&n13).UnsafePointer()
		return fmt.Sprint(g1 == g2, " ", g3 == u13, " ", g1 == g3, " ", reflect.ValueOf(&n13).Pointer() == reflect.ValueOf(u13).Pointer())
	})
	n14 := 14
	u14 := unsafe.Pointer(&n14)
	try("P write", func() string {
		g := reflect.ValueOf(u14).UnsafePointer()
		*(*int)(g) = 15
		v := reflect.NewAt(reflect.TypeOf(n14), g)
		v.Elem().SetInt(16)
		return fmt.Sprint(n14, " ", v.UnsafePointer() == u14)
	})
}
