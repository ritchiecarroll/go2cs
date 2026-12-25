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

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func field[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 1
	h := holder[B]{row: z0}
	q := &h.row[2]
	h.row = z
	*q = v
	return fmt.Sprint(h)
}

func fieldPtr[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 2
	h := &holder[B]{row: z0}
	q := &h.row[2]
	h.row = z
	*q = v
	return fmt.Sprint(*h)
}

func wholeStruct[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 3
	h := holder[B]{row: z0}
	k := holder[B]{n: 5, row: z}
	q := &h.row[2]
	h = k
	*q = v
	return fmt.Sprint(h, k)
}

func sliceElem[B ~[3]int](v int) string {
	var z0, z B
	z[0] = 4
	s := []B{z0, z0}
	q := &s[1][2]
	s[1] = z
	*q = v
	return fmt.Sprint(s)
}

func gridRow[A ~[2]B, B ~[3]int](v int) string {
	var a0 A
	var z B
	z[0] = 5
	g := grid[A, B]{a: a0}
	q := &g.a[1][2]
	g.a[1] = z
	*q = v
	return fmt.Sprint(g)
}

func main() {
	try("field", func() string { return field[[3]int](4) + " " + field[row3](41) })
	try("field ptr", func() string { return fieldPtr[[3]int](5) + " " + fieldPtr[row3](51) })
	try("whole struct", func() string { return wholeStruct[[3]int](6) + " " + wholeStruct[row3](61) })
	try("slice elem", func() string { return sliceElem[[3]int](7) + " " + sliceElem[row3](71) })
	try("grid row", func() string { return gridRow[[2][3]int](8) })
}
