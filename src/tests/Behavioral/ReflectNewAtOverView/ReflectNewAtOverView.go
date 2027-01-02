// A struct over part of a slice, `h := (*header)(unsafe.Pointer(&b[16]))`: reflect.NewAt over h, or over the address of a field of h,
// is a pointer to the slice's memory, as h is. It read zeros, and what was stored through it was lost.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"unsafe"
)

type header struct {
	Kind, Size uint32
	Inner      struct{ A, B uint16 }
	tail       uint32
}

func (h *header) Sum() uint32 { return h.Kind + h.Size }

type pair struct{ A, B uint64 }

// A defined array type: NewAt with it takes its own length of a longer array.
type key [4]byte

func number(b []byte) []byte {
	for i := range b {
		b[i] = byte(i + 1)
	}
	return b
}

func at[T any](p unsafe.Pointer) reflect.Value { return reflect.NewAt(reflect.TypeFor[T](), p) }

func whole(b []byte, h *header) {
	v := at[header](unsafe.Pointer(h))
	fmt.Println("same type", v.Elem().Interface(), v.Interface().(*header) == h, v.UnsafePointer() == unsafe.Pointer(h))

	v.Elem().Field(0).SetUint(7)
	fmt.Println("store", h.Kind, b[16:20])

	h.Size = 9
	fmt.Println("method", v.MethodByName("Sum").Call(nil)[0].Uint(), v.Interface().(*header).Sum())

	err := json.Unmarshal([]byte(`{"Kind":5,"Size":6}`), v.Interface())
	fmt.Println("json", err, h.Kind, h.Size, b[16:24])

	v.Elem().Set(reflect.ValueOf(header{Kind: 1, Size: 2, tail: 3}))
	fmt.Println("set", b[14:34])
	number(b)

	o := at[pair](unsafe.Pointer(h)).Elem()
	o.Field(1).SetUint(4)
	fmt.Println("other type", o.Interface(), h.Inner, h.tail)
	number(b)
}

func fields(b []byte, h *header) {
	// Every field, exported or not, as a comparing or a printing package reads them.
	v := reflect.ValueOf(h).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		fmt.Print(at[byte](unsafe.Pointer(f.UnsafeAddr())).Elem().Uint(), " ", reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().Interface(), " ")
	}
	fmt.Println()

	at[uint16](unsafe.Pointer(&h.Inner.B)).Elem().SetUint(0x0102)
	at[uint32](unsafe.Pointer(&h.tail)).Elem().SetUint(8)
	at[uint32](unsafe.Add(unsafe.Pointer(h), 4)).Elem().SetUint(6)
	fmt.Println("fields", h.Size, h.Inner, h.tail, b[16:32])
	number(b)
}

// kept gives reflect's pointer alone: nothing else holds the slice.
//
//go:noinline
func kept() reflect.Value {
	b := number(make([]byte, 64))
	return at[header](unsafe.Pointer((*header)(unsafe.Pointer(&b[16]))))
}

func arrays(b []byte, h *header) {
	k := at[key](unsafe.Pointer(h)).Elem()
	k.Index(3).SetUint(99)
	fmt.Println("array", k.Len(), k.Interface(), b[16:21])
	number(b)

	long := [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	p := at[key](unsafe.Pointer(&long)).Interface().(*key)
	p[1] = 20
	s := p[:]
	s[2] = 30
	fmt.Println("longer array", *p, len(p), long)
}

func main() {
	b := number(make([]byte, 64))
	h := (*header)(unsafe.Pointer(&b[16]))
	whole(b, h)
	fields(b, h)
	arrays(b, h)

	v := kept()
	for range 5 {
		runtime.GC()
		_ = number(make([]byte, 1<<16))
	}
	v.Elem().Field(1).SetUint(v.Elem().Field(1).Uint() + 1)
	fmt.Println("kept", v.Elem().Interface())
}
