package main

import (
	"fmt"
	"math"
	"math/bits"
)

type S struct {
	u8  uint8
	i8  int8
	u16 uint16
	i32 int32
	a   [3]uint8
	p   *uint8
}
type W uint8
type D int16

func u8f() uint8 { return 250 }

func fnv(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}
func adler(b []byte) uint32 {
	a, c := uint32(1), uint32(0)
	for _, x := range b {
		a = (a + uint32(x)) % 65521
		c = (c + a) % 65521
	}
	return c<<16 | a
}
func crc8(b []byte) (c byte) {
	for _, x := range b {
		c ^= x
		for i := 0; i < 8; i++ {
			if c&0x80 != 0 {
				c = c<<1 ^ 0x07
			} else {
				c <<= 1
			}
		}
	}
	return
}
func xorshift(x uint64) uint64 { x ^= x << 13; x ^= x >> 7; x ^= x << 17; return x }
func murmur(k uint32) uint32 {
	k ^= k >> 16
	k *= 0x85ebca6b
	k ^= k >> 13
	k *= 0xc2b2ae35
	return k ^ k>>16
}
func zig(n int64) uint64   { return uint64(n<<1) ^ uint64(n>>63) }
func unzig(u uint64) int64 { return int64(u>>1) ^ -int64(u&1) }
func jhash(s string) int32 {
	var h int32
	for _, r := range s {
		h = 31*h + r
	}
	return h
}

