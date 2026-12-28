package main

import (
	"fmt"
	"unsafe"
)

type square struct {
	A [3]int32
	N int32
}

type sheet struct {
	Rows [2]square
	X    int32
}

type book struct {
	H    int64
	Outs [2]sheet
	Tail [2]int32
}

type spot struct {
	name string
	p    unsafe.Pointer
}

func sheetSpots(o *sheet) []spot {
	return []spot{
		{"o", unsafe.Pointer(o)}, {"Rows", unsafe.Pointer(&o.Rows)}, {"R0", unsafe.Pointer(&o.Rows[0])}, {"R0.A", unsafe.Pointer(&o.Rows[0].A)},
		{"R0.A0", unsafe.Pointer(&o.Rows[0].A[0])}, {"R0.A1", unsafe.Pointer(&o.Rows[0].A[1])}, {"R0.N", unsafe.Pointer(&o.Rows[0].N)},
		{"R1", unsafe.Pointer(&o.Rows[1])}, {"R1.A", unsafe.Pointer(&o.Rows[1].A)}, {"R1.A0", unsafe.Pointer(&o.Rows[1].A[0])},
		{"R1.A2", unsafe.Pointer(&o.Rows[1].A[2])}, {"R1.N", unsafe.Pointer(&o.Rows[1].N)}, {"X", unsafe.Pointer(&o.X)},
		{"+0", unsafe.Add(unsafe.Pointer(o), 0)}, {"+4", unsafe.Add(unsafe.Pointer(o), 4)}, {"+12", unsafe.Add(unsafe.Pointer(o), 12)},
		{"+16", unsafe.Add(unsafe.Pointer(o), 16)}, {"+24", unsafe.Add(unsafe.Pointer(o), 24)}, {"+28", unsafe.Add(unsafe.Pointer(o), 28)}, {"+32", unsafe.Add(unsafe.Pointer(o), 32)},
	}
}

func bookSpots(d *book) []spot {
	o := &d.Outs[1]
	return []spot{
		{"d", unsafe.Pointer(d)}, {"H", unsafe.Pointer(&d.H)}, {"Outs", unsafe.Pointer(&d.Outs)}, {"O0", unsafe.Pointer(&d.Outs[0])}, {"O0.R", unsafe.Pointer(&d.Outs[0].Rows)},
		{"O0.R0.A0", unsafe.Pointer(&d.Outs[0].Rows[0].A[0])}, {"O1", unsafe.Pointer(&d.Outs[1])}, {"o1", unsafe.Pointer(o)},
		{"O1.R", unsafe.Pointer(&d.Outs[1].Rows)}, {"o1.R", unsafe.Pointer(&o.Rows)}, {"O1.R1", unsafe.Pointer(&d.Outs[1].Rows[1])}, {"o1.R1", unsafe.Pointer(&o.Rows[1])},
		{"O1.R1.A", unsafe.Pointer(&d.Outs[1].Rows[1].A)}, {"o1.R1.A", unsafe.Pointer(&o.Rows[1].A)}, {"O1.R1.A0", unsafe.Pointer(&d.Outs[1].Rows[1].A[0])},
		{"o1.R1.A2", unsafe.Pointer(&o.Rows[1].A[2])}, {"O1.X", unsafe.Pointer(&d.Outs[1].X)}, {"Tail", unsafe.Pointer(&d.Tail)}, {"T0", unsafe.Pointer(&d.Tail[0])},
		{"+8", unsafe.Add(unsafe.Pointer(d), 8)}, {"+44", unsafe.Add(unsafe.Pointer(d), 44)}, {"+60", unsafe.Add(unsafe.Pointer(d), 60)}, {"+68", unsafe.Add(unsafe.Pointer(d), 68)}, {"+80", unsafe.Add(unsafe.Pointer(d), 80)},
	}
}

func spotTable(name string, places []spot) {
	fmt.Println("==", name)
	base := uintptr(places[0].p)
	for _, a := range places {
		set := map[unsafe.Pointer]bool{a.p: true}
		fmt.Print(a.name, " off=", uintptr(a.p)-base, " eq=")
		for _, b := range places {
			if a.p == b.p {
				fmt.Print(b.name, " ")
			}
			if (a.p == b.p) != (uintptr(a.p) == uintptr(b.p)) {
				fmt.Print("NUM?", b.name, " ")
			}
			if set[b.p] != (a.p == b.p) {
				fmt.Print("MAP?", b.name, " ")
			}
		}
		fmt.Println()
	}
}

