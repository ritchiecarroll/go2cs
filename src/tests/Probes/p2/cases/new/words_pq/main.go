package main

import (
	"fmt"
	"unsafe"
)

type rec struct {
	n int
	s string
	b bool
	a any
	m map[string]int
	q *int
	l []int
	i int32
}

func setBool(p unsafe.Pointer)            { *(*bool)(p) = true }
func setString(p unsafe.Pointer, s string) { *(*string)(p) = s }
func setAny(p unsafe.Pointer, a any)       { *(*any)(p) = a }
func setInt32(p unsafe.Pointer, i int32)   { *(*int32)(p) = i }
func getInt(p unsafe.Pointer) int          { return *(*int)(p) }
func getWord(p unsafe.Pointer) unsafe.Pointer {
	return *(*unsafe.Pointer)(p)
}
func typed(p unsafe.Pointer) *string { return (*string)(p) }

func main() {
	var r rec
	r.n = 9
	x := 5
	m := map[string]int{"a": 1}
	r.q = &x
	r.m = m
	base := unsafe.Pointer(&r)
	at := func(off uintptr) unsafe.Pointer { return unsafe.Pointer(uintptr(base) + off) }
	setBool(at(unsafe.Offsetof(r.b)))
	setString(at(unsafe.Offsetof(r.s)), "text")
	setAny(at(unsafe.Offsetof(r.a)), []any{1, "x"})
	setInt32(at(unsafe.Offsetof(r.i)), -7)
	fmt.Println(r.n, r.s, r.b, r.a, r.i)
	fmt.Println(getInt(base), getInt(unsafe.Pointer(&r.n)))
	fmt.Println(getWord(unsafe.Pointer(&r.q)) == unsafe.Pointer(&x), getWord(at(unsafe.Offsetof(r.m))) == *(*unsafe.Pointer)(unsafe.Pointer(&m)))
	*typed(at(unsafe.Offsetof(r.s))) += " more"
	fmt.Println(r.s)
}

func init() {
	type inner struct {
		m map[string]int
		t string
		l []string
	}
	type outer struct {
		p *int
		n int
		i inner
	}
	var o outer
	b := unsafe.Pointer(&o)
	mk := map[string]int{"k": 1}
	*(*unsafe.Pointer)(unsafe.Pointer(uintptr(b) + unsafe.Offsetof(o.i))) = *(*unsafe.Pointer)(unsafe.Pointer(&mk))
	fmt.Println(o.i.m)
	*(*unsafe.Pointer)(b) = unsafe.Pointer(&o.n)
	*o.p = 4
	fmt.Println(o.n, o.i.t == "")
	q := unsafe.Pointer(uintptr(b) + unsafe.Offsetof(o.i))
	*(*string)(unsafe.Pointer(uintptr(q) + 8)) = "deep"
	*(*unsafe.Pointer)(q) = nil
	fmt.Println(o.i.t, o.i.m == nil)
}
