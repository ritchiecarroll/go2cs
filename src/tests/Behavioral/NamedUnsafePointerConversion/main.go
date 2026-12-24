package main

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

// stringptr is a defined type over unsafe.Pointer converted from Go pointers, as
// golang.org/x/tools' internal/event/label stores a string's data pointer.
type stringptr unsafe.Pointer

type ptr = unsafe.Pointer

// otherptr and deepptr convert to and from stringptr; no operator between the three is declared.
type otherptr unsafe.Pointer

type deepptr stringptr

type cell struct{ n int }

func pack(s string) stringptr { return stringptr(unsafe.StringData(s)) }

func unpack(p stringptr, n int) string { return unsafe.String((*byte)(p), n) }

func fromParam(c *cell) stringptr { return stringptr(c) }

func (c *cell) self() stringptr { return stringptr(c) }

func fromLocal() stringptr {
	x := cell{n: 7}
	return stringptr(&x)
}

func fromNew(n int) stringptr { return stringptr(&cell{n: n}) }

var sink [][]byte

func churn() {
	for i := 0; i < 256; i++ {
		sink = append(sink, make([]byte, 4096))
	}
	sink = nil
	runtime.GC()
}

type word uintptr

// wordArm: a number in a defined type over unsafe.Pointer and out of it again, as go.starlark.net's intImpl keeps a small
// integer in its pointer.
func wordArm() {
	small := func(n uintptr) stringptr { return stringptr(n + 8) }
	held := struct{ p stringptr }{small(8)}
	fmt.Println("word", uintptr(held.p), uintptr(held.p)&^3 == 16, word(held.p)+1, uintptr(stringptr(word(3))), uintptr(small(1))-8)
}

func main() {
	fmt.Println(unpack(pack("hello"), 5))

	c := &cell{n: 3}
	fmt.Println((*cell)(fromParam(c)).n, (*cell)(c.self()).n, (*cell)(fromLocal()).n)

	// Retention: each stringptr below is the only reference to what it points at.
	cells := make([]stringptr, 64)
	for i := range cells {
		cells[i] = fromNew(i)
	}
	label := pack(strings.Repeat("ab", 8))
	for i := 0; i < 3; i++ {
		churn()
	}
	sum := 0
	for i, p := range cells {
		if (*cell)(p).n != i {
			fmt.Println("lost", i)
		}
		sum += (*cell)(p).n
	}
	fmt.Println("retained", sum, unpack(label, 16))

	// Controls: unsafe.Pointer itself, an alias of it, and a defined type from an unsafe.Pointer.
	q := stringptr(unsafe.Pointer(c))
	var a ptr = ptr(c)
	fmt.Println((*cell)(q).n, (*cell)(unsafe.Pointer(q)).n, (*cell)(a).n)
	fmt.Println(uintptr(stringptr(c)) == uintptr(unsafe.Pointer(c)), stringptr(c) == q)
	o := otherptr(q)
	d := deepptr(o)
	fmt.Println((*cell)(o).n, (*cell)(d).n, stringptr(d) == q, stringptr(o) == q, unsafe.Pointer(o) == unsafe.Pointer(c))

	wordArm()
	importedArm()
	foreignArm()
	ptrFieldArm()
	namedPtrArm()
}
