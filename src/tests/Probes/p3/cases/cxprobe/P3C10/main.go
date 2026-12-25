package main

import "fmt"

type D int16
type N int64
type M uint32
type F float64

func show(tag string, v any) { fmt.Printf("%s %T %v\n", tag, v, v) }

func main() {
	var a int = 300 >> 40
	var b int64 = 300 >> 40
	var c uint = 300 >> 40
	var d uint64 = 300 >> 40
	var e uintptr = 300 >> 40
	var f float64 = 300 >> 40
	var g int32 = 300 >> 40
	fmt.Println("s1", a, b, c, d, e, f, g)
	var h D = 0x7F00 >> 40
	var i N = 300 >> 40
	var j M = 300 >> 40
	var k N = 300 >> 70
	var l F = 300 >> 33
	var m D = 0x7FFFFFFFFFFFFFFF >> 70
	fmt.Println("s2", h, i, j, k, l, m)
	fmt.Println("s3", 300>>40, -300>>40, 300>>32, 1>>32, 0x7fffffff>>33, 0xF0000000>>36, 'a'>>40)
	x := 300 >> 40
	n := 3
	var n64 int64 = 3
	arr := []int{7, 8}
	fmt.Println("s4", x, arr[300>>40], n+300>>40, n64+300>>40, (300>>40)+5, 300>>40 == 0)
	show("s5", 300>>40)
	show("s6", (300>>40)+5)
	show("s7", int8(300>>40))
	show("s8", N(300>>40))
	fmt.Println("s9", 300>>31, 300>>8, -300>>31, 0x7fffffff>>31, 0x100000000>>32, 0x100000000>>40, 0x4000000000000000>>62, -0x4000000000000000>>63)
	fmt.Println("s10", 0x4000000000000000>>64, -0x4000000000000000>>64, 0xFFFFFFFFFFFFFFFF>>64, 0xFFFFFFFFFFFFFFFF>>60)
	const big = 1 << 62
	const sm = 300
	fmt.Println("s11", big>>70, sm>>40, -sm>>40, big>>62)
	var u8 uint8 = -(-0x4000000000000000 >> 60)
	var u16 uint16 = -(-(1 << 40)) >> 30
	fmt.Println("s12", u8, u16)
}
