// Go computes a constant shift exactly, so only the result has to fit the type. Two things went wrong
// in C# without a word from the compiler. A literal wider than the shift's type was cut down to that
// type before it was shifted: `var s int8 = 0x4000000000000000 >> 60` read 0 where Go reads 4. And a
// count that reaches the width C# gives the literal was masked: `300 >> 40` read `300 >> 8`, which is 1,
// where Go reads 0. Such a shift now runs in golib's guard at the width that holds the operand. Beside
// each, the shifts C# computes as Go does, which keep the operator.
package main

import "fmt"

type D int16

type N int64

type M uint32

type F float64

type Size int

const huge Size = 1 << 40

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func main() {
	var i32 int32 = 0x4000000000000000 >> 40
	var s8 int8 = 0x4000000000000000 >> 60
	var s16 int16 = 0x4000000000000000 >> 50
	var r32 int32 = 0x123456789 >> 32
	fmt.Println("w1", i32, s8, s16, r32)
	var j32 int32 = -0x4000000000000000 >> 40
	var t8 int8 = -0x4000000000000000 >> 60
	var e2 int8 = 0x4000000000000000 >> 70
	var e3 int8 = -0x4000000000000000 >> 70
	fmt.Println("w2", j32, t8, e2, e3)
	const big = 1 << 62
	const neg = -(1 << 62)
	var c1 int8 = big >> 60
	var c2 int16 = neg >> 50
	var c3 uint8 = big >> 60
	fmt.Println("w3", c1, c2, c3)
	show("w4", int8(0x4000000000000000>>60))
	var a int = 300 >> 40
	var f float64 = 300 >> 40
	var h D = 0x7F00 >> 40
	var j M = 300 >> 40
	var k N = 300 >> 70
	var l F = 300 >> 33
	var m D = 0x7FFFFFFFFFFFFFFF >> 70
	fmt.Println("w5", a, f, h, j, k, l, m)
	fmt.Println("w6", 300>>40, -300>>40, 300>>32, 1>>32, 0x7fffffff>>33, 0xF0000000>>36)
	x := 300 >> 40
	n := 3
	xs := []int{7, 8}
	fmt.Println("w7", x, xs[300>>40], n+300>>40, (300>>40)+5, 300>>40 == 0)
	show("w8", 300>>40)
	show("w9", (300>>40)+5)
	show("w10", N(300>>40))
	fmt.Println("w11", 0x4000000000000000>>64, -0x4000000000000000>>64, 0xFFFFFFFFFFFFFFFF>>64)
	// A constant sum of narrow conversions, shifted by a count that is not constant, shifts at its own width.
	show("w12", (uint8(200)+uint8(50))<<n)
	show("w13", int((int8(100)+int8(20))<<n))
	show("w14", (uint16(3)*uint16(20000))<<n)
	show("w15", (uint8(1)<<7|1)<<n)
	show("w16", (uint8(200)-uint8(1))>>n)
	fmt.Println("w17", (uint8(200)+uint8(50))<<n > 255, uint32((uint16(60000)+5000)<<n))
	// A constant beyond 32 bits of a defined int keeps its type.
	show("w18", huge|1)
	show("w19", huge*2-huge)
	show("w20", Size(1)<<40+1)
	_, isSize := any(huge + 1).(Size)
	fmt.Println("w21", isSize, map[any]int{huge + 1: 5}[Size(1<<40+1)])
	// A named constant past 32 bits, shifted into a uint32 or a type over it.
	const past = 1<<40 + 5
	var u1 uint32 = past >> 9
	var u2 M = past >> 17
	u3 := u1 + past>>12
	fmt.Println("w22", u1, u2, u3, u1 == past>>9, u1&(past>>30), []uint32{past >> 9, past >> 40}, uint32(past>>10))
	show("w23", M(past>>9))
	u1 ^= past >> 9
	switch u2 {
	case past >> 17:
		fmt.Println("w24", u1)
	}
	// A count of 32 or more into a defined uint32, where C# takes it modulo 32.
	const less = 300
	var u4 M = less >> 40
	u5 := M(7)
	fmt.Println("w25", u4, u5+less>>33, u5 > less>>36, []M{less >> 32, past >> 40}, M(less>>63))
	// CONTROLS -- C# computes these as Go does.
	var b int64 = 300 >> 40
	var c uint = 300 >> 40
	var d uint64 = 300 >> 40
	var e uintptr = 300 >> 40
	var g int32 = 300 >> 40
	var n64 int64 = 3
	fmt.Println("k1", b, c, d, e, g, n64+300>>40)
	fmt.Println("k2", 300>>31, 300>>8, -300>>31, 0x7fffffff>>31, 0x100000000>>32, 0x100000000>>40, 0x4000000000000000>>62, -0x4000000000000000>>63)
	const sm = 300
	fmt.Println("k3", big>>70, sm>>40, -sm>>40, big>>62, 0xFFFFFFFFFFFFFFFF>>60, 'a'>>40)
	var q1 int32 = 0x40000000 << 1 >> 2
	var q2 int16 = 1 << 20 >> 10
	var q3 int8 = -(1 << 40) >> 36
	var q4 int8 = 0x100 >> 2
	var q5 D = 0x12345678 >> 16
	var q6 uint32 = 1 << 33 >> 2
	var q7 uint16 = -(-(1 << 40)) >> 30
	fmt.Println("k4", q1, q2, q3, q4, q5, q6, q7)
	var r1 uint64 = past >> 9
	var r2 uint = past >> 9
	var r3 uint32 = sm >> 3
	var r4 uint32 = past / 512
	var r5 M = less >> 3
	var r6 N = less >> 40
	fmt.Println("k5", r1, r2, r3, r4, r5, r6, uint32(less>>40), M(less)>>40)
}
