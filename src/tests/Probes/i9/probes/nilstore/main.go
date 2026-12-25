package main

import (
	"fmt"
	"unsafe"
)

type holder struct {
	N int
	M map[string]int
}

var globalMap = map[string]int{"a": 1}

func clear(p unsafe.Pointer) { *(*unsafe.Pointer)(p) = nil }

func show(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 120 {
				s = s[:120]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	x := 7
	show("map local, direct", func() any { m := map[string]int{"a": 1}; *(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil; return m == nil })
	show("map local, through a func", func() any { m := map[string]int{"a": 1}; clear(unsafe.Pointer(&m)); return m == nil })
	show("map new(map), through a func", func() any { p := new(map[string]int); *p = map[string]int{"a": 1}; clear(unsafe.Pointer(p)); return *p == nil })
	show("map field, through a func", func() any { h := &holder{1, map[string]int{"a": 1}}; clear(unsafe.Pointer(&h.M)); return h.M == nil })
	show("map field by offset", func() any { h := &holder{1, map[string]int{"a": 1}}; clear(unsafe.Add(unsafe.Pointer(h), unsafe.Offsetof(h.M))); return h.M == nil })
	show("map slice element", func() any { s := []map[string]int{{"a": 1}}; clear(unsafe.Pointer(&s[0])); return s[0] == nil })
	show("map global", func() any { clear(unsafe.Pointer(&globalMap)); return globalMap == nil })
	show("already nil map", func() any { var m map[string]int; clear(unsafe.Pointer(&m)); return m == nil })
	show("chan", func() any { c := make(chan int); clear(unsafe.Pointer(&c)); return c == nil })
	show("func", func() any { f := func() {}; clear(unsafe.Pointer(&f)); return f == nil })
	show("pointer", func() any { p := &x; clear(unsafe.Pointer(&p)); return p == nil })
	show("pointer, direct", func() any { p := &x; *(*unsafe.Pointer)(unsafe.Pointer(&p)) = nil; return p == nil })
	show("map word read: live is non-nil", func() any { m := map[string]int{"a": 1}; return *(*unsafe.Pointer)(unsafe.Pointer(&m)) != nil })
	show("map word copied to another map", func() any {
		a, b := map[string]int{"a": 1}, map[string]int(nil)
		*(*unsafe.Pointer)(unsafe.Pointer(&b)) = *(*unsafe.Pointer)(unsafe.Pointer(&a))
		return b["a"] == 1
	})
}
