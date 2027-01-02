package main

import (
	"fmt"
	"unsafe"
)

// Arrays of structs with arrays, one in the other. A place in such a variable has one number and is one pointer, however deep it
// lies, by whichever way the pointer to it was made, and whatever was asked before.
type cell struct {
	a [3]int32
	n int32
}

type mid struct {
	g int32
	c [2]cell
	h int64
}

type outer struct {
	s   string
	x   int32
	arr [2]mid
	t   [2]cell
	z   int64
}

// The same with no reference in it.
type flat struct {
	x    int32
	rows [2]cell
	y    int64
	tail [2]mid
	z    int32
}

type place struct {
	name string
	off  uintptr
	at   func(o *outer) unsafe.Pointer
	is   func(p unsafe.Pointer, o *outer) bool
}

var places = []place{
	{"o", 0, func(o *outer) unsafe.Pointer { return unsafe.Pointer(o) }, func(p unsafe.Pointer, o *outer) bool { return (*outer)(p) == o }},
	{"x", 16, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.x) }, func(p unsafe.Pointer, o *outer) bool { return (*int32)(p) == &o.x }},
	{"arr", 24, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr) }, func(p unsafe.Pointer, o *outer) bool { return (*[2]mid)(p) == &o.arr }},
	{"arr[1]", 72, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr[1]) }, func(p unsafe.Pointer, o *outer) bool { return (*mid)(p) == &o.arr[1] }},
	{"arr[0].c[1]", 44, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr[0].c[1]) }, func(p unsafe.Pointer, o *outer) bool { return (*cell)(p) == &o.arr[0].c[1] }},
	{"arr[1].c", 76, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr[1].c) }, func(p unsafe.Pointer, o *outer) bool { return (*[2]cell)(p) == &o.arr[1].c }},
	{"arr[1].c[1].n", 104, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr[1].c[1].n) }, func(p unsafe.Pointer, o *outer) bool { return (*int32)(p) == &o.arr[1].c[1].n }},
	{"arr[1].h", 112, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.arr[1].h) }, func(p unsafe.Pointer, o *outer) bool { return (*int64)(p) == &o.arr[1].h }},
	{"t[0]", 120, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.t[0]) }, func(p unsafe.Pointer, o *outer) bool { return (*cell)(p) == &o.t[0] }},
	{"t[1].n", 148, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.t[1].n) }, func(p unsafe.Pointer, o *outer) bool { return (*int32)(p) == &o.t[1].n }},
	{"z", 152, func(o *outer) unsafe.Pointer { return unsafe.Pointer(&o.z) }, func(p unsafe.Pointer, o *outer) bool { return (*int64)(p) == &o.z }},
}

// anyOrder asks, of a new variable each time, every question about every two places, in an order of its own.
func anyOrder(title string, rounds int, fresh func(i int) *outer) {
	seed, asked, wrong := uint32(1), 0, 0
	for round := range rounds {
		o := fresh(round)
		order := make([]int, len(places)*len(places)*5)
		for i := range order {
			seed ^= seed << 13
			seed ^= seed >> 17
			seed ^= seed << 5
			j := int(seed % uint32(i+1))
			order[i], order[j] = order[j], i
		}
		for _, k := range order {
			a, b := places[k/5%len(places)], places[k/5/len(places)]
			right := false
			switch d := int(b.off) - int(a.off); k % 5 {
			case 0:
				right = uintptr(b.at(o))-uintptr(a.at(o)) == b.off-a.off
			case 1:
				right = unsafe.Add(a.at(o), d) == b.at(o)
			case 2:
				right = unsafe.Add(unsafe.Add(a.at(o), d), -d) == a.at(o)
			case 3:
				right = b.is(unsafe.Add(a.at(o), d), o)
			case 4:
				right = b.is(unsafe.Pointer(uintptr(a.at(o))+uintptr(d)), o)
			}
			asked++
			if !right {
				if wrong++; wrong == 1 {
					fmt.Println(title, "round", round, "question", k%5, a.name, b.name)
				}
			}
		}
	}
	fmt.Println(title, asked, "asked", wrong, "wrong")
}

var packageOuter [8]outer

func nestedTables() {
	anyOrder("nested new", 8, func(int) *outer { return new(outer) })
	anyOrder("nested var", 8, func(int) *outer { var o outer; return &o })
	anyOrder("nested element", 8, func(int) *outer { return &make([]outer, 3)[1] })
	anyOrder("nested package", 8, func(i int) *outer { return &packageOuter[i] })

	// Out of the array and back, with nothing asked before.
	for i, f := range []func(o *numbers) bool{
		func(o *numbers) bool { p := unsafe.Pointer(&o.rows[1]); return unsafe.Add(unsafe.Add(p, 16), -16) == p },
		func(o *numbers) bool { p := unsafe.Pointer(&o.rows[0]); return unsafe.Add(unsafe.Add(p, 32), -32) == p },
		func(o *numbers) bool { p := unsafe.Pointer(&o.tail[0]); return unsafe.Add(unsafe.Add(p, -16), 16) == p },
	} {
		fmt.Println("out and back", i, f(new(numbers)))
	}

	// An element that the variable has twice, and what is in it, with the array's number asked first and last.
	type holder struct {
		s   string
		arr [2]flat
	}
	var h holder
	fmt.Println("elements", num(&h.arr[1])-num(&h), num(&h.arr[1].rows)-num(&h.arr[1]), num(&h.arr[1].tail[1])-num(&h.arr[0]), num(&h.arr[1].rows[1].n)-num(&h.arr[1]))
	k := new(holder)
	fmt.Println("elements", num(&k.arr[1].rows[1].n)-num(&k.arr[1]), num(&k.arr[1].rows)-num(&k.arr[1]), num(&k.arr[1])-num(k))

	// The same variable through a slice of its array, whose own number was asked before.
	q := new(holder)
	tail := num(&q.arr[0].tail)
	s := q.arr[0].tail[:]
	fmt.Println("slice", num(&s[1])-tail, unsafe.Pointer(&s[1]) == unsafe.Pointer(&q.arr[0].tail[1]), &s[1] == &q.arr[0].tail[1])
}
