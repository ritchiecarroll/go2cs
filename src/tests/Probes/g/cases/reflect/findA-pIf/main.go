package main

import (
	"fmt"
	"unsafe"
)

type part interface{ mark() }
type a struct{ n int }
type b int

func (*a) mark() {}
func (b) mark()  {}

type s struct {
	pre string
	i   part
	e   any
	m   *s
}

func word(p unsafe.Pointer) unsafe.Pointer { return *(*unsafe.Pointer)(p) }
func words(v *s) (i, e unsafe.Pointer) {
	p := unsafe.Pointer(v)
	return word(unsafe.Add(p, unsafe.Offsetof(v.i))), word(unsafe.Add(p, unsafe.Offsetof(v.e)))
}

func main() {
	x := &a{1}
	all := []*s{{}, {i: x, e: x}, {i: (*a)(nil), e: (*a)(nil)}, {i: b(0), e: 0}, {i: b(3), e: "x"}, {i: &a{2}, e: []int(nil)}}
	for _, v := range all {
		i, e := words(v)
		fmt.Println(i == nil, e == nil)
	}
	i1, e1 := words(all[1])
	i2, e2 := words(all[2])
	i3, e3 := words(all[3])
	i5, _ := words(all[5])
	fmt.Println("one type, one word", i1 == i2, i1 == i5, e1 == e2, i1 == i3, e1 == e3, i1 == e1)
	v := all[1]
	v.i, v.e = nil, nil
	i, e := words(v)
	fmt.Println(i == nil, e == nil)
	var l part = x
	var k any = 5
	var z part
	fmt.Println("variables", *(*unsafe.Pointer)(unsafe.Pointer(&l)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&k)) == nil, *(*unsafe.Pointer)(unsafe.Pointer(&z)) == nil)
	fmt.Println("elements", word(unsafe.Pointer(&[]any{nil, 1}[1])) == nil, word(unsafe.Pointer(&[]part{nil, x}[0])) == nil)
}