func sheetStores(o *sheet) {
	for i, p := range sheetSpots(o) {
		*(*int32)(p.p) += int32(i + 1)
	}
	fmt.Println("stored", *o)
	(*[3]int32)(unsafe.Pointer(&o.Rows[1].A))[1] = 77
	*(*square)(unsafe.Pointer(&o.Rows[0])) = square{[3]int32{5, 6, 7}, 8}
	(*square)(unsafe.Add(unsafe.Pointer(o), 16)).N = 99
	a := &o.Rows[1].A
	a[2] = 55
	for _, p := range sheetSpots(o) {
		fmt.Print(*(*int32)(p.p), " ")
	}
	fmt.Println(*o)
}

func typedSpots(o *sheet) {
	a, b := &o.Rows[1].A, &o.Rows[1].A
	c, d := &o.Rows[1].A[0], &a[0]
	r, s := &o.Rows[1], &o.Rows[1]
	fmt.Println("typed", a == b, c == d, r == s, &r.A == a, &r.A[0] == c, &r.N == &s.N, r == &o.Rows[0])
	fmt.Println("diff", uintptr(unsafe.Pointer(a))-uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(d))-uintptr(unsafe.Pointer(&o.Rows)))
}

var pkgSheet sheet
var pkgBook book

func bookStores(d *book) {
	for i, p := range bookSpots(d) {
		*(*int32)(p.p) += int32(i + 1)
	}
	fmt.Println("stored", *d)
	for _, p := range bookSpots(d) {
		fmt.Print(*(*int32)(p.p), " ")
	}
	fmt.Println()
}

func sheetAll(name string, o *sheet) {
	spotTable(name, sheetSpots(o))
	sheetStores(o)
	typedSpots(o)
}

func casts() {
	var o sheet
	off := func(p unsafe.Pointer) uintptr { return uintptr(p) - uintptr(unsafe.Pointer(&o)) }
	c := (*square)(unsafe.Pointer(&o.Rows[1].A[0]))
	fmt.Println("cast A0", off(unsafe.Pointer(c)), c == &o.Rows[1], unsafe.Pointer(c) == unsafe.Pointer(&o.Rows[1]))
	c.N = 5
	p := unsafe.Add(unsafe.Pointer(&o.Rows[1]), 16)
	fmt.Println("past", off(p), p == unsafe.Pointer(&o.X), (*int32)(p) == &o.X, off(unsafe.Pointer((*int32)(p))))
	*(*int32)(p) = 7
	fmt.Println(o)

	s := make([]square, 2)
	r := (*square)(unsafe.Pointer(&s[1].A[0]))
	fmt.Println(r == &s[1], unsafe.Pointer(r) == unsafe.Pointer(&s[1]), map[*square]int{r: 1}[&s[1]])

	f := (*float32)(unsafe.Pointer(&o.Rows[1].N))
	g := (*float32)(unsafe.Add(unsafe.Pointer(&o), 28))
	fmt.Println(f == g, map[*float32]int{f: 1}[g], map[*float32]int{g: 1}[f], *f == *g)

	h := (*uint32)(unsafe.Pointer(&o.Rows[1].A[2]))
	k := (*uint32)(unsafe.Add(unsafe.Pointer(&o.Rows[1]), 8))
	l := (*uint32)(unsafe.Add(unsafe.Pointer(&o), 24))
	fmt.Println(h == k, k == l, map[*uint32]int{h: 1}[k], map[*uint32]int{l: 1}[h], map[*uint32]int{k: 1}[l])
}

// places prints every pair of places in arrays of structs that hold arrays, as unsafe.Pointer, that Go says are equal, by ==
// and as a map key, over a local, a package variable, a new one, an element, a map's value copied out, and two levels deep.
func places() {
	var o sheet
	sheetAll("local", &o)
	sheetAll("pkg", &pkgSheet)
	sheetAll("new", new(sheet))
	s := make([]sheet, 3)
	sheetAll("elem", &s[1])
	fmt.Println(s)
	m := map[int]sheet{1: o}
	c := m[1]
	sheetAll("map copy", &c)
	fmt.Println(m)
	two := [2]sheet{}
	sheetAll("array elem", &two[1])
	fmt.Println(two)
	var d book
	spotTable("deep local", bookSpots(&d))
	bookStores(&d)
	spotTable("deep pkgSheet", bookSpots(&pkgBook))
	bookStores(&pkgBook)
	ds := make([]book, 2)
	spotTable("deep elem", bookSpots(&ds[1]))
	bookStores(&ds[1])
	sheetAll("deep out", &d.Outs[1])
	fmt.Println(d)
	fmt.Println(unsafe.Pointer(&o) == unsafe.Pointer(&o.Rows[0].A), unsafe.Pointer(&o.Rows) == unsafe.Pointer(&o.Rows[0].A[0]),
		unsafe.Pointer(&o.Rows[1]) == unsafe.Pointer(&o.Rows[1].A), unsafe.Add(unsafe.Pointer(&o), 16) == unsafe.Pointer(&o.Rows[1].A[0]))
	casts()
}
