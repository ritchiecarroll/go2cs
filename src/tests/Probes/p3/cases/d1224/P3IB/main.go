package main

import "fmt"

const (
	big  = 1 << 70
	mask = 1<<80 - 1
	neg  = -big
)

const (
	c8  uint8  = mask & 200
	c16 uint16 = mask >> 64
	c32 uint32 = mask & 0xffff_ffff
	cd  Small  = mask % 251
)

type Small uint8
type Port uint16
type Mode uint32
type W = uint16

type rec struct {
	a uint8
	b Port
	c Mode
	d [2]uint8
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func r8() uint8      { return mask & 200 }
func r16() (Port, W) { return mask & 0xfff0, mask >> 70 }
func r32(b bool) Mode {
	if b {
		return mask >> 48
	}
	return big>>40 | 5
}
func take(a uint8, b Port, c Mode, more ...uint8) uint64 {
	t := uint64(a) + uint64(b) + uint64(c)
	for _, m := range more {
		t += uint64(m)
	}
	return t
}
func second[T any](a, b T) T { return b }

func main() {
	line(1, c8, c16, c32, cd)
	line(2, r8(), r32(true), r32(false))
	p, w := r16()
	line(3, p, w, take(mask&1, mask&2, mask&4, mask&8, mask>>76))
	r := rec{a: mask & 0xf0, b: mask >> 65, c: mask & 0x8000_0001, d: [2]uint8{mask & 1, mask >> 73}}
	r.a |= mask & 0x0f
	r.b -= mask & 1
	r.c &^= mask & 1
	r.d[mask&1] += mask & 2
	line(4, r)
	var a uint8 = 0x35
	line(5, a&(mask&0xf0), a|mask>>79, mask&200+a, a^(mask&0xff), a<<(mask&3), a>>(big>>69), a%(mask&7), a*(mask&2))
	var s Small = 9
	var m Mode = 1 << 31
	line(6, s+mask&3, s&(mask&8), m|mask&1, m>>(mask&31), Port(1)<<(mask&15), second(uint8(1), mask&7), second(Small(1), mask&9), second(Mode(0), mask>>50))
	if a > mask&0x30 && s == mask&9 && m != mask&1 {
		line(7, "cmp")
	}
	switch a {
	case mask & 0x34:
		line(8, "0x34")
	case mask & 0x35:
		line(8, "0x35")
	}
	ch := make(chan uint8, 2)
	ch <- mask & 3
	ch <- mask >> 72
	mm := map[uint8]Port{mask & 1: mask & 2, 5: mask & 500}
	mm[mask&4] = mask & 600
	line(9, <-ch, <-ch, mm[mask&1], mm[5], mm[4], len(mm))
	var x, y uint16
	x, y = mask&1, mask&2
	x, y = y, x+mask&4
	list := []uint32{mask & 1, mask >> 48, 7}
	arr := [...]Port{mask & 3: mask & 9}
	line(10, x, y, list, arr, len(arr))
	n := 0
	for i := uint8(0); i < mask&3; i++ {
		n += int(i)
	}
	line(11, n, uint8(mask&255), uint8(mask>>72), uint16(mask%65521), uint32(-neg>>40), Small(mask&254)+1, Mode(mask&0xffff_fffe)+1)
	var u8 uint8 = mask & 255
	var u32 uint32 = mask & 0xffff_ffff
	u8++
	u32++
	line(12, u8, u32, uint8(mask&254)+uint8(mask&1), -int8(mask&1), ^uint16(mask&0xff))
	var i any = uint8(mask & 3)
	var j any = Small(mask & 5)
	fmt.Printf("13 %T %v %T %v %T\n", i, i, j, j, Port(mask&1))
	// Neighbours that had Go's value before.
	var q8 uint8 = 1<<7 | 3
	var q16 uint16 = 300 - 100
	var q32 uint32 = 1<<32 - 2
	var q64 uint64 = mask & 0xffff
	var qu uint = mask & 0xff
	var qp uintptr = mask & 0xf
	var i8 int8 = mask & 0x7f
	var i16 int16 = mask & 0x7fff
	var i32 int32 = mask >> 50
	var i64 int64 = mask >> 20
	var f float32 = mask & 3
	line(14, q8, q16, q32, q64, qu, qp, i8, i16, i32, i64, f, 0xff&^0xf, uint8(255)&^(1<<3))
	line(15, uint64(mask>>16), uint64(big>>7), int64(neg>>8), uint(mask&0xffff_ffff_ffff), int8(neg>>64), big/(1<<60), mask%1000)
}