func main() {
	a, b, c := uint8(200), uint8(100), uint8(3)
	x, y := int8(100), int8(100)
	fmt.Println(a+b > 40, (a+b)/2, (a+b)>>1, int(a+b), a+b == 44, (a-b-b-c)/2, -c > 100, ^c == 252, a*b%7, int(a)+int(b), a<<1 > 100, a<<1>>1, (x+y)/2, x+y < 0, x*y, -x-y-y, (x+y)>>1, x<<1>>1, uint16(a)<<8|uint16(b), int(x+y)*2)
	fmt.Println(float64(a+b), math.Sqrt(float64(a+b)), string(rune(a+b)), []int{10: 1}[(a+b)/22], uint(a+b)<<2, a+b+c+u8f(), u8f()+10, u8f()*2 > 100, u8f()<<1, -u8f(), ^u8f())
	s := S{u8: 255, i8: 127, u16: 65535, i32: math.MaxInt32}
	s.u8++
	s.i8++
	s.u16++
	s.i32++
	fmt.Println(s.u8, s.i8, s.u16, s.i32)
	s.u8--
	s.i8--
	s.u16 -= 2
	s.i32 -= 1
	fmt.Println(s.u8, s.i8, s.u16, s.i32)
	s.a[1] -= 1
	s.a[2] += 200
	s.a[2] += 100
	s.a[0] = ^s.a[0]
	s.p = &s.a[1]
	*s.p += 5
	*s.p *= 100
	*s.p <<= 1
	fmt.Println(s.a, *s.p)
	m := map[string]uint8{"a": 250}
	m["a"] += 10
	m["b"]--
	m["c"] -= 5
	m["b"] <<= 3
	fmt.Println(m)
	mi := map[int8]int8{127: 127}
	mi[127]++
	mi[x+y]++
	fmt.Println(mi)
	sl := []int16{32767, -32768}
	sl[0]++
	sl[1]--
	sl[0] >>= 3
	sl[1] /= -1
	fmt.Println(sl)
	w := W(255)
	w += 2
	d := D(-32768)
	d = -d
	fmt.Println(w, d, d-1, w-2, (w-2)/2, d/-1)
	fmt.Println(fnv("hello"), adler([]byte("Wikipedia")), crc8([]byte("123456789")), xorshift(88172645463325252), murmur(12345), zig(-3), zig(math.MinInt64), unzig(5), unzig(math.MaxUint64), jhash("The quick brown fox"))
	i32, i64, u32, u64 := int32(math.MinInt32), int64(math.MinInt64), uint32(math.MaxUint32), uint64(math.MaxUint64)
	fmt.Println(-i32, i32-1, i32*i32, i32/-1, i32%-1, -i64, i64-1, i64*2, i64/-1, i64%-1, u32+1, u32*u32, u64+2, u64*u64, -u32, -u64, uint32(i64>>1), int32(u64), int32(u32), uint64(i32), int64(u32), uint16(i32>>3), int8(u32>>4))
	var sh uint = 40
	fmt.Println(1<<sh, uint32(1)<<sh, int32(-5)>>sh, int64(1)<<sh<<sh, uint64(1)<<sh>>sh, i32>>sh, u32>>sh, uint8(1)<<(sh-33), a>>sh, x<<sh)
	ns := -1
	func() { defer func() { fmt.Println(recover()) }(); fmt.Println(1 << ns) }()
	func() { defer func() { fmt.Println(recover()) }(); a <<= ns; fmt.Println(a) }()
	var z8 uint8
	func() { defer func() { fmt.Println(recover()) }(); fmt.Println(a / z8) }()
	func() { defer func() { fmt.Println(recover()) }(); a %= z8 }()
	func() { defer func() { fmt.Println(recover()) }(); s.i32 /= int32(z8) }()
	hi, lo := bits.Mul64(u64, 3)
	q, r := bits.Div64(1, 0, 3)
	sum, cy := bits.Add64(u64, 1, 0)
	df, bo := bits.Sub32(0, 1, 0)
	fmt.Println(hi, lo, q, r, sum, cy, df, bo, bits.RotateLeft8(0x81, 1), bits.RotateLeft32(1, -1), bits.Reverse16(1), bits.ReverseBytes32(1), bits.Len8(0), bits.LeadingZeros16(1), bits.TrailingZeros32(0), bits.OnesCount64(u64))
	f := float32(16777216)
	fmt.Println(f+1 == f, float32(0.1)+float32(0.2), 0.1+0.2, float64(float32(0.1)), float32(1)/3*3, f*f*f*f*f*f, -f*f*f*f*f*f)
	f1, f2 := 0.1, 0.2
	g1, g2 := float32(1e38), float32(10)
	fmt.Println(f1+f2, f1*3, 1-0.9, f1*f2, g1*g2/g2, float64(g1)*float64(g2), g1*g2 > math.MaxFloat32)
	zf := 0.0
	nan := zf / zf
	fmt.Println(1/zf, -1/zf, nan, 1/math.Copysign(0, -1), -zf, 0*-1.0, math.Copysign(0, -1), nan == nan, nan < 1, nan != nan, !(nan < 1), min(nan, 1), max(1, nan), min(zf, -zf), math.Mod(-7, 3), math.Remainder(7, 4), math.Trunc(-2.5), math.Round(-2.5), math.RoundToEven(2.5), math.Floor(-0.5))
	fmt.Println(math.MaxFloat64, math.SmallestNonzeroFloat64, math.MaxFloat32, 1e20, 1e21, 123456789.0, 1e-4, 1e-5, float32(1e20), float32(1e21), float32(3.4e38), 100000.0, 5e-324, 1.0, 2.5e10)
	c1 := complex(1, -2)
	c2 := complex(zf, 1/zf)
	fmt.Println(c1*c1, c1/2, c1 == complex(1, -2), -c1, real(c1), imag(c1), c2, c1/complex(0, 1), complex64(c1)*2, c1*c2, c1/0)
	fmt.Printf("%v %.2f %8.3f|%+.1e|%g|%G|%b|%x|%6.2f|%-8.1f|%08.3f|% .3f|%#g|%#v|%#v\n", c1, c1, 3.14159, 12345.678, 1e-10, 1e-10, 1.5, 1.5, -1.0, 2.0, -3.14159, 2.0, 1.0, 1.0, 1e21)
	for i := uint8(250); i >= 250; i++ {
		fmt.Print(i, " ")
	}
	for i := int8(3); i >= 0; i-- {
		fmt.Print(i, " ")
	}
	fmt.Println()
	var tot uint8
	for _, v := range []uint8{100, 100, 100} {
		tot += v
	}
	avg := (tot + 1) / 3
	idx := (a - 201) % 7
	fmt.Println(tot, avg, idx, a-201, byte('a'+a%26), 'a'+rune(a%26), a&0xf<<4, a|1<<7, a&^0x0f+1, 5-a, 5*a, 300-int(a), a == 200-0, 1<<a>>a)
	switch a + b {
	case 44:
		fmt.Println("wrap case")
	default:
		fmt.Println("default")
	}
	fmt.Println(min(a+b, 50), max(x+y, 0), len(make([]int, a+b)), [256]bool{44: true}[a+b], fmt.Sprint(a+b, x+y, -c, a*2, x*2))
	const cc = 1<<63 - 1
	fmt.Println(uint64(cc)*2+1, cc%10, uint64(1<<63), -5%3, -5/3, 5%-3, 7.0/2, 7/2, 1/3.0, (1<<100)>>98, 'x'-'a', 07, 0xff, 1e2)
}
