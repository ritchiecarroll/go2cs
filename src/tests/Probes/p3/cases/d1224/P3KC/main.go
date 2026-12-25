package main

import (
	"fmt"
	"time"
)

const (
	big  = 1 << 70
	mask = 1<<80 - 1
	neg  = -big
)

type (
	M8  int8
	M16 int16
	M32 int32
	M64 int64
	MI  int
)

const (
	c8  int8  = mask & 7
	c16 int16 = mask & 0x7ff
	c32 int32 = mask & 0x7fff_ffff
	cm8 M8    = mask & 100
	cmi MI    = mask&9 | 2
)

const (
	e0 = (mask & 3) << iota
	e1
	e2
)

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	var a8 int8 = big >> 68
	var a16 int16 = mask % 1000
	var a32 int32 = big / (1 << 60)
	var n8 int8 = neg / (1 << 64)
	var n16 int16 = (neg | 5) & 127
	var n32 int32 = ^mask & 7
	line(1, a8, a16, a32, n8, n16, n32)
	line(2, c8, c16, c32, cm8, cmi, e0, e1, e2)
	var m8 M8 = mask & 7
	var m16 M16 = mask & 300
	var m32 M32 = big>>40&0xffff | 1
	var m64 M64 = mask & 0xffff
	var mi MI = mask & 12
	line(3, m8, m16, m32, m64, mi)
	fmt.Printf("4 %T %T %T %T %T %T\n", any(int8(mask&7)), any(int16(mask&7)), any(int32(mask&7)), any(M8(mask&7)), any(MI(mask&7)), any(mask&7))
	var arr [mask & 3]int
	r := rune(mask & 0x7f)
	d := time.Duration(mask & 15)
	var f32 float32 = mask & 5
	var c complex128 = mask & 6
	line(5, len(arr), r, string(rune(mask&65)), d, f32, c)
	line(6, (mask&7)+1, -(mask & 7), (mask&7)*100, 1<<(mask&3)|big>>68, (mask&7)-(big&0), mask&7 == 7)
	var i8 int8 = 3
	i8 += mask & 4
	i8 <<= mask & 1
	i8 |= big >> 69
	switch i8 {
	case mask & 14:
		line(7, "case 14", i8)
	case mask & 15:
		line(7, "case 15", i8)
	default:
		line(7, "default", i8)
	}
	s := []int8{mask & 1, mask & 2, big >> 68}
	m := map[int16]M8{mask & 3: mask & 5}
	line(8, s, m, m8 == mask&7, a16 > mask&1, i8&(mask&6))
	var u8 uint8 = mask & 200
	var u16 uint16 = mask & 0xffff
	var u32 uint32 = big>>40 | mask&1
	var up uintptr = mask & 77
	line(9, u8, u16, u32, up)
	x := 1
	line(10, x<<(mask&3), x|mask&8, x+int(M8(mask&7)), int8(x)+mask&7, int64(x)<<(big>>68))
}
