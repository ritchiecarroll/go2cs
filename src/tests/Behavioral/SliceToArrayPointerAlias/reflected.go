package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// The same pointers handed to reflect: Slice, Slice3 and Bytes of the array share the slice's storage. The array is a
// window over part of a longer one there, and golib made the slice from a copy of the window, so a write was lost.

func sharesWith(name string, v reflect.Value, at *byte) {
	v.Slice(2, 5).Index(0).SetUint(7)
	fmt.Print(name, " slice ", *at)
	v.Slice3(2, 4, 6).Index(0).SetUint(8)
	fmt.Print(" slice3 ", *at)
	v.Slice(0, v.Len()).Slice(1, 4).Bytes()[1] = 9
	fmt.Print(" bytes of a slice ", *at)
	v.Bytes()[2] = 10
	fmt.Print(" bytes ", *at)
	v.Index(2).SetUint(11)
	fmt.Print(" index ", *at)
	s, t := v.Slice(2, 5), v.Slice3(2, 4, 6)
	*at = 12
	fmt.Println(" read", s.Index(0), t.Index(0), s.Len(), s.Cap(), t.Len(), t.Cap())
}

type wide [8]byte

func reflected() {
	buf := make([]byte, 64)
	sharesWith("conversion", reflect.ValueOf((*[8]byte)(buf[40:])).Elem(), &buf[42])
	sharesWith("unsafe", reflect.ValueOf((*[8]byte)(unsafe.Pointer(&buf[40]))).Elem(), &buf[42])
	sharesWith("first", reflect.ValueOf((*[8]byte)(buf)).Elem(), &buf[2])
	sharesWith("whole", reflect.ValueOf((*[8]byte)(buf[8:16:16])).Elem(), &buf[10])
	sharesWith("defined", reflect.ValueOf((*wide)(buf[20:])).Elem(), &buf[22])
	var arr [64]byte
	sharesWith("array", reflect.ValueOf((*[8]byte)(unsafe.Pointer(&arr[40]))).Elem(), &arr[42])
	var rows [4][8]byte
	sharesWith("row", reflect.ValueOf(&rows[1]).Elem(), &rows[1][2])
	own := new([8]byte)
	sharesWith("own", reflect.ValueOf(own).Elem(), &own[2])

	words := []string{"a", "b", "c", "d", "e"}
	w := reflect.ValueOf((*[3]string)(words[1:])).Elem()
	w.Slice(1, 3).Index(0).SetString("C")
	reflect.Copy(w.Slice(2, 3), reflect.ValueOf([]string{"D", "E"}))
	fmt.Println(words, w.Slice(0, 2), w.Slice(1, 1).Len())

	grown := reflect.Append(w.Slice(0, 3), reflect.ValueOf("x"))
	grown.Index(0).SetString("other")
	fmt.Println(words, grown)

	cells := []cell{{id: 1}, {id: 2}, {id: 3}}
	c := reflect.ValueOf((*[2]cell)(cells[1:])).Elem().Slice(1, 2)
	c.Interface().([]cell)[0].bump()
	c.Index(0).Addr().Interface().(*cell).tag.set(5)
	fmt.Println(cells)

	recovered("reflect slice", func() { reflect.ValueOf((*[8]byte)(buf[40:])).Elem().Slice(2, 9) })
	recovered("reflect slice3", func() { reflect.ValueOf((*[8]byte)(buf[40:])).Elem().Slice3(2, 4, 9) })
}
