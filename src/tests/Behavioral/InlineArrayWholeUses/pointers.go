package main

import (
	"fmt"
	"unsafe"
)

// cell is converted whole, and pointers to an array are made from the address of its own.
type cell struct {
	Id uint32
	A  [4]uint32
}

type owner struct {
	N uint32
	R cell
}

func cellAt(b []byte) *cell { return (*cell)(unsafe.Pointer(&b[0])) }

func arrayOf(c *cell) *[4]uint32 { return (*[4]uint32)(unsafe.Pointer(&c.A)) }

func total(p *[4]uint32) (t uint32) {
	for _, v := range p {
		t += v
	}

	return t
}

var shared cell

func pointers() {
	_ = cellAt

	cs := make([]cell, 2)
	s := cs[1].A[:]
	p := (*[4]uint32)(unsafe.Pointer(&cs[1].A))
	p[2] = 5
	fmt.Println(*p, s, p[2], len(p), total(p))
	*p = [4]uint32{1, 2, 3, 4}
	fmt.Println(cs, s, *(*[4]uint32)(unsafe.Pointer(&cs[1].A)))

	var ca [2]cell
	s = ca[1].A[:]
	p = (*[4]uint32)(unsafe.Pointer(&ca[1].A))
	p[2] = 6
	fmt.Println(*p, s)

	os := make([]owner, 2)
	s = os[1].R.A[:]
	q := (*[4]uint32)(unsafe.Pointer(&os[1].R.A))
	q[2] = 7
	fmt.Println(*q, s)

	m := map[string]*cell{"k": new(cell)}
	s = m["k"].A[:]
	q = (*[4]uint32)(unsafe.Pointer(&m["k"].A))
	q[2] = 8
	fmt.Println(*q, s)

	c := new(cell)
	p = arrayOf(c)
	p[2] = 9
	fmt.Println(*p, c.A[:], *arrayOf(c), total(arrayOf(c)))

	p = (*[4]uint32)(unsafe.Pointer(&shared.A))
	p[2] = 10
	fmt.Println(*p, shared, *any(p).(*[4]uint32))

	b := (*[16]byte)(unsafe.Pointer(&shared.A))
	b[0] = 200
	fmt.Println(b[0], shared.A[0])
}
