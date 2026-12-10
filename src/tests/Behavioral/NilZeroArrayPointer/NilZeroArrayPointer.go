package main

import "fmt"

// Go 1.17's slice-to-array-pointer conversion of a NIL slice: "if the slice is nil, the result is a nil
// pointer". Only a zero-length target can reach it; a longer target panics on the length first.

type z0 [0]int

type t4 [4]byte

var calls int

func get(nilSlice bool) []int {
	calls++
	if nilSlice {
		return nil
	}
	return []int{}
}

func ptrUnnamed(s []int) *[0]int { return (*[0]int)(s) }

func ptrNamed(s []int) *z0 { return (*z0)(s) }

func main() {
	var nilS []int
	empty := []int{}
	backed := make([]int, 3)

	fmt.Println("unnamed:", ptrUnnamed(nilS) == nil, ptrUnnamed(empty) == nil, ptrUnnamed(backed) == nil)
	fmt.Println("named:", ptrNamed(nilS) == nil, ptrNamed(empty) == nil, ptrNamed(backed) == nil)

	p := (*[0]int)(get(true))
	q := (*[0]int)(get(false))
	fmt.Println("once:", p == nil, q == nil, calls)

	if r := ptrUnnamed(empty); r != nil {
		fmt.Println("empty deref:", len(*r), len(r[:]))
	}

	var named *z0 = ptrNamed(nilS)
	fmt.Println("named var:", named == nil, named != nil)

	fmt.Println("value:", len([0]int(nilS)), len(z0(nilS)), len([0]int(empty)))

	buf := make([]byte, 4)
	w := (*[4]byte)(buf)
	w[0] = 9
	nw := (*t4)(buf)
	nw[1] = 8
	fmt.Println("write-through:", buf[0], buf[1], w == nil, nw == nil)

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		var nb []byte
		_ = (*[4]byte)(nb)
		fmt.Println("not reached")
	}()
}
