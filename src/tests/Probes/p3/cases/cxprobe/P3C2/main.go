package main

import "fmt"

const big = 1 << 100
const k64 = 1 << 64

var min int64 = -(1 << 63)
var h uint64 = 0xffffffff * 0xffffffff
var sum uint64 = 4000000000 + 4000000000
var x uint32 = (1 << 64) >> 40
var fl = 1.0 << 3
var m2 int64 = -1 << 63
var top uint64 = 1<<64 - 1
var topu uint = 1<<64 - 1
var i64max int64 = 1<<63 - 1
var prod int64 = 3000000000 * 3
var u32 uint32 = 1<<32 - 1
var mixed uint64 = 1<<63 + 1<<62
var negs int32 = -(1 << 31)
var d uint64 = (1 << 70) / (1 << 10)
var fbig float64 = 1 << 100
var u16 uint16 = (1 << 20) >> 5
var sh8 uint8 = 1.0 << 3

func main() {
	fmt.Println("c1", min, h, sum, x, fl)
	fmt.Println("c2", m2, top, topu, i64max, prod, u32, mixed, negs, d, fbig, u16, sh8)
	fmt.Println("b1", (1<<100)>>98, (1<<64)>>60, (1<<64)%1000, (1<<65-1)&0xff)
	fmt.Println("b2", big>>98, k64>>60, k64%1000, (k64*2-1)&0xff)
	fmt.Println("b3", (1<<70)/(1<<68), (1<<64)-(1<<64-5), 1<<64>>64, (1<<80)>>70<<2)
	fmt.Println("b4", uint64(1<<64-1), uint64((1<<64)>>1), int64((1<<64)>>2), uint8((1<<100)>>98))
	var u uint64 = 1<<64 - 1
	var v2 = uint64(1<<63) + (1<<64)>>2
	fmt.Println("b5", u, v2)
	fmt.Println("b6", 1.0<<3, 1<<3.0, float64(1<<70>>68))
	const local = (1 << 64) >> 62
	fmt.Println("b7", local, -(1<<64)>>60, ^(1<<64)>>60)
	fmt.Println("b8", (1<<64)/3%7, (1<<64+3)^(1<<64), (1<<64|5)&^(1<<64))
	fmt.Println("b9", 0xffffffff*0xffffffff>>32, 4000000000+4000000000-4000000000)
	fmt.Println("b10", (1<<63)>>62, (1<<62)*4>>62, 1<<63>>1)
}
