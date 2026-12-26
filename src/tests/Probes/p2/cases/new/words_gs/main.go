package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type emptyInterface struct{ typ, ptr unsafe.Pointer }

type T struct {
	N int
	S string
	M map[string]int
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 150 {
				s = s[:150]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	f()
}

func word(v any) unsafe.Pointer { return (*emptyInterface)(unsafe.Pointer(&v)).typ }

func main() {
	t := &T{1, "s", map[string]int{"a": 1}}
	try("type of word", func() {
		typ := word(*t)
		fmt.Println("type of word", reflect.TypeOf(*(*any)(unsafe.Pointer(&emptyInterface{typ: typ}))))
	})
	try("any of words", func() {
		v := *(*any)(unsafe.Pointer(&emptyInterface{word(*t), unsafe.Pointer(t)}))
		fmt.Println("any of words", v.(T).S)
	})
	try("any of a map word", func() {
		v := *(*any)(unsafe.Pointer(&emptyInterface{word(t.M), *(*unsafe.Pointer)(unsafe.Pointer(&t.M))}))
		fmt.Println("any of a map word", v.(map[string]int)["a"])
	})
	try("header variable", func() {
		h := emptyInterface{word(t), unsafe.Pointer(t)}
		v := *(*any)(unsafe.Pointer(&h))
		fmt.Println("header variable", v.(*T).N)
	})
	try("any in bytes", func() {
		var v any = t.M
		var buf []byte
		buf = append(buf, unsafe.Slice((*byte)(unsafe.Pointer(&v)), unsafe.Sizeof(v))...)
		w := *(*any)(unsafe.Pointer(&buf[0]))
		fmt.Println("any in bytes", w.(map[string]int)["a"])
	})
	try("string in bytes", func() {
		var buf []byte
		buf = append(buf, unsafe.Slice((*byte)(unsafe.Pointer(&t.S)), unsafe.Sizeof(t.S))...)
		fmt.Println("string in bytes", *(*string)(unsafe.Pointer(&buf[0])))
	})
	try("pointer in a word slice", func() {
		slots := make([]uintptr, 4)
		base := unsafe.Pointer(unsafe.SliceData(slots))
		*(*uintptr)(unsafe.Add(base, 16)) = uintptr(unsafe.Pointer(t))
		p := *(*unsafe.Pointer)(unsafe.Add(base, 16))
		fmt.Println("pointer in a word slice", (*T)(p).S, *(*string)(unsafe.Add(p, unsafe.Offsetof(t.S))))
	})
	try("struct array walk", func() {
		a := []T{{1, "a", nil}, {2, "b", nil}}
		p := uintptr(unsafe.Pointer(&a[0])) + unsafe.Sizeof(a[0])
		fmt.Println("struct array walk", (*T)(unsafe.Pointer(p)).S)
	})
	try("NewAt field", func() {
		f := reflect.NewAt(reflect.TypeOf(""), unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.S)))
		f.Elem().SetString("z")
		fmt.Println("NewAt field", t.S)
	})
}
