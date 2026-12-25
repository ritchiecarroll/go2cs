package main

import "fmt"

type outer struct{ v int }

func rowAssign[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func rowLit[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1] = B{}
	*p = v
	return a[1][2]
}

func rowSwap[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1], a[0] = a[0], a[1]
	*p = v
	return a[1][2]
}

func rowSlice[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	s := a[1][:]
	a[1] = z
	s[2] = v
	return a[1][2]
}

func rowAddAssign[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	z[2] = 700
	p := &a[1][2]
	a[1] = z
	*p += v
	return a[1][2]
}

func wholeAssign[A ~[2]outer](v int) int {
	var a, z A
	p := &a[1].v
	a = z
	*p = v
	return a[1].v
}

func concrete(v int) int {
	var a [2][3]int
	var z [3]int
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func cswap() [2][3]int {
	var a [2][3]int
	a[0][0], a[1][0] = 1, 2
	a[1], a[0] = a[0], a[1]
	return a
}

func tswap[A ~[2]B, B ~[3]int]() A {
	var a A
	a[0][0], a[1][0] = 1, 2
	a[1], a[0] = a[0], a[1]
	return a
}

type B3 [3]int
type A2 [2]B3

func main() {
	fmt.Println("row assign:", rowAssign[[2][3]int](4), rowAssign[A2](4))
	fmt.Println("row literal:", rowLit[[2][3]int](5))
	fmt.Println("row swap:", rowSwap[[2][3]int](6))
	fmt.Println("row slice:", rowSlice[[2][3]int](7))
	fmt.Println("row add-assign:", rowAddAssign[[2][3]int](407))
	fmt.Println("whole assign:", wholeAssign[[2]outer](4))
	fmt.Println("concrete:", concrete(4))
	fmt.Println("swap values:", cswap(), tswap[[2][3]int](), tswap[A2]())
}
