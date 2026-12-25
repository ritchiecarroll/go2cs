package main

import "fmt"

func parenElem[A ~[2]B, B ~[3]int](z B) A {
	var a A
	(a[1]) = z
	return a
}

func parenLocal[B ~[3]int](z B) B {
	var row B
	(row) = z
	return row
}

func derefCall[B ~[3]int](z B) B {
	var row B
	pf := func() *B { return &row }
	*pf() = z
	return row
}

func parenTuple[A ~[2]B, B ~[3]int](z B) (A, int) {
	var a A
	var n int
	(a[1]), n = z, 5
	return a, n
}

func main() {
	z := [3]int{1, 2, 3}
	fmt.Println(parenElem[[2][3]int](z))
	fmt.Println(parenLocal(z))
	fmt.Println(derefCall(z))
	fmt.Println(parenTuple[[2][3]int](z))
}
