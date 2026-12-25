package main

import (
	"fmt"
	"math"
)

type B8 uint8
type W16 uint16
type I8 int8
type U32 uint32
type Fl32 float32
type St struct {
	a uint8
	b int16
	c uint32
	d int8
	f float32
}

func id[T any](v T) T { return v }
func ty(v ...any)     { for _, x := range v { fmt.Printf("%T:%v ", x, x) }; fmt.Println() }

const c300 = 300
const cs uint8 = 200

func main() {
	var a, b uint8 = 200, 100
	var c, d int8 = 100, 100
	var e, f uint16 = 65535, 65535
	var g, h int16 = 32767, 2
	var i, j uint32 = 1, 2
	var k, l int32 = math.MaxInt32, 2
	var m, n uint64 = 1, 2
	var o uint = 1
	var q B8 = 200
	var r W16 = 65535
	var s I8 = 127
	var t U32 = 1
	// comparisons on wrapped intermediates
	fmt.Println(a+b > 255, a+b == 44, a*b == 32, a-b-b-b > a, -a == 56, ^a == 55, a<<1 == 144, (a+b)/2 == 22, (a+b)%7, (a+b)>>1, a+b < b)
	fmt.Println(c+d < 0, c*d == 16, -c-d == 56, ^c, c<<1 < 0, (c+d)/2, (c+d)>>1, (c+d)%7)
	fmt.Println(e*f == 1, e+f == 65534, uint32(e*f), uint32(e)*uint32(f), (e+1) == 0, ^e == 0, -e == 1, e<<8>>8 == 255, int(e*f)+1)
	fmt.Println(g+h < 0, g*h == -2, int(g+h), int32(g)*int32(h), (g+1)/2, (g+h)>>15)
	fmt.Println(i-j > 0, i-j == math.MaxUint32, -i == math.MaxUint32, ^i, -i, uint64(-i), uint64(i-j), int64(i-j), -i>>1, (i-j)/2, float64(i-j), int(^i), -i > 5, uint64(^i))
	fmt.Println(k+l < 0, k*l == -2, int64(k+l), int64(k)*int64(l), (k+1)/2, -k-2 > 0, int(k*k))
	fmt.Println(m-n > 0, -m, ^m, (m-n)>>1, (m-n)/2, -m == math.MaxUint64, float64(m-n), m-n+n)
	fmt.Println(o-2 > 0, -o, ^o, (o-2)>>1, o-2 == math.MaxUint)
	fmt.Println(q+q == 144, int(q+q), q*q, -q, ^q, q<<1>>1, r*r, uint32(r*r), s+1 < 0, -s-2, int(s*s), -t, uint64(-t), ^t, t-2 > 0)
	// types through any
	ty(a+b, c+d, e+f, g+h, i-j, k+l, m-n, o-2, q+q, r*r, s+1, -t, -a, ^a, -i, a<<1, a>>1, c<<1, e>>3, ^e, -g, a&b, a|1, a^b, a&^b, c%3, a/3, q&1, q<<2, 1<<a, +a, id(a+b))
	x := a + b
	y := -i
	z := a << 1
	w := c * d
	v := 'a' + 1
	u := "abc"[1] - 'a'
	ty(x, y, z, w, v, u, 5/2.0, 'a'*2, 1<<3.0, a*2, uint8(3)+cs/4, 7.0/2, c300/7)
	// indexing with small ints
	arr := [300]int{}
	for i := range arr {
		arr[i] = i
	}
	fmt.Println(arr[a+b], arr[a<<1], arr[-a], arr[^a], arr[uint8(a*3)], arr[q+q], len(arr[:a+b]), arr[int(a)+int(b)-1])
	mm := map[uint8]int{44: 1}
	fmt.Println(mm[a+b], map[uint16]string{1: "one"}[e*f], map[any]int{uint8(44): 5}[a+b], map[int8]int{-56: 3}[c+d])
	// func args
	func(p uint64, q int) { fmt.Println(p, q) }(uint64(a+b), int(c+d))
	// compound
	a += 100
	a -= 50
	a *= 3
	a <<= 1
	a |= 1
	c += d
	c -= 100
	c *= 3
	c /= 7
	c >>= 1
	e += 2
	e *= e
	e--
	e--
	e--
	g++
	k++
	i -= 5
	i /= 3
	i >>= 1
	fmt.Println(a, c, e, g, k, i)
	ss := St{255, -32768, 0, -128, 0.1}
	ss.a++
	ss.b--
	ss.c--
	ss.d = -ss.d
	ss.f *= 3
	ps := &ss
	ps.a -= 3
	ps.a >>= 1
	ps.d ^= 0x55
	ps.c <<= 31
	ps.f /= 7
	fmt.Println(ss, ps.f*ps.f, ps.f*3 == 0.12857144, float64(ps.f))
	bs := []byte{255, 1}
	bs[0]++
	bs[1] -= 2
	bs[1] <<= 1
	bs[0] ^= 0xf0
	bs[bs[0]&1] += 200
	mp := map[string]int8{"a": 127}
	mp["a"]++
	mp["a"] -= 1
	mp["b"]--
	fmt.Println(bs, mp)
	// checksum style
	data := []byte("The quick brown fox jumps over the lazy dog")
	var s1, s2 uint16 = 1, 0
	var crc uint32 = 0xffffffff
	var x8 uint8
	var x16 uint16
	for _, ch := range data {
		s1 = (s1 + uint16(ch)) % 255
		s2 = (s2 + s1) % 255
		crc ^= uint32(ch)
		for range 8 {
			crc = crc>>1 ^ 0xedb88320&-(crc&1)
		}
		x8 = x8<<1 ^ x8>>7 + ch
		x16 = x16<<5 - x16 + uint16(ch)*0x101
	}
	fmt.Println(s2<<8|s1, ^crc, x8, x16)
	// float32 arithmetic precision
	var fa, fb, fc float32 = 16777216, 1, 0.1
	fmt.Println(fa+fb+fb, fa+(fb+fb), fa+fb-fa, fc*fc*fc, fc+fc+fc == 0.3, fc*3-0.3, float64(fc)*3-0.3, fa*fa*fa*fa*fa*fa, 1/(fc-fc), fc/3*3 == fc, -fc)
	fc += 0.2
	fc *= 1.1
	fc -= 0.33
	fmt.Println(fc, float32(1)/3, float32(2)/3, Fl32(0.1)*Fl32(3), Fl32(1)/3)
	fd := 0.1
	fd += 0.2
	fmt.Println(fd, fd*3, 1/3.0*3 == 1, float32(fd), float32(fd) == 0.3, math.MaxFloat32*2, float32(math.MaxFloat32)*fa)
	xx, yy, zz := 1e308, 10.0, 0.1
	fmt.Println(xx*yy*zz, xx*(yy*zz), xx*yy, -xx*yy, 5e-324/2*yy, math.Float32frombits(1), math.Float32frombits(1)/2)
	// int/float mixes with consts
	ii := 7
	fmt.Println(float64(ii)/2, ii/2, float64(ii/2), ii*1.0, ii/2.0, 1/2*ii, ii*1/2, 1.5*2, ii<<1.0, uint8(ii)<<5, ii%-4, -ii%4, -ii/4, -ii>>1, -7/2, -7%4, 7&-7, -ii&0xff)
	fmt.Println(int64(math.MaxInt32)+1, math.MaxInt32+ii, uint32(math.MaxUint32), 0xffffffff, 1<<40, int64(1)<<40, 'a'-'A', 'z'-rune(ii), string(rune('a'+ii)), 10/4*4.0)
	var i64 int64 = -1
	fmt.Println(uint32(i64), uint16(i64), uint8(i64>>4), uint64(i64)>>60, int32(uint32(i64)>>1), uint64(uint32(i64))<<4, i64>>63, uint64(i64)%10, uint64(i64)/3)
	var u6 uint64 = 1<<63 + 5
	fmt.Println(int64(u6), float64(u6), u6%7, u6/2, u6 > 1<<62, u6*2, u6 == 9223372036854775813, int(u6>>1), u6&(1<<63) != 0)
	fmt.Println(uint8(cs), cs/3, cs%7, ^cs, cs>>1, int(cs)<<1, uint16(cs)<<8, -int8(cs>>1))
	// const typed
	const big = 1 << 62
	const ff float32 = 1.0 / 3
	const mask = ^uint32(0)
	const neg = -5 % 3
	fmt.Println(big*2-1+big*2 == math.MaxUint64, ff, ff*3, mask, mask>>4, neg, -5/3, uint32(1)<<31, ^uint8(1), 07, len("héé"), len([5]int{}), 1e3, int(1e3), 'a'/2, 0.1+0.2 == 0.3)
	// swap/xor
	p1, p2 := uint8(3), uint8(5)
	p1 ^= p2
	p2 ^= p1
	p1 ^= p2
	fmt.Println(p1, p2, p1-p2, p2-p1, max(p1, p2)-min(p1, p2)+250)
	// complex
	var c6 complex64 = complex(0.1, 0.2)
	c1 := complex(0.1, 0.2)
	inf := math.Inf(1)
	nan := math.NaN()
	zero := complex(0, 0)
	fmt.Println(c6*c6, c1*c1, complex128(c6), c6 == complex64(c1), complex128(c6) == c1, c1/zero, (1+0i)/zero, zero/zero, complex(inf, 1)*c1, c1/complex(inf, 0), complex(inf, inf)/c1, complex(nan, 1)/c1, complex(nan, 1) == complex(nan, 1), c1/c1, c6/c6, 1/c1, (3+4i)/(1e200+1e200i), -zero)
	c1 /= 3 + 1i
	c1 -= 2
	real1, im := real(c1), imag(c6)
	ty(c1, c6*2, real1, im, c1*1i, c6+1)
	fmt.Println(5.0 == 5, float32(0.1) == 0.1, float64(float32(0.1)) == 0.1, 1e-400 == 0, uint8(math.MaxUint8), int8(math.MinInt8))
	for sh := range uint8(10) {
		fmt.Print(uint8(255)<<sh, " ", int8(-128)>>sh, " ", uint8(1)<<sh-1, " ", 1<<sh-1, ";")
	}
	fmt.Println()
	var sh32 int32 = 40
	var sh8 int8 = 9
	fmt.Println(1<<sh32, int32(1)<<sh32, uint8(255)<<sh8, uint8(255)>>sh8, int64(-1)<<sh32, uint32(255)>>sh32, 1<<sh8<<sh8, (1<<sh32)>>sh32, uint64(1)<<(sh32+30), i64<<sh32>>sh32)
	fmt.Println(1<<sh8 == 512, float64(1<<3)*1.5, uint8(1)<<sh8 == 0, len(make([]int, 1<<sh8)), arr[1<<sh8-300], id(uint8(1)<<sh8), id[uint8](1<<sh8))
	var bigsh uint8 = 1 << 3 << 4
	fmt.Println(bigsh, bigsh<<1, uint16(bigsh)<<1, uint16(bigsh<<1), byte(1)<<7>>7)
}
