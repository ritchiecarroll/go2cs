package main

import (
	"fmt"
	"unsafe"
)

// frame is walked by pointer steps, from an array field to the field beside it and back.
type frame struct {
	n    uint32
	mac  [6]byte
	seq  [2]uint16
	tail uint32
}

type framed struct {
	name string
	k    frame
	next *framed
}

func words(k *frame) []uint32 { return unsafe.Slice((*uint32)(unsafe.Pointer(k)), 5) }

func steps(title string, k *frame) {
	p, mac, m0, seq, tail := unsafe.Pointer(k), unsafe.Pointer(&k.mac), unsafe.Pointer(&k.mac[0]), unsafe.Pointer(&k.seq), unsafe.Pointer(&k.tail)
	e := unsafe.Pointer(&k.mac[1:][0])
	fmt.Println(title, unsafe.Add(p, 4) == mac, unsafe.Add(mac, -4) == p, unsafe.Add(mac, 6) == seq, unsafe.Add(m0, 6) == seq, unsafe.Add(seq, 6) == tail, unsafe.Add(e, 5) == seq, unsafe.Add(tail, -12) == m0)
	m := map[unsafe.Pointer]string{p: "p", mac: "mac", seq: "seq", tail: "tail"}
	fmt.Println(title, m[unsafe.Add(mac, 6)], m[unsafe.Add(m0, -4)], m[unsafe.Add(e, 11)], m[unsafe.Add(seq, -6)], m[unsafe.Add(tail, -16)])
	*(*uint32)(unsafe.Add(mac, 12)) = 99
	*(*uint16)(unsafe.Add(e, 5)) = 77
	fmt.Println(title, k.tail, k.seq)
}

func stepped() {
	var k frame
	words(&k)[0] = 7
	steps("var", &k)
	steps("new", &frame{})
	ks := make([]frame, 3)
	steps("element", &ks[1])
	fmt.Println(ks)
	w := &framed{name: "w"}
	steps("field", &w.k)
	ws := make([]framed, 2)
	steps("elemfield", &ws[1].k)
	fmt.Println(ws[1].k, ws[0].k)
}
