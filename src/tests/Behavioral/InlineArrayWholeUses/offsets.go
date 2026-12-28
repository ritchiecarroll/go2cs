package main

import (
	"fmt"
	"unsafe"
)

type plate struct {
	A [3]int32
	N int32
}

type rivet struct {
	N int32
	A [3]int32
}

// hull keeps its arrays outside the struct, since the address of an array of arrays is taken in it; deck holds them inline.
type hull struct {
	Rows [2]plate
	Tail [2]rivet
	Deep [2][2]plate
	X    int32
}

type deck struct {
	H    int32
	Rows [2]plate
	Tail [2]rivet
	Nums [4]int32
	X    int32
}

// base is a pointer to a field, or to the struct itself, and the field's offset in the struct.
type base struct {
	name string
	p    unsafe.Pointer
	off  uintptr
}

func plateWords(p *plate) []*int32 { return []*int32{&p.A[0], &p.A[1], &p.A[2], &p.N} }
func rivetWords(p *rivet) []*int32 { return []*int32{&p.N, &p.A[0], &p.A[1], &p.A[2]} }

func hullWords(o *hull) []*int32 {
	w := append(plateWords(&o.Rows[0]), plateWords(&o.Rows[1])...)
	w = append(append(w, rivetWords(&o.Tail[0])...), rivetWords(&o.Tail[1])...)
	w = append(append(w, plateWords(&o.Deep[0][0])...), plateWords(&o.Deep[0][1])...)
	w = append(append(w, plateWords(&o.Deep[1][0])...), plateWords(&o.Deep[1][1])...)
	return append(w, &o.X)
}

func deckWords(o *deck) []*int32 {
	w := append([]*int32{&o.H}, plateWords(&o.Rows[0])...)
	w = append(append(append(w, plateWords(&o.Rows[1])...), rivetWords(&o.Tail[0])...), rivetWords(&o.Tail[1])...)
	return append(w, &o.Nums[0], &o.Nums[1], &o.Nums[2], &o.Nums[3], &o.X)
}

// offsetTable moves each pointer to each int32 of the struct: the pointer is that int32's, and a load and a store arrive.
func offsetTable(name string, bases []base, words []*int32) {
	for _, b := range bases {
		eq, un, mp, load, store := 0, 0, 0, 0, 0
		for i, w := range words {
			u := unsafe.Add(b.p, i*4-int(b.off))
			p := (*int32)(u)
			if p == w && w == p && map[*int32]bool{w: true}[p] {
				eq++
			}
			if u == unsafe.Pointer(w) && unsafe.Pointer(p) == u {
				un++
			}
			if map[unsafe.Pointer]bool{unsafe.Pointer(w): true}[u] {
				mp++
			}
			*w = int32(1000 + i)
			if *p == int32(1000+i) {
				load++
			}
			*p = int32(-i)
			if *w == int32(-i) {
				store++
			}
		}
		fmt.Println(name, b.name, len(words), "equal", eq, "unsafe", un, "map", mp, "load", load, "store", store)
	}
}

func hullOffsets(name string, o *hull) {
	bases := []base{{"o", unsafe.Pointer(o), 0}, {"Rows", unsafe.Pointer(&o.Rows), unsafe.Offsetof(o.Rows)}, {"Tail", unsafe.Pointer(&o.Tail), unsafe.Offsetof(o.Tail)},
		{"Deep", unsafe.Pointer(&o.Deep), unsafe.Offsetof(o.Deep)}, {"X", unsafe.Pointer(&o.X), unsafe.Offsetof(o.X)}}
	offsetTable(name, bases, hullWords(o))
	for _, b := range bases {
		at := func(off int) unsafe.Pointer { return unsafe.Add(b.p, off-int(b.off)) }
		fmt.Println(name, b.name, (*plate)(at(0)) == &o.Rows[0], (*plate)(at(16)) == &o.Rows[1], (*rivet)(at(32)) == &o.Tail[0], (*rivet)(at(48)) == &o.Tail[1],
			(*plate)(at(64)) == &o.Deep[0][0], (*plate)(at(112)) == &o.Deep[1][1], (*[2]plate)(at(0)) == &o.Rows, (*[2]rivet)(at(32)) == &o.Tail,
			(*[2]plate)(at(96)) == &o.Deep[1], (*[2][2]plate)(at(64)) == &o.Deep, (*[3]int32)(at(52)) == &o.Tail[1].A, (*[3]int32)(at(16)) == &o.Rows[1].A,
			map[*rivet]int{&o.Tail[1]: 1}[(*rivet)(at(48))])
		(*rivet)(at(48)).A[1]++
		(*plate)(at(112)).N++
		*(*rivet)(at(32)) = rivet{1, [3]int32{2, 3, 4}}
		(*[2]plate)(at(0))[1].N++
		fmt.Println(*o)
	}
}

func deckOffsets(name string, o *deck) {
	bases := []base{{"o", unsafe.Pointer(o), 0}, {"Rows", unsafe.Pointer(&o.Rows), unsafe.Offsetof(o.Rows)}, {"Rows1", unsafe.Pointer(&o.Rows[1]), unsafe.Offsetof(o.Rows) + 16},
		{"Tail", unsafe.Pointer(&o.Tail), unsafe.Offsetof(o.Tail)}, {"Nums", unsafe.Pointer(&o.Nums), unsafe.Offsetof(o.Nums)}, {"X", unsafe.Pointer(&o.X), unsafe.Offsetof(o.X)}}
	offsetTable(name, bases, deckWords(o))
	for _, b := range bases {
		at := func(off int) unsafe.Pointer { return unsafe.Add(b.p, off-int(b.off)) }
		rows := (*[2]plate)(at(4))
		nums := (*[4]int32)(at(68))
		fmt.Println(name, b.name, rows == &o.Rows, map[*[2]plate]int{rows: 1}[&o.Rows], map[*[2]plate]int{&o.Rows: 1}[rows], any(rows) == any(&o.Rows),
			nums == &o.Nums, (*[2]rivet)(at(36)) == &o.Tail, (*[3]int32)(at(20)) == &o.Rows[1].A, (*plate)(at(20)) == &o.Rows[1])
		rows[1].N++
		rows[0].A[2]++
		nums[3]++
		fmt.Println(*o)
	}
	first := (*[2]plate)(unsafe.Pointer(&o.Rows[0]))
	fmt.Println(first == &o.Rows, (*[2]plate)(unsafe.Pointer(&o.Rows)) == first, (*[3]int32)(unsafe.Pointer(&o.Rows[1])) == &o.Rows[1].A)
}

var pkgHull hull
var pkgDeck deck

// offsets moves a pointer from each array field over the whole of its struct.
func offsets() {
	var o hull
	hullOffsets("local", &o)
	hullOffsets("new", new(hull))
	hullOffsets("pkg", &pkgHull)
	s := make([]hull, 3)
	hullOffsets("elem", &s[1])
	fmt.Println(s[0], s[2])
	var d deck
	deckOffsets("deck", &d)
	deckOffsets("deck new", new(deck))
	deckOffsets("deck pkg", &pkgDeck)
	t := make([]deck, 3)
	deckOffsets("deck elem", &t[1])
	fmt.Println(t[0], t[2])
}
