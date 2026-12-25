package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			_, isErr := r.(runtime.Error)
			fmt.Println(name+": panic:", r, isErr)
		}
	}()
	fmt.Println(name+":", f())
}

type four struct{ a, b, c, d uint32 }
type refs struct {
	p *int
	n int
}
type inner struct{ x, y int64 }
type outer struct {
	k  int64
	in inner
}

func nilPtr() unsafe.Pointer { return nil }

func main() {
	try("nil read first", func() string { return fmt.Sprint((*four)(nilPtr()).a) })
	try("nil read", func() string { return fmt.Sprint((*four)(nilPtr()).c) })
	try("nil store", func() string { (*four)(nilPtr()).c = 1; return "stored" })
	try("nil op", func() string { (*four)(nilPtr()).d++; return "stored" })
	try("nil refs read", func() string { return fmt.Sprint((*refs)(nilPtr()).n) })
	try("nil refs pointer", func() string { return fmt.Sprint((*refs)(nilPtr()).p) })
	try("nil nested", func() string { return fmt.Sprint((*outer)(nilPtr()).in.y) })
	try("nil address", func() string { return fmt.Sprint(uintptr(unsafe.Pointer(&(*four)(unsafe.Pointer(uintptr(0))).a)) == 0) })
	try("SliceHeader inline", func() string {
		s := []int{1, 2, 3}
		(*reflect.SliceHeader)(unsafe.Pointer(&s)).Len = 2
		return fmt.Sprint(s, (*reflect.SliceHeader)(unsafe.Pointer(&s)).Len, (*reflect.SliceHeader)(unsafe.Pointer(&s)).Cap)
	})
	try("SliceHeader named", func() string {
		s := []int{1, 2, 3}
		h := (*reflect.SliceHeader)(unsafe.Pointer(&s))
		h.Len = 2
		return fmt.Sprint(s)
	})
	try("StringHeader to bytes", func() string {
		b := []byte("bytes")
		var s string
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Data = (*reflect.SliceHeader)(unsafe.Pointer(&b)).Data
		(*reflect.StringHeader)(unsafe.Pointer(&s)).Len = len(b)
		return s
	})
	try("StringHeader read", func() string {
		s := strings.Repeat("ab", 3)
		return fmt.Sprint((*reflect.StringHeader)(unsafe.Pointer(&s)).Len, (*reflect.StringHeader)(unsafe.Pointer(&s)).Data != 0)
	})
	try("nested native", func() string {
		b := make([]byte, 24)
		(*outer)(unsafe.Pointer(&b[0])).in.y = 7
		(*outer)(unsafe.Pointer(&b[0])).in = inner{(*outer)(unsafe.Pointer(&b[0])).in.y, 8}
		p := &(*outer)(unsafe.Pointer(&b[0])).in.x
		*p++
		return fmt.Sprint(b[8], b[16], (*outer)(unsafe.Pointer(&b[0])).in)
	})
	try("collected", func() string {
		t := 0
		for i := 0; i < 200; i++ {
			b := make([]byte, 4096)
			(*outer)(unsafe.Pointer(&b[8])).k = int64(i)
			if i%20 == 0 {
				runtime.GC()
			}
			t += int((*outer)(unsafe.Pointer(&b[8])).k) + int(b[8]) - int(byte(i))
		}
		return fmt.Sprint(t)
	})
}
