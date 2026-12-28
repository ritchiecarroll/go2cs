package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type numberHeader struct {
	data uintptr
	len  int
	cap  int
}

type int32Pair struct{ a, b int32 }

// Headers whose capacity is larger than the memory behind them, with a length that fits: gjson.GetBytes builds one for each
// string with an escape. Go reads the elements and never looks at the number. No arm prints the capacity of such a slice, which
// is the real one here; "cap first" prints it, since there the memory has room for it.
func capacities() {
	b := []byte("hello")
	b = b[:5:5]
	show("capacity, value", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 8}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("capacity, middle", func() any {
		h := sliceHeader{unsafe.Pointer(&b[2]), 3, 5}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("capacity, shared", func() any {
		h := sliceHeader{unsafe.Pointer(&b[1]), 2, 50}
		s := *(*[]byte)(unsafe.Pointer(&h))
		s[0] = 'E'
		return string(b)
	})
	show("capacity, number", func() any {
		h := numberHeader{uintptr(unsafe.Pointer(&b[0])), 5, 9}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("capacity, reflect", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 4, Cap: 9}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("capacity, string", func() any {
		s := fmt.Sprint("world", len(b))
		h := sliceHeader{unsafe.Pointer(unsafe.StringData(s)), len(s), 40}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("capacity, words", func() any {
		n := []int32{1, 2, 3}
		h := sliceHeader{unsafe.Pointer(&n[0]), 12, 64}
		return *(*[]byte)(unsafe.Pointer(&h))
	})
	show("capacity, structs", func() any {
		n := []int32Pair{{1, 2}, {3, 4}}
		h := sliceHeader{unsafe.Pointer(&n[1]), 1, 4}
		return *(*[]int32Pair)(unsafe.Pointer(&h))
	})
	show("capacity, nil", func() any {
		h := sliceHeader{nil, 0, 4}
		s := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(s == nil, len(s))
	})
	show("capacity, over", func() any {
		var s []byte
		h := (*reflect.SliceHeader)(unsafe.Pointer(&s))
		h.Data = uintptr(unsafe.Pointer(&b[0]))
		h.Len = 5
		h.Cap = 7
		return fmt.Sprint(string(s), len(s), h.Len, h.Cap)
	})
	show("capacity, cap first", func() any {
		s := []byte("abc")
		long := make([]byte, 100)
		copy(long, "0123456789")
		h := (*reflect.SliceHeader)(unsafe.Pointer(&s))
		h.Cap = 100
		h.Data = uintptr(unsafe.Pointer(&long[0]))
		h.Len = 10
		return fmt.Sprint(string(s), len(s), cap(s))
	})
	show("capacity, pointer over", func() any {
		var s []byte
		h := (*sliceHeader)(unsafe.Pointer(&s))
		h.data = unsafe.Pointer(&b[1])
		h.len = 3
		h.cap = 30
		return fmt.Sprint(string(s), len(s), h.cap)
	})
	show("capacity, whole", func() any {
		var s []byte
		*(*sliceHeader)(unsafe.Pointer(&s)) = sliceHeader{unsafe.Pointer(&b[0]), 2, 11}
		return string(s)
	})
}
