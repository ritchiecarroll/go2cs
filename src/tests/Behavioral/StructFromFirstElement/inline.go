// Structs that hold their arrays in their own bytes, since the program reads them over a []byte. The way to a pointer that
// begins at the same byte passes an array of arrays, which has no pointer of its own there.
package main

import (
	"fmt"
	"unsafe"
)

type inAddr [4]byte
type inRows struct {
	Tab [2]inAddr
	N   uint16
}
type inFrame struct {
	In inRows
	K  inAddr
	M  uint16
}
type inWords struct {
	A, B uint32
	C    uint16
}
type inWord struct{ A uint32 }
type inBytes [4]byte

func inlineAt(x *inFrame) {
	p := &x.In
	o := (*inWords)(unsafe.Pointer(p))
	fmt.Println(o.A, o.B, o.C)
	q := (*inWord)(unsafe.Pointer(p))
	q.A++
	w := (*inBytes)(unsafe.Pointer(p))
	w[1] = 77
	n := uintptr(unsafe.Pointer(p))
	fmt.Println(q.A, *w, x.In.Tab, x.K, x.M, (*inWords)(unsafe.Pointer(p)) == o, n == uintptr(unsafe.Pointer(w)))
	fmt.Println((*inFrame)(unsafe.Pointer(p)) == x, (*inRows)(unsafe.Pointer(o)) == p)
}

func inline() {
	b := make([]byte, 64)
	for i := range b {
		b[i] = byte(i)
	}
	inlineAt((*inFrame)(unsafe.Pointer(&b[0])))
	inlineAt(&inFrame{})
	s := make([]inFrame, 2)
	inlineAt(&s[1])
	type box struct{ O inFrame }
	z := &box{}
	inlineAt(&z.O)
	fmt.Println(b[:20], z.O)
}
