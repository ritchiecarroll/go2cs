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

// tuple, not a swap: one array operand beside a scalar
func tupleRow[A ~[2]B, B ~[3]int](v int) string {
	var a A
	var z B
	z[0] = 9
	n := 0
	p := &a[1][2]
	a[1], n = z, 5
	*p = v
	return fmt.Sprint(a[1], n)
}

// tuple from a call with two results
func pair[B ~[3]int](x int) (B, int) {
	var z B
	z[0] = x
	return z, x + 1
}

func tupleCall[A ~[2]B, B ~[3]int](v int) string {
	var a A
	n := 0
	p := &a[1][2]
	a[1], n = pair[B](3)
	*p = v
	return fmt.Sprint(a[1], n)
}

// := that redeclares an existing array variable beside a new one
func mixedDefine[B ~[3]int](v int) string {
	var row, z B
	z[0] = 7
	p := &row[2]
	row, n := z, 1
	*p = v
	return fmt.Sprint(row, n)
}

// range value bound to an existing variable
func rangeValue[A ~[2]B, B ~[3]int](v int) string {
	var a A
	a[0][0], a[1][0] = 1, 2
	var row B
	p := &row[2]
	i := 0
	for i, row = range a {
		*p += v
	}
	return fmt.Sprint(row, i, a)
}

// range key and value over a slice of rows
func rangeSlice[B ~[3]int](v int) string {
	var x, y B
	x[0], y[0] = 1, 2
	var row B
	s := row[:]
	for _, row = range []B{x, y} {
		s[1] += v
	}
	return fmt.Sprint(row)
}

// named result: return copies into the result a deferred call still writes
func namedResult[B ~[3]int](v int) (r B) {
	p := &r[2]
	defer func() { *p = v }()
	var z B
	z[0] = 1
	return z
}

func namedTwo[B ~[3]int](v int) (r B, n int) {
	p := &r[2]
	defer func() { *p = v }()
	var z B
	z[0] = 1
	return z, 4
}

// select receive into an existing variable
func selectRecv[B ~[3]int](v int) string {
	var row, z B
	z[0] = 8
	p := &row[2]
	ch := make(chan B, 1)
	ch <- z
	select {
	case row = <-ch:
	}
	*p = v
	return fmt.Sprint(row)
}

func selectRecvOk[B ~[3]int](v int) string {
	var row, z B
	z[0] = 8
	ok := false
	p := &row[2]
	ch := make(chan B, 1)
	ch <- z
	select {
	case row, ok = <-ch:
	}
	*p = v
	return fmt.Sprint(row, ok)
}

func main() {
	try("tuple row", func() string { return tupleRow[[2][3]int](4) + " " + tupleRow[rows2](41) })
	try("tuple call", func() string { return tupleCall[[2][3]int](5) + " " + tupleCall[rows2](51) })
	try("mixed define", func() string { return mixedDefine[[3]int](6) + " " + mixedDefine[row3](61) })
	try("range value", func() string { return rangeValue[[2][3]int](7) + " " + rangeValue[rows2](71) })
	try("range slice", func() string { return rangeSlice[[3]int](8) + " " + rangeSlice[row3](81) })
	try("named result", func() string { return fmt.Sprint(namedResult[[3]int](9), namedResult[row3](91)) })
	try("named two", func() string { a, b := namedTwo[[3]int](10); c, d := namedTwo[row3](101); return fmt.Sprint(a, b, c, d) })
	try("select", func() string { return selectRecv[[3]int](11) + " " + selectRecv[row3](111) })
	try("select ok", func() string { return selectRecvOk[[3]int](12) + " " + selectRecvOk[row3](121) })
}
