package main

import "fmt"

const bias = 1023
const big = 1 << 62

func main() {
	s := 53
	t := 7

	// Multiplicative operands with no parentheses and a bounded count.
	fmt.Println(2*bias<<(t&3), bias*bias<<(t&3), big*4/8<<(t&3), 7%bias<<(t&3))
	var u uint64 = bias * bias << (t & 3)
	var u8 uint8 = bias / 8 * 2 << (t & 3)
	fmt.Println(u, u8)

	// The same with an unbounded count.
	fmt.Println(2*bias<<t, bias*bias<<t, big*4/8<<t)

	// Literal-only operands in wide contexts.
	var x uint64 = 1 << 60
	var y int64 = 1
	fmt.Println(x|(1<<4-1)<<s, y|(1+2)<<s, x&^((1<<4-1)<<(s+7)), uint32(y)|(1+2)<<(s-24))
	fmt.Println((1<<4-1)<<(s&63), (1+2)<<(s&63))
}
