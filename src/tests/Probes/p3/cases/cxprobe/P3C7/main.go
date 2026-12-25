package main

import "fmt"

const u8 uint8 = 3
const i8 int8 = -3

type D int16

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func main() {
	fmt.Println("m1", -0x8000000000000000>>63, -(0x8000000000000000)>>63, -9223372036854775808>>62, -0x8000000000000000%3)
	fmt.Println("m2", -0x8000000000000000&0xff, -0x8000000000000000+0x7fffffffffffffff, -0x8000000000000000/0x4000000000000000)
	fmt.Println("m3", -0x8000000000000000 < 0, -0x8000000000000000 == -9223372036854775808, 0 > -0x8000000000000000>>1)
	var i32 int32 = -0x8000000000000000 >> 40
	var i64 int64 = -0x8000000000000000 >> 63
	var s8 int8 = -0x8000000000000000 >> 60
	var b8 uint8 = -(-0x8000000000000000 >> 60)
	var f float64 = -0x8000000000000000 >> 62
	var d D = -0x8000000000000000 >> 50
	const c = -0x8000000000000000 >> 63
	fmt.Println("m4", i32, i64, s8, b8, f, d, c)
	show("m5", -0x8000000000000000>>63)
	arr := [-(-0x8000000000000000 >> 62)]int{}
	n := 3
	fmt.Println("m6", len(arr), n+-0x8000000000000000>>63, n<<-(-0x8000000000000000>>63))
	const big = -0x8000000000000000
	fmt.Println("m7", -0x8000000000000000, int64(-0x8000000000000000)>>63, -0x7fffffffffffffff>>62, big>>63, int64(-(0x8000000000000000)))
	var m32 int32 = -(2147483648)
	var m64 int64 = -(9223372036854775808)
	fmt.Println("m8", m32, m64, -(2147483648)>>31, -2147483648>>31)
	show("x1", min(u8+1, 9))
	show("x2", max(i8-1, -9))
	fmt.Println("x3", gen(min(u8, 9)), gen(max(u8+1, 2)), gen(min(u8+1, u8)), gen(max(i8-1, i8)))
	var vb uint8 = 200
	var x4 uint8 = min(u8+1, 9)
	x5 := max(u8*80, vb)
	show("x4", x4)
	show("x5", x5)
	show("x6", min(vb, u8+250, 255))
	show("x7", min(int(u8)+1, 9))
	show("x8", max(u8, 2)+min(u8+1, 1))
}
