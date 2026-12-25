package main

import "fmt"

type row3 [3]int
type rows2 [2]row3

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

// store through a pointer to the whole type parameter array
func derefWhole[A ~[2]B, B ~[3]int](v int) string {
	var a, z A
	z[0][0] = 1
	pa := &a
	q := &a[1][2]
	*pa = z
	*q = v
	return fmt.Sprint(a)
}

// store through a pointer to one row
func derefRow[A ~[2]B, B ~[3]int](v int) string {
	var a A
	var z B
	z[0] = 2
	pr := &a[1]
	q := &a[1][2]
	*pr = z
	*q = v
	return fmt.Sprint(a)
}

func store[B ~[3]int](dst *B, z B) { *dst = z }

func derefParam[A ~[2]B, B ~[3]int](v int) string {
	var a A
	var z B
	z[0] = 3
	q := &a[1][2]
	store(&a[1], z)
	*q = v
	return fmt.Sprint(a)
}

// a slice element
func sliceElem[B ~[3]int](v int) string {
	var z B
	z[0] = 4
	s := make([]B, 2)
	q := &s[1][2]
	s[1] = z
	*q = v
	return fmt.Sprint(s)
}

// the element of a parenthesized location
func parenLhs[A ~[2]B, B ~[3]int](v int) string {
	var a A
	var z B
	z[0] = 5
	q := &a[1][2]
	(a[1]) = z
	*q = v
	return fmt.Sprint(a)
}

// inside a func literal that captures the array
func closure[A ~[2]B, B ~[3]int](v int) string {
	var a A
	var z B
	z[0] = 6
	q := &a[1][2]
	func() { a[1] = z }()
	*q = v
	return fmt.Sprint(a)
}

// whole array from a literal and from a dereference
func wholeLit[A ~[2]B, B ~[3]int](v int) string {
	var a, z A
	z[1][0] = 7
	q := &a[1][2]
	a = A{}
	*q = v
	r := &a[0][1]
	a = *(&z)
	*r = v
	return fmt.Sprint(a)
}

func main() {
	try("deref whole", func() string { return derefWhole[[2][3]int](4) + " " + derefWhole[rows2](41) })
	try("deref row", func() string { return derefRow[[2][3]int](5) + " " + derefRow[rows2](51) })
	try("deref param", func() string { return derefParam[[2][3]int](6) + " " + derefParam[rows2](61) })
	try("slice elem", func() string { return sliceElem[[3]int](7) + " " + sliceElem[row3](71) })
	try("paren lhs", func() string { return parenLhs[[2][3]int](8) })
	try("closure", func() string { return closure[[2][3]int](9) + " " + closure[rows2](91) })
	try("whole literal", func() string { return wholeLit[[2][3]int](10) + " " + wholeLit[rows2](101) })
}
