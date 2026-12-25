package main

import (
	"fmt"
	"unsafe"
)

type raw []byte
type name string
type h struct {
	b []byte
	r raw
}

func str(p unsafe.Pointer) string { return *(*string)(p) }
func nam(p unsafe.Pointer) name   { return *(*name)(p) }
func byt(p unsafe.Pointer) []byte { return *(*[]byte)(p) }
func try(f func()) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if len(s) > 90 {
				s = s[:90]
			}
			fmt.Println("panic:", s)
		}
	}()
	f()
}

func main() {
	b := []byte("hello")
	r := raw("raw")
	s := "string"
	x := &h{[]byte("field"), raw("fr")}
	try(func() { fmt.Println("direct", *(*string)(unsafe.Pointer(&b))) })
	try(func() { fmt.Println("param", str(unsafe.Pointer(&b))) })
	try(func() { fmt.Println("sub", func() string { q := b[1:3]; return str(unsafe.Pointer(&q)) }()) })
	try(func() { fmt.Println("raw", str(unsafe.Pointer(&r)), nam(unsafe.Pointer(&r))) })
	try(func() { fmt.Println("field", str(unsafe.Pointer(&x.b)), str(unsafe.Pointer(&x.r))) })
	try(func() { fmt.Println("rawbytes", len(byt(unsafe.Pointer(&r)))) })
	try(func() { fmt.Println("str as bytes", len(byt(unsafe.Pointer(&s)))) })
	try(func() { v := str(unsafe.Pointer(&b)); b[0] = 'J'; fmt.Println("shared", v) })
	try(func() { e := [][]byte{b, x.b}; fmt.Println("elem", str(unsafe.Pointer(&e[1]))) })
	try(func() { var n []byte; fmt.Println("nil", str(unsafe.Pointer(&n)) == "") })
}
