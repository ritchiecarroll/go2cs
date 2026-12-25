package main

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

type pair struct{ a, b int }

type hold struct{ arr [4]int }

type perr [2]int

func (p *perr) Error() string { return "perr" }

func show(name string, x, y any) {
	m := map[any]int{x: 1}
	var s sync.Map
	s.Store(x, 1)
	_, ok := s.Load(y)
	sw := "no"
	switch x {
	case y:
		sw = "yes"
	}
	fmt.Println(name, x == y, y == x, m[y], ok, sw)
}

func main() {
	a := [4]int{1, 2, 3, 4}
	t := []int{1, 2, 3, 4}
	h := hold{}
	k := uint64(5)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	g := [2][4]int{}
	v := pair{}

	show("one length", (*[4]int)(a[:]), &a)
	show("two lengths", (*[2]int)(a[:2]), &a)
	show("two windows", (*[2]int)(t[:2]), (*[4]int)(t))
	show("empty and two", (*[0]int)(t[:0]), (*[2]int)(t[:2]))
	show("empty and empty", (*[0]int)(t[:0]), (*[0]int)(t[:0]))
	show("a field", (*[2]int)(h.arr[:2]), &h.arr)
	show("a field, one length", (*[4]int)(h.arr[:]), &h.arr)
	show("a row", (*[2]int)(g[1][:2]), &g[1])
	show("unsafe, two lengths", (*[2]int)(unsafe.Pointer(&a)), &a)
	show("unsafe, from an element", (*[2]int)(unsafe.Pointer(&a[0])), (*[4]int)(unsafe.Pointer(&a[0])))
	show("over a struct", (*[1]int)(unsafe.Pointer(&v)), (*[2]int)(unsafe.Pointer(&v)))
	show("over a struct, one length", (*[2]int)(unsafe.Pointer(&v)), (*[2]int)(unsafe.Pointer(&v)))
	show("over bytes", (*[2]byte)(unsafe.Pointer(&b[0])), (*[4]byte)(unsafe.Pointer(&b[0])))
	show("over bytes, one length", (*[4]byte)(unsafe.Pointer(&b[0])), (*[4]byte)(unsafe.Pointer(&b[0])))
	show("moved", (*[2]int)(unsafe.Add(unsafe.Pointer(&t[1]), -8)), (*[4]int)(t))
	show("moved, one length", (*[4]int)(unsafe.Add(unsafe.Pointer(&t[1]), -8)), (*[4]int)(t))
	show("inner lengths", (*[2][2]int)(unsafe.Pointer(&g)), &g)
	show("inner and outer", (*[1][4]int)(unsafe.Pointer(&g)), &g)
	show("nil of two lengths", (*[2]int)(nil), (*[4]int)(nil))
	show("a big window", (*[1 << 10]int)(unsafe.Pointer(&t[0])), (*[4]int)(t))
	show("zero size", &[2]struct{}{}, &[3]struct{}{})
	e, f := error((*perr)(t[:2])), error((*perr)(t[:2]))
	fmt.Println("errors.Is", errors.Is(e, f), e == f)
}
