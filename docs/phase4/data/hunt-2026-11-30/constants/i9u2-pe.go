package main

import "fmt"

const bias = 1023
const c = 100
const hi = 1<<63 - 1
const bigc = 1 << 40

func main() {
	s := 53
	t := 7
	wide := 70

	// A count the converter can bound keeps the native shift.
	fmt.Println(bias*2<<(t&3), bias&7<<(t&3), bias/2<<(t&3), bias%7<<(t&3))
	fmt.Println(-bias<<(t&3), ^bias<<(t&3), (bias+1)<<(t&3), (bigc+1)<<(t&15))
	var b uint8 = (c + 100) << (t & 3)
	var u uint64 = (hi + 1) >> (t & 3)
	fmt.Println(b, u)

	// A conversion of a constant, shifted by a count at or past the width.
	fmt.Println(uint64(1)<<wide, uint64(bias)<<wide, uint64(bias+1)<<wide, int64(bias)<<wide, uint8(c)<<(t+1))

	// Literals alone.
	x := (4 - 1) << s
	var q int64 = (1 + 2) << s
	var q8 uint8 = (100 + 100) << (t - 4)
	fmt.Println(3<<s, (1+2)<<s, (1<<3|1)<<s, x, q, q8)

	// A unary plus on a constant past 32 bits.
	v := +bigc
	fmt.Println(v, +bigc<<(t&3), +bigc<<t)
}
