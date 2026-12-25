package main

import "fmt"

type D int16
type U uint8

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

const k int32 = 1<<31 - 1
const k8 int8 = 1<<9 >> 3

func main() {
	var a int32 = 0x40000000 << 1 >> 2
	var b int32 = 1 << 31 >> 1
	var c int8 = 100 * 2 / 4
	var d uint8 = 200 * 2 / 4
	var e int16 = 1 << 20 >> 10
	var f int32 = 1 << 40 >> 20
	fmt.Println("q1", a, b, c, d, e, f)
	var g uint16 = 1<<20 - 1<<20 + 5
	var h int32 = 0x7fffffff + 1 - 1
	var i int8 = -200 + 100
	var j uint32 = 1 << 33 >> 2
	var l int8 = 0x4000000000000000 >> 60
	var m int16 = 0x4000000000000000 >> 50
	fmt.Println("q2", g, h, i, j, l, m, k, k8)
	show("q3", int32(1<<31>>1))
	show("q4", int8(0x4000000000000000>>60))
	show("q5", int16(1<<20>>10))
	show("q6", uint8(1<<20>>18))
	var dd D = 1 << 20 >> 10
	var uu U = 1 << 10 >> 4
	show("q7", dd)
	show("q8", uu)
	var n32 int32 = -0x4000000000000000 >> 40
	var n8 int8 = -(1 << 40) >> 36
	var x8 int8 = 0x100 >> 2
	var y8 int8 = 0x1000 / 0x40
	var z8 int8 = 0x1000 % 0x7f
	var w8 int8 = 0x1fff & 0x7f
	fmt.Println("q9", n32, n8, x8, y8, z8, w8)
	const big = 1 << 62
	const neg = -(1 << 62)
	var r1 int8 = big >> 60
	var r2 int16 = neg >> 50
	var r3 int16 = 0x12345678 >> 16
	var r4 uint16 = 0x12345678 >> 16
	var r5 int8 = 0x7F00 >> 8
	var r6 int8 = -0x7F00 >> 8
	var r7 int32 = 0x123456789 >> 32
	var r8 uint8 = big >> 60
	fmt.Println("q11", r1, r2, r3, r4, r5, r6, r7, r8)
	var d2 D = 0x4000000000000000 >> 70
	var d3 D = 0x7F00 >> 40
	var d4 D = 0x12345678 >> 16
	var u2 U = 0x7F00 >> 8
	var e2 int8 = 0x4000000000000000 >> 70
	var e3 int8 = -0x4000000000000000 >> 70
	var e4 int32 = 300 >> 40
	fmt.Println("q12", d2, d3, d4, u2, e2, e3, e4)
	show("q13", int16(0x12345678>>16))
	show("q14", uint16(0x12345678>>16))
	show("q15", int8('\u4e16'>>9))
	show("q16", 0x4000000000000000>>70)
	show("q17", 300>>40)
	var s32 int32 = 3
	fmt.Println("q10", s32+1<<31>>30, s32<<(1<<33>>32), int32(1<<31>>30)+s32)
}
