package main

import (
	"fmt"
	"unsafe"
)

type words struct{ w0, w1, w2, w3 uint64 }

// rs holds a reference and its field w is a struct of scalars: the field's bytes are inside rs itself.
type rs struct {
	w    words
	name string
}

func mix(a *[4]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i) + 1
	}
}

func twice(a *[4]uint64) {
	mix(a)
	mix(a)
}

func sum(a *[4]uint64) uint64 {
	var s uint64
	for _, x := range a {
		s += x
	}
	return s
}

func live(a *[4]uint64) uint64 {
	var s uint64
	for i, x := range a {
		if i+1 < len(a) {
			a[i+1] += x
		}
		s += x
	}
	return s
}

func copied(a *[4]uint64) uint64 {
	var s uint64
	for i, x := range *a {
		if i+1 < len(a) {
			a[i+1] += x
		}
		s += x
	}
	return s
}

func load(a *[4]uint64) [4]uint64 { return *a }

func store(a *[4]uint64, v [4]uint64) { *a = v }

func get(a *[4]uint64, i int) (v uint64, err any) {
	defer func() { err = recover() }()
	v = a[i]
	return
}

func ops(a *[4]uint64) {
	a[0], a[1] = a[1], a[0]
	a[2]++
	a[3] ^= a[2]
}

func win(a *[4]uint64) []uint64 { return a[1:3] }

func addr(a *[4]uint64) *uint64 { return &a[2] }

func run(tag string, a *[4]uint64, slices bool) {
	twice(a)
	fmt.Println(tag, sum(a), a[0], a[3], a == nil)
	fmt.Println(live(a), copied(a), load(a))
	store(a, [4]uint64{1, 2, 3, 4})
	ops(a)
	fmt.Println(load(a))
	fmt.Println(get(a, 3))
	fmt.Println(get(a, 4))
	if slices {
		s := win(a)
		s[0] = 70
		p := addr(a)
		*p = 80
		fmt.Println(a[1], a[2], len(s), cap(s))
	}
}

func main() {
	var m [4]uint64
	run("plain", &m, true)
	r := &rs{name: "r"}
	run("view", (*[4]uint64)(unsafe.Pointer(&r.w)), false)
	fmt.Println(r.name, r.w.w0, r.w.w1, r.w.w2, r.w.w3)
}
