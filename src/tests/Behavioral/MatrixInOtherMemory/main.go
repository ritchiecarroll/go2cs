// An array of arrays in memory that no variable of its type has: in a struct laid over a []uint64, and over a plain array of numbers.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type cell struct {
	A int32
	B int16
	C [2]uint64
}

type sheet struct {
	H   int16
	Arr [4]cell
	Mat [3][2]int32
	Nam [3]cell
	Z   int64
}

type row [2]int32

const offset = 104 // of Mat

func laid() *sheet {
	b := make([]uint64, 48)
	for i := range b {
		b[i] = uint64(i+1) * 0x0101010101010101
	}
	return (*sheet)(unsafe.Pointer(&b[0]))
}

func at(u uintptr) unsafe.Pointer { return unsafe.Pointer(u) }

type way struct {
	name string
	of   func(x *sheet) *[3][2]int32
}

var ways = []way{
	{"reflect", func(x *sheet) *[3][2]int32 {
		return reflect.ValueOf(x).Elem().FieldByName("Mat").Addr().Interface().(*[3][2]int32)
	}},
	{"moved", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(unsafe.Add(unsafe.Pointer(x), offset)) }},
	{"number", func(x *sheet) *[3][2]int32 { return (*[3][2]int32)(at(uintptr(unsafe.Pointer(x)) + offset)) }},
}

func compare(what string, x *sheet, a, b way) {
	p, q := a.of(x), b.of(x)
	same := []any{p == q, any(p) == any(q), map[any]int{p: 1}[q], unsafe.Pointer(p) == unsafe.Pointer(q),
		uintptr(unsafe.Pointer(p)) == uintptr(unsafe.Pointer(q)), uintptr(unsafe.Pointer(p)) - uintptr(unsafe.Pointer(x))}
	p[1][1] = 77
	q[2] = [2]int32{5, 6}
	fmt.Println(what, a.name, b.name, same, *p, q[1][1], p[2] == q[2])
}

func main() {
	for _, a := range ways {
		for _, b := range ways {
			compare("new", laid(), a, b)
		}
	}

	// The same memory asked again and again: an answer could depend on what was asked before.
	x := laid()
	for range 2 {
		for _, a := range ways {
			for _, b := range ways {
				compare("same", x, b, a)
			}
		}
	}

	// A row of it, whole, by its own place.
	for i := range 3 {
		r := (*[2]int32)(unsafe.Add(unsafe.Pointer(x), offset+8*i))
		n := (*row)(unsafe.Add(unsafe.Pointer(x), offset+8*i))
		v := reflect.ValueOf(x).Elem().FieldByName("Mat").Index(i).Addr().Interface().(*[2]int32)
		fmt.Println("row", i, *r, *n, *v, r == v, unsafe.Pointer(r) == unsafe.Pointer(&ways[1].of(x)[i]))
	}

	// The whole, stored and copied.
	m := ways[1].of(x)
	*m = [3][2]int32{{1, 2}, {3, 4}, {5, 6}}
	c := *m
	m[0][0] = 9
	fmt.Println("whole", c, *ways[0].of(x), *ways[2].of(x), len(m), len(m[0]))

	// Numbers as an array of arrays, of two levels and of three.
	n := [12]int32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	two := (*[3][4]int32)(unsafe.Pointer(&n))
	three := (*[2][3][2]int32)(unsafe.Pointer(&n[0]))
	two[2][3] = 100
	three[0][1][0] = 200
	fmt.Println("numbers", *two, *three, n)

	for i, r := range two {
		r[0] = -1
		two[i][1]++
	}
	fmt.Println("ranged", n)
}
