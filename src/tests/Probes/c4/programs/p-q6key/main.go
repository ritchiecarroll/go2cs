package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	fn()
}

type S struct{ g int }

func (s *S) poke() int { s.g++; return 0 }

func main() {
	mm := map[int]int{1: 10, 2: 20}
	k := 1
	setK := func() int { k = 2; return 0 }
	x := mm[k] + setK()
	fmt.Println(x)
	k = 1
	var y int
	y = mm[k] + setK()
	fmt.Println(y)
	k = 1
	if mm[k]+setK() == 10 {
		fmt.Println("ten")
	}
	s := &S{1}
	z := mm[s.g] + s.poke()
	fmt.Println(z)
	try("hdr", func() {
		b := []byte("hello")
		h := (*reflect.SliceHeader)(unsafe.Pointer(&b))
		fmt.Println(h.Len, h.Cap)
		var s2 []byte
		h2 := (*reflect.SliceHeader)(unsafe.Pointer(&s2))
		h2.Data, h2.Len, h2.Cap = h.Data, 3, 3
		fmt.Println(string(s2))
	})
	try("sh", func() {
		b := []byte("hello")
		type sl struct {
			p    unsafe.Pointer
			l, c int
		}
		s := sl{unsafe.Pointer(&b[0]), 3, 5}
		fmt.Println(string(*(*[]byte)(unsafe.Pointer(&s))))
	})
	try("s2b", func() {
		str := string([]byte("abc"))
		b := *(*[]byte)(unsafe.Pointer(&struct { string; Cap int }{str, len(str)}))
		fmt.Println(string(b), len(b))
		fmt.Println(string(unsafe.Slice(unsafe.StringData(str), 2)))
	})
}
