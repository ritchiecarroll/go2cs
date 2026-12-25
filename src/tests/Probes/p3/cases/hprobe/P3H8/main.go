package main

// Where the conversion should warn that a header store is lost (W lines), and where it should say nothing (Q lines).

import (
	"fmt"
	"unsafe"

	"go2cs/P3H8/lib"
)

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

// plain has the header's shape and is never laid over a slice.
type plain struct {
	p unsafe.Pointer
	n int
	c int
}

func header(b *[]byte) *sliceHeader { return (*sliceHeader)(unsafe.Pointer(b)) }

func bump(p *int) { *p = 2 }

func read(p *int) int { return *p }

func main() {
	b := []byte("abcd")
	h := header(&b)

	p := &h.Len // W1: stored through below
	*p = 2
	fmt.Println("w1", string(b))

	b = []byte("abcd")
	bump(&header(&b).Len) // W2: stored through in the callee
	fmt.Println("w2", string(b))

	b = []byte("abcd")
	h = header(&b)
	fmt.Println("w3", read(&h.Len), string(b)) // W3: read only; the fold says this warns too

	b = []byte("abcd")
	lh := lib.View(&b)
	q := &lh.Len // W4: the view is made in another package
	*q = 2
	fmt.Println("w4", string(b))

	b = []byte("abcd")
	w := lib.NewWrap(&b)
	w.Len = 2 // W5: promoted through another package's unexported embed
	fmt.Println("w5", string(b))

	b = []byte("abcd")
	h = header(&b)
	for h.Len = range 3 { // W6: does not build, as at the base
	}
	fmt.Println("w6", string(b))

	// Q lines: nothing to warn of.
	x := plain{nil, 4, 4}
	px := &x
	pn := &px.n // Q1: a plain struct, never a view
	*pn = 2
	fmt.Println("q1", x.n)

	b = []byte("abcd")
	h = header(&b)
	h.Len = 2 // Q2: the committed form
	hv := *h  // Q3: a copy of the header, and the address of the copy's field
	pc := &hv.Len
	*pc = 1
	fmt.Println("q2", string(b), hv.Len)

	var val sliceHeader
	pv := &val.Len // Q4: a header value that views nothing
	*pv = 3
	fmt.Println("q4", val.Len)
}
