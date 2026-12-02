package main

import "fmt"

const bias = 1023
const c = 100
const r = 'a'
const f = 4.0
const hi = 1<<63 - 1

type U32 uint32

func main() {
	s := 53
	t := 3
	var u8 uint8 = 1
	var x64 int64 = 1

	// Multiplicative operands with no parentheses: Go binds them tighter than the shift it sits beside.
	fmt.Println(bias*2<<s, bias&7<<t, bias&^1<<t, bias/2<<t, bias%7<<t)

	// Unary operands.
	fmt.Println(-bias<<s, ^bias<<s, +bias<<t, -(bias+1)<<s)

	// Narrow and 32-bit contexts wrap at their width.
	var b uint8 = (c + 100) << t
	var i32 int32 = (bias + 1) << (s - 32)
	fmt.Println(b, u8+(c+100)<<t, i32, (r+1)<<(s-30))

	// Wide contexts.
	var u uint64 = (hi + 1) >> t
	var u32 uint32 = (bias + 1) << (s - 31)
	fmt.Println(u, u32, x64+(bias+1)<<s, (hi+1)>>t > u)

	// A count at or past the width.
	wide := 70
	fmt.Println((bias+1)<<wide, (bias+1)>>wide, -(bias+1)>>wide, uint64((bias+1))<<wide)

	// Literals alone, and a float-valued constant.
	var k int = (f + 1) << t
	fmt.Println((1+2)<<s, k, (1<<3+bias)<<s)

	// The shift as an index, an argument and an operand of further constant arithmetic.
	arr := [64]int{8: 7, 16: 9}
	fmt.Println(arr[(bias-1022)<<t], (bias+1)<<t+bias, len(make([]int, (c-99)<<t)))

	// A named context keeps its own route.
	var n U32 = (bias + 1) << (s - 31)
	fmt.Println(n)
}
