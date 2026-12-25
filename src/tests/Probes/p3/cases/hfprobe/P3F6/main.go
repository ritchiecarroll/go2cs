package main

import "fmt"

type row3 [3]int

type holder[B ~[3]int] struct {
	n   int
	row B
}

type grid[A ~[2]B, B ~[3]int] struct {
	a A
}

type plain struct {
	n   int
	row [3]int
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

// a slice cut from the field beforehand is the witness
func fieldS[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 1
	h := holder[B]{row: z0}
	s := h.row[:]
	h.row = z
	s[2] = v
	return fmt.Sprint(h)
}

func wholeStructS[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 3
	h := holder[B]{row: z0}
	k := holder[B]{n: 5, row: z}
	s := h.row[:]
	h = k
	s[2] = v
	return fmt.Sprint(h, k)
}

func sliceElemS[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 4
	ss := []B{z0, z0}
	w := ss[1][:]
	ss[1] = z
	w[2] = v
	return fmt.Sprint(ss)
}

func gridRowS[A ~[2]B, B ~[3]int](v int) string {
	var a0 A
	var z B
	z[0] = 5
	g := grid[A, B]{a: a0}
	w := g.a[1][:]
	g.a[1] = z
	w[2] = v
	return fmt.Sprint(g)
}

// the address alone, with no assignment after it
func fieldAddr[B ~[3]int](v int) string {
	var z0 B
	h := holder[B]{row: z0}
	q := &h.row[2]
	*q = v
	return fmt.Sprint(h)
}

func sliceElemAddr[B ~[3]int](v int) string {
	var z0 B
	ss := []B{z0, z0}
	q := &ss[1][2]
	*q = v
	return fmt.Sprint(ss)
}

// concrete control: the whole struct
func plainWhole(v int) string {
	var h plain
	k := plain{n: 5, row: [3]int{3}}
	s := h.row[:]
	h = k
	s[2] = v
	return fmt.Sprint(h, k)
}

func main() {
	try("field slice", func() string { return fieldS[[3]int](4) + " " + fieldS[row3](41) })
	try("whole struct slice", func() string { return wholeStructS[[3]int](6) + " " + wholeStructS[row3](61) })
	try("slice elem slice", func() string { return sliceElemS[[3]int](7) + " " + sliceElemS[row3](71) })
	try("grid row slice", func() string { return gridRowS[[2][3]int](8) })
	try("field addr", func() string { return fieldAddr[[3]int](9) + " " + fieldAddr[row3](91) })
	try("slice elem addr", func() string { return sliceElemAddr[[3]int](10) + " " + sliceElemAddr[row3](101) })
	try("plain whole", func() string { return plainWhole(11) })
}
