// A constant that leads with a sign, as the operand of a larger constant. Two forms did not compile.
// The left operand of a bitwise operation on a Go int was cast as `(nint)-8`, which C# reads as `nint`
// minus 8 (CS0075). And the int64 minimum, -0x8000000000000000, was written as the negation of an
// unsigned literal wherever it was not alone, and C# has no unary minus for one (CS0023). Beside each,
// the forms that were right: the sign on the right, a negated variable, a sized target, a named constant.
package main

import "fmt"

const k = -8

type D int

type D16 int16

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func main() {
	n := 5
	x := -8 & 0xff
	fmt.Println("n1", x, -7^3, []int{-1 & 7})
	fmt.Println("n2", (-7)&3, -(7)&3, n&(-8|3), -7&n)
	fmt.Println("n3", n&-8, -n&3, k&0xff, int32(-8)&0xff, int64(-8)&0xff)
	var i32 int32 = -8 & 0xff
	var i64 int64 = -8 & 0xff
	var u int = -8 | 1
	var d D = -8 & 0xff
	fmt.Println("n4", i32, i64, u, d)
	fmt.Println("n5", -0x8000000000000000>>63, -0x8000000000000000, -0x8000000000000000>>1, -0x8000000000000000/2)
	fmt.Println("n6", -8+n, -8*n, -8<<1, -8>>1, -8%3, -8/3, -8&^3, -8|n, n|-8, -8-n, ^7&n, +7&n)
	fmt.Println("n7", -1.5+float64(n), -8 == n, -8 < n, n > -8, -8&0xff == n)
	var u8 uint8 = 0xf0
	var i8 int8 = -8
	fmt.Println("n8", i8&-4, -4&i8, u8&^3, -1&int(u8), uint(n)&^7)
	show("n9", -8&0xff)
	show("n10", -7^3)
	arr := [...]int{-1 & 7, -2 | 1, -3 ^ 1}
	fmt.Println("n11", arr, len(arr), arr[-1&1])
	y := n + (-8 & 0xff)
	y += -8 & 0xff
	fmt.Println("n12", y, func() int { return -8 & 0xff }(), -7&n+1, 2*(-7&n), -7&n|1)
	var i64v int64 = 3
	var i16 int16 = 3
	fmt.Println("n13", -8&i64v, -8&i16, -8&int(i16), uintptr(n)&^uintptr(3))
	const big = -0x8000000000000000
	fmt.Println("n14", big>>63, int64(-0x8000000000000000)>>63, -0x7fffffffffffffff>>62, -(0x8000000000000000)>>63)
	fmt.Println("m1", -0x8000000000000000>>63, -(0x8000000000000000)>>63, -9223372036854775808>>62, -0x8000000000000000%3)
	fmt.Println("m2", -0x8000000000000000&0xff, -0x8000000000000000+0x7fffffffffffffff, -0x8000000000000000/0x4000000000000000)
	fmt.Println("m3", -0x8000000000000000 < 0, -0x8000000000000000 == -9223372036854775808, 0 > -0x8000000000000000>>1)
	var j32 int32 = -0x8000000000000000 >> 40
	var j64 int64 = -0x8000000000000000 >> 63
	var s8 int8 = -0x8000000000000000 >> 60
	var b8 uint8 = -(-0x8000000000000000 >> 60)
	var f float64 = -0x8000000000000000 >> 62
	var d16 D16 = -0x8000000000000000 >> 50
	const c = -0x8000000000000000 >> 63
	fmt.Println("m4", j32, j64, s8, b8, f, d16, c)
	show("m5", -0x8000000000000000>>63)
	buf := [-(-0x8000000000000000 >> 62)]int{}
	fmt.Println("m6", len(buf), n+-0x8000000000000000>>63, n<<-(-0x8000000000000000>>63))
	fmt.Println("m7", -0x8000000000000000, int64(-0x8000000000000000)>>63, big>>63, int64(-(0x8000000000000000)))
	var m32 int32 = -(2147483648)
	var m64 int64 = -(9223372036854775808)
	fmt.Println("m8", m32, m64, -(2147483648)>>31, -2147483648>>31)
}
