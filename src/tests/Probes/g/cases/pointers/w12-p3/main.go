package main

import (
	"fmt"
	"unsafe"
)

type A8 [8]byte

type BP *[8]byte

func plain(s []byte) []byte { return (*[8]byte)(s)[:4] }

func three(s []byte) []byte { return (*[8]byte)(s)[1:3:5] }

func named(s []byte) []byte { return (*A8)(s)[2:4] }

func write(s []byte) { (*[8]byte)(s)[2:6][0] = 99 }

func typedPtr(bp BP) []byte { return (*[8]byte)(bp)[:4] }

func main() {
	s := []byte{0, 1, 2, 3, 4, 5, 6, 7}
	p := plain(s)
	p[0] = 40
	t := three(s)
	t[0] = 41
	n := named(s)
	n[0] = 42
	write(s)
	fmt.Println(s, len(t), cap(t), len(n), cap(n))
	var arr [8]byte
	q := typedPtr(&arr)
	q[1] = 7
	l := bpLow(&arr)
	l[0] = 9
	t3 := bpThree(&arr)
	t3[1] = 8
	fmt.Println(arr, len(l), cap(l), len(t3), cap(t3))
	var a8 A8
	w := namedPtr(&a8)
	w[0] = 5
	fmt.Println(a8, len(w), cap(w))
	var z [8]byte
	k := bpWork(&z)
	k[1] = 3
	nw := namedWork(P2(unsafe.Pointer(&z)), 4)
	nw[0] = 1
	ow := openWork(P2(unsafe.Pointer(&z)))
	ow[3] = 0x0202
	fmt.Println(z, len(k), cap(k))
	bpaProbe()
	bpaOpenProbe()
	bpaOpenWorkaroundProbe()
	derefProbe()
	derefLoop()
}
