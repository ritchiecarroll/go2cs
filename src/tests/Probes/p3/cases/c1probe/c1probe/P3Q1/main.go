package main

import (
	"fmt"
	"hash/maphash"
	"reflect"
	"unsafe"
)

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
	n1 := 1
	u1 := unsafe.Pointer(&n1)
	try("A direct", func() string {
		got := reflect.ValueOf(u1).UnsafePointer()
		return fmt.Sprint(got == u1, " ", *(*int)(got))
	})
	n2 := 2
	u2 := unsafe.Pointer(&n2)
	try("B number", func() string {
		x := reflect.ValueOf(u2).Pointer()
		q := unsafe.Pointer(x)
		return fmt.Sprint(q == u2, " ", x == uintptr(u2), " ", *(*int)(q))
	})
	n3 := 3
	u3 := unsafe.Pointer(&n3)
	try("C fmt %p", func() string {
		s := fmt.Sprintf("%p", u3)
		q := unsafe.Pointer(uintptr(u3))
		m := map[unsafe.Pointer]int{u3: 7}
		return fmt.Sprint(len(s) > 2, " ", q == u3, " ", m[q], " ", *(*int)(q))
	})
	n4 := 4
	u4 := unsafe.Pointer(&n4)
	c4 := cell{"x", u4}
	try("D fmt %v", func() string {
		s := fmt.Sprintf("%v", c4)
		q := unsafe.Pointer(uintptr(c4.p))
		return fmt.Sprint(len(s) > 2, " ", q == u4, " ", q == c4.p)
	})
	a5, b5 := 5, 6
	ua, ub := unsafe.Pointer(&a5), unsafe.Pointer(&b5)
	m5 := map[unsafe.Pointer]int{ua: 1, ub: 2}
	try("E fmtsort", func() string {
		s := fmt.Sprint(m5)
		qa := unsafe.Pointer(uintptr(ua))
		return fmt.Sprint(len(s) > 5, " ", qa == ua, " ", m5[qa], " ", qa == ub)
	})
	n7 := 7
	u7 := unsafe.Pointer(&n7)
	seed := maphash.MakeSeed()
	try("F maphash", func() string {
		h1 := maphash.Comparable(seed, u7)
		q := unsafe.Pointer(uintptr(u7))
		h2 := maphash.Comparable(seed, q)
		return fmt.Sprint(h1 == h2, " ", q == u7)
	})
	n8 := 8
	u8 := unsafe.Pointer(&n8)
	w8 := u8
	try("G Equal", func() string {
		e := reflect.ValueOf(u8).Equal(reflect.ValueOf(w8))
		q := unsafe.Pointer(uintptr(u8))
		return fmt.Sprint(e, " ", q == u8)
	})
}
