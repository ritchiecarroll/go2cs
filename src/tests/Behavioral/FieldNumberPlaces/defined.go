package main

import (
	"fmt"
	"unsafe"
)

// Arrays of a defined type in a struct: the way out of one to the field beside it, and to the array around an element.
type point struct {
	x uint32
	y int64
}

type pair [2]point

type table [2][3]point

type defined struct {
	name  string
	first [2]point
	in    struct {
		w     float32
		bytes [5][3]int8
		pts   pair
	}
	tab table
	end uint32
}

func onePlace[T comparable](title string, p, q *T, one T) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(title, "stopped:", e)
		}
	}()
	byP, byQ := map[*T]int{p: 1}, map[any]int{q: 1}
	*q = one
	fmt.Println(title, p == q, unsafe.Pointer(p) == unsafe.Pointer(q), byP[q], byQ[p], *p == one)
}

func definedArrays() {
	fmt.Println("arrays of a defined type")
	d := &make([]defined, 3)[1]
	const in = unsafe.Offsetof(d.in)
	pts, first, tab := in+unsafe.Offsetof(d.in.pts), unsafe.Offsetof(d.first), unsafe.Offsetof(d.tab)
	from := unsafe.Pointer(&d.in.pts[0].x)
	onePlace("first[1].x from pts[0].x", &d.first[1].x, (*uint32)(unsafe.Add(from, int(first)+16-int(pts))), 7)
	onePlace("bytes[1][2] from pts[1].y", &d.in.bytes[1][2], (*int8)(unsafe.Add(unsafe.Pointer(&d.in.pts[1].y), int(in)+4+5-int(pts)-24)), 5)
	onePlace("end from tab[1][2].x", &d.end, (*uint32)(unsafe.Add(unsafe.Pointer(&d.tab[1][2].x), 16)), 9)
	onePlace("pts from pts[1].y", &d.in.pts, (*pair)(unsafe.Add(unsafe.Pointer(&d.in.pts[1].y), -24)), pair{{1, 2}, {3, 4}})
	onePlace("tab from tab[0][1].y", &d.tab, (*table)(unsafe.Add(unsafe.Pointer(&d.tab[0][1].y), -24)), table{{{1, 2}}, {{3, 4}}})
	onePlace("tab from d", &d.tab, (*table)(unsafe.Add(unsafe.Pointer(d), tab)), table{{{5, 6}}, {{7, 8}}})
	onePlace("tab[1] from tab[0][2]", &d.tab[1], (*[3]point)(unsafe.Add(unsafe.Pointer(&d.tab[0][2]), 16)), [3]point{{9, 9}})
	fmt.Println(*d)
}
