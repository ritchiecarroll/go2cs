package main

import "fmt"

type row3 [3]int

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func recvPlain[B ~[3]int](v int) string {
	var row, z B
	z[0] = 1
	p := &row[2]
	ch := make(chan B, 1)
	ch <- z
	row = <-ch
	*p = v
	return fmt.Sprint(row)
}

func recvOk[B ~[3]int](v int) string {
	var row, z B
	z[0] = 1
	ok := false
	p := &row[2]
	ch := make(chan B, 1)
	ch <- z
	row, ok = <-ch
	*p = v
	return fmt.Sprint(row, ok)
}

func mapOk[B ~[3]int](v int) string {
	var row, z B
	z[0] = 2
	ok := false
	m := map[string]B{"k": z}
	p := &row[2]
	row, ok = m["k"]
	*p = v
	return fmt.Sprint(row, ok)
}

func mapPlain[B ~[3]int](v int) string {
	var row, z B
	z[0] = 2
	m := map[string]B{"k": z}
	p := &row[2]
	row = m["k"]
	*p = v
	return fmt.Sprint(row, m["k"])
}

func assertOk[B ~[3]int](v int) string {
	var row, z B
	z[0] = 3
	ok := false
	var x any = z
	p := &row[2]
	row, ok = x.(B)
	*p = v
	return fmt.Sprint(row, ok, x)
}

func assertPlain[B ~[3]int](v int) string {
	var row, z B
	z[0] = 3
	var x any = z
	p := &row[2]
	row = x.(B)
	*p = v
	return fmt.Sprint(row, x)
}

func mk[B ~[3]int](x int) B {
	var z B
	z[0] = x
	return z
}

func callSource[A ~[2]B, B ~[3]int](v int) string {
	var a A
	p := &a[1][2]
	a[1] = mk[B](4)
	*p = v
	return fmt.Sprint(a)
}

func selfAssign[A ~[2]B, B ~[3]int](v int) string {
	var a A
	a[0][0], a[1][0] = 1, 2
	p := &a[0][2]
	a[0] = a[1]
	*p = v
	q := &a[1][1]
	a = a
	*q = v
	return fmt.Sprint(a)
}

func mapElem[B ~[3]int](v int) string {
	var z B
	z[0] = 5
	m := map[string]B{}
	m["k"] = z
	z[1] = v
	return fmt.Sprint(m["k"], z)
}

func main() {
	try("recv plain", func() string { return recvPlain[[3]int](4) + " " + recvPlain[row3](41) })
	try("recv ok", func() string { return recvOk[[3]int](5) + " " + recvOk[row3](51) })
	try("map ok", func() string { return mapOk[[3]int](6) + " " + mapOk[row3](61) })
	try("map plain", func() string { return mapPlain[[3]int](7) + " " + mapPlain[row3](71) })
	try("assert ok", func() string { return assertOk[[3]int](8) + " " + assertOk[row3](81) })
	try("assert plain", func() string { return assertPlain[[3]int](9) + " " + assertPlain[row3](91) })
	try("call source", func() string { return callSource[[2][3]int](10) })
	try("self assign", func() string { return selfAssign[[2][3]int](11) })
	try("map element", func() string { return mapElem[[3]int](12) })
}
