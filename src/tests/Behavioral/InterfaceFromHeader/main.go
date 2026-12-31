// An interface read out of its two words, `*(*any)(unsafe.Pointer(&emptyInterface{typ, ptr}))`, and one stored into them:
// goccy/go-json, reflect2 and other decoders make the interfaces they hand out this way (golib's InterfaceValueBox). The type
// word is an unsafe.Pointer here, a pointer to a struct of the program's own in typed.go; forms.go has the rarer forms.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type plainHeader struct {
	typ unsafe.Pointer
	ptr unsafe.Pointer
}

type plainWords struct{ typ, ptr unsafe.Pointer }

type itabHeader struct {
	itab unsafe.Pointer
	ptr  unsafe.Pointer
}

type item struct {
	A int
	B string
}

func (r *item) String() string { return r.B }

func plainTypeOf(v any) unsafe.Pointer { return (*plainHeader)(unsafe.Pointer(&v)).typ }

func plainMake(t unsafe.Pointer, p unsafe.Pointer) any {
	return *(*any)(unsafe.Pointer(&plainHeader{typ: t, ptr: p}))
}

func plain() {
	r := &item{1, "one"}
	t := plainTypeOf(r)
	try("pointer", func() { v := plainMake(t, unsafe.Pointer(r)); fmt.Println(v.(*item) == r, v) })
	try("var", func() {
		h := plainHeader{t, unsafe.Pointer(r)}
		v := *(*any)(unsafe.Pointer(&h))
		fmt.Println(v.(*item) == r)
	})
	try("words", func() {
		h := plainWords{t, unsafe.Pointer(r)}
		v := *(*interface{})(unsafe.Pointer(&h))
		fmt.Println(v.(*item) == r)
	})
	n := 7
	try("int", func() { fmt.Println(plainMake(plainTypeOf(0), unsafe.Pointer(&n)).(int)) })
	s := []string{"a"}
	try("slice", func() { fmt.Println(plainMake(plainTypeOf(s), unsafe.Pointer(&s)).([]string)) })
	x := item{2, "two"}
	try("struct", func() { fmt.Println(plainMake(plainTypeOf(x), unsafe.Pointer(&x)).(item)) })
	m := map[string]int{"a": 1}
	try("map", func() {
		fmt.Println(plainMake(plainTypeOf(m), *(*unsafe.Pointer)(unsafe.Pointer(&m))).(map[string]int))
	})
	try("nil", func() { fmt.Println(plainMake(nil, nil) == nil) })
	try("nilptr", func() { v := plainMake(t, nil); fmt.Println(v == nil, v.(*item) == nil) })
	try("reflect", func() {
		rt := reflect.TypeOf(r)
		tt := ((*itabHeader)(unsafe.Pointer(&rt)).ptr)
		fmt.Println(tt == t, plainMake(tt, unsafe.Pointer(r)).(*item) == r)
	})
	try("itab", func() {
		var str fmt.Stringer = r
		h := *(*itabHeader)(unsafe.Pointer(&str))
		q := &item{3, "three"}
		h.ptr = unsafe.Pointer(q)
		g := *(*fmt.Stringer)(unsafe.Pointer(&h))
		fmt.Println(g.String(), g.(*item) == q)
	})
	try("itabfrom", func() {
		var str fmt.Stringer = r
		h := (*itabHeader)(unsafe.Pointer(&str))
		q := &item{4, "four"}
		g := *(*fmt.Stringer)(unsafe.Pointer(&itabHeader{h.itab, unsafe.Pointer(q)}))
		fmt.Println(g.String(), g.(*item) == q)
	})
}

func main() {
	plain()
	typed()
	stores()
	forms()
}
