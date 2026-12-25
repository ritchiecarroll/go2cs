package main

import "fmt"

type Small int8
type Tiny uint8
type Half int32

func main() {
	for _, n := range []int{0, 1, 7, 8, 15, 16, 31, 32, 33, 40, 63} {
		var a int8 = 1 << (n & 63)
		var b int16 = 1 << (n & 63)
		var c int32 = 1 << (n & 63)
		var d uint8 = 1 << (n & 63)
		var e uint16 = 1 << (n & 63)
		var f uint32 = 1 << (n & 63)
		var g Small = 1 << (n & 63)
		var h Tiny = 1 << (n & 63)
		var i Half = 1 << (n & 63)
		var j int32 = 1000 >> (n & 63)
		var k uint8 = 200 >> (n & 63)
		var l int32 = -1000 >> (n & 63)
		var m int8 = 1 << (n % 40)
		var o uint32 = 3 << (n & 33)
		p := int32(1) << (n & 63)
		q := uint8(1) << (n & 63)
		fmt.Println(n, a, b, c, d, e, f, g, h, i, j, k, l, m, o, p, q)
	}
}
