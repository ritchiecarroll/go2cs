package main

import (
	"fmt"
	"math/bits"
)

func main() {
	var a, b uint8 = 0xF0, 0x3C
	fmt.Println(a&b, a|b, a^b, a&^b, ^a, ^b&a)
	var c, d int16 = -1, 0x0F0F
	fmt.Println(c&d, c|d, c^d, c&^d, ^d)
	var u uint64 = 0x8000000000000001
	fmt.Println(bits.OnesCount64(u), bits.LeadingZeros64(u), bits.TrailingZeros64(u), bits.RotateLeft64(u, 1), bits.Reverse8(1))
	fmt.Println(bits.Len(255), bits.Len8(0), bits.RotateLeft32(1, -1), bits.ReverseBytes16(0x1234))
	hi, lo := bits.Mul64(1<<63, 4)
	fmt.Println(hi, lo)
	sum, carry := bits.Add64(^uint64(0), 1, 0)
	fmt.Println(sum, carry)
	q, r := bits.Div64(1, 0, 3)
	fmt.Println(q, r)
	var x int32 = -8
	fmt.Println(x>>1, uint32(x)>>1, x&^7)
}
