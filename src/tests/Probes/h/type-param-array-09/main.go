package main

import "fmt"

func pair[B any](z B) (B, int) { return z, 3 }

func tupleScalar[A ~[2]B, B ~[3]int](z B) (A, int) {
	var a A
	var n int
	a[1], n = z, 5
	return a, n
}

func tupleCall[A ~[2]B, B ~[3]int](z B) (A, int) {
	var a A
	var n int
	a[1], n = pair(z)
	return a, n
}

func redeclare[B ~[3]int](z B) (B, int) {
	var row B
	row, n := z, 1
	return row, n
}

func redeclareCall[B ~[3]int](z B) (B, int) {
	var row B
	row, n := pair(z)
	return row, n
}

func rangeAssign[A ~[2]B, B ~[3]int](a A) B {
	var row B
	var i int
	for i, row = range a {
		_ = i
	}
	return row
}

func namedOne[B ~[3]int](z B) (r B) {
	defer func() { r[0] = 1 }()
	return z
}

func namedTwo[B ~[3]int](z B) (r B, n int) {
	defer func() { r[0] = 1 }()
	return z, 2
}

func selectAssign[B ~[3]int](ch chan B) B {
	var row B
	select {
	case row = <-ch:
	}
	return row
}

func selectAssignOk[B ~[3]int](ch chan B) (B, bool) {
	var row B
	var ok bool
	select {
	case row, ok = <-ch:
	}
	return row, ok
}

func main() {
	z := [3]int{1, 2, 3}
	fmt.Println(tupleScalar[[2][3]int](z))
	fmt.Println(tupleCall[[2][3]int](z))
	fmt.Println(redeclare(z))
	fmt.Println(redeclareCall(z))
	fmt.Println(rangeAssign([2][3]int{z, z}))
	fmt.Println(namedOne(z))
	fmt.Println(namedTwo(z))
	ch := make(chan [3]int, 2)
	ch <- z
	ch <- z
	fmt.Println(selectAssign(ch))
	fmt.Println(selectAssignOk(ch))
}
