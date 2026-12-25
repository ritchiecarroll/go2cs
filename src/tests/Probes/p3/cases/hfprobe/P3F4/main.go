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

// a field of a generic struct
func field[B ~[3]int](v int) string {
	var h holder[B]
	var z B
	z[0] = 1
	q := &h.row[2]
	h.row = z
	*q = v
	return fmt.Sprint(h)
}

// through a pointer to the struct
func fieldPtr[B ~[3]int](v int) string {
	h := &holder[B]{}
	var z B
	z[0] = 2
	q := &h.row[2]
	h.row = z
	*q = v
	return fmt.Sprint(*h)
}

// the whole generic struct
func wholeStruct[B ~[3]int](v int) string {
	var h, k holder[B]
	k.n, k.row[0] = 5, 3
	q := &h.row[2]
	h = k
	*q = v
	return fmt.Sprint(h, k)
}

// a row inside a struct field
func gridRow[A ~[2]B, B ~[3]int](v int) string {
	var g grid[A, B]
	var z B
	z[0] = 4
	q := &g.a[1][2]
	g.a[1] = z
	*q = v
	return fmt.Sprint(g)
}

// concrete controls beside the type parameter forms
func concreteRange(v int) string {
	a := [2][3]int{{1}, {2}}
	var row [3]int
	p := &row[2]
	for _, row = range a {
		*p += v
	}
	return fmt.Sprint(row)
}

func concreteNamed(v int) (r [3]int) {
	p := &r[2]
	defer func() { *p = v }()
	z := [3]int{1}
	return z
}

func concreteTuple(v int) string {
	var a [2][3]int
	z := [3]int{9}
	n := 0
	p := &a[1][2]
	a[1], n = z, 5
	*p = v
	return fmt.Sprint(a[1], n)
}

func main() {
	try("field", func() string { return field[[3]int](4) + " " + field[row3](41) })
	try("field ptr", func() string { return fieldPtr[[3]int](5) + " " + fieldPtr[row3](51) })
	try("whole struct", func() string { return wholeStruct[[3]int](6) + " " + wholeStruct[row3](61) })
	try("grid row", func() string { return gridRow[[2][3]int](7) })
	try("concrete range", func() string { return concreteRange(8) })
	try("concrete named", func() string { return fmt.Sprint(concreteNamed(9)) })
	try("concrete tuple", func() string { return concreteTuple(10) })
}
