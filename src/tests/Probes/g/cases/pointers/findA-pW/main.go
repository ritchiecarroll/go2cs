package main

import (
	"fmt"
	"unsafe"
)

type quad [4]byte

func set(p *[4]byte, v [4]byte) { *p = v }

func swap(p, q *[4]byte) { *p, *q = *q, *p }

func sum(a [4]byte) (n int) {
	for _, x := range a {
		n += int(x)
	}
	a[0] = 99
	return n
}

func bump(p *[4]byte) {
	for i := range p {
		p[i]++
	}
}

func main() {
	k := uint64(0x4847464544434241)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	p := (*[4]byte)(b)
	q := (*[4]byte)(unsafe.Pointer(&b[4]))

	set(p, [4]byte{1, 2, 3, 4})
	fmt.Printf("assigned %x\n", k)
	*q = [4]byte{5, 6, 7, 8}
	fmt.Printf("assigned here %x\n", k)
	swap(p, q)
	fmt.Printf("swapped %x\n", k)
	c := *p
	c[0] = 77
	fmt.Printf("copied %x %v\n", k, c)
	fmt.Println("by value", sum(*p), p[0])
	bump(p)
	fmt.Printf("bumped %x\n", k)
	d := (*quad)(b[2:])
	d[1] = 0xee
	*d = quad{9, 9, 9, 9}
	fmt.Printf("defined %x %d\n", k, len(d))
	*p = *q
	fmt.Printf("one from the other %x %v %v\n", k, *p == *q, p == q)
	*p = [4]byte{}
	fmt.Printf("zeroed %x\n", k)
	copy(p[:], "abcd")
	s := struct {
		a *[4]byte
		v [4]byte
	}{p, *p}
	k = 0
	fmt.Println("kept a copy", s.v, *s.a)
	m := map[[4]byte]int{*p: 3}
	k = 7
	fmt.Println("key", m[[4]byte{}], len(m))
	var e any = *p
	k = 8
	fmt.Println("in an interface", e, p[0])
	ch := make(chan [4]byte, 1)
	ch <- *p
	k = 9
	r := <-ch
	fmt.Println("sent", r, p[0])
	arr := [2][4]byte{*p, *q}
	k = 10
	fmt.Println("in an array", arr, *p)
	f := func() [4]byte { return *p }
	g := f()
	k = 11
	fmt.Println("returned", g, *p)
	defer func(v [4]byte) { fmt.Println("deferred", v) }(*p)
	k = 12
	sl := append([][4]byte{}, *p)
	k = 13
	fmt.Println("appended", sl, *p)
}
