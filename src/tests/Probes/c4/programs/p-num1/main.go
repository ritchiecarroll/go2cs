package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/cmplx"
)

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

type Num interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint | ~uintptr
}
type SI interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}
type D8 int8
type DU16 uint16

func ops[T Num](n string, a, b T, s uint) {
	fmt.Println(n, a+b, a-b, a*b, a&b, a|b, a^b, a&^b, ^a, -a, a<<s, a>>s, a<<(s+60), a>>(s+60), a<<s>>s)
	x := a
	x += b
	x *= b
	x -= 3
	x <<= 3
	x >>= 1
	x ^= b
	x++
	x &^= 5
	y := b
	y--
	y--
	fmt.Println(n, "asg", x, y, T(100)+a, uint16(a), int8(b), uint64(a), float64(a))
}
func div[T Num](n string, a, b T) {
	try(n, func() any { return fmt.Sprint(a/b, a%b) })
}

type E int

const (
	KB = 1 << (10 * (iota + 1))
	MB
	GB
)
const (
	_  = iota
	c1 E = iota * 10
	c2
	_
	c4
	big = 1 << 100
	fl  = big >> 98
	th  = 1.0 / 3
	hf  = 5 / 2
	hff = 5 / 2.0
	ch  = 'a' + 1
	chf = 'a' * 1.0
	cc  = 1 + 2i
)

func main() {
	ops[int8]("i8", 127, 2, 3)
	ops[int8]("i8n", -128, -1, 7)
	ops[int16]("i16", 32767, -2, 9)
	ops[int32]("i32", math.MaxInt32, 7, 31)
	ops[int64]("i64", math.MinInt64, 3, 5)
	ops[int]("int", math.MaxInt, 3, 5)
	ops[uint8]("u8", 255, 2, 3)
	ops[uint16]("u16", 65535, 65535, 9)
	ops[uint32]("u32", 1<<31, 7, 31)
	ops[uint64]("u64", 1<<63, 3, 63)
	ops[uint]("uint", 1<<63, 3, 63)
	ops[uintptr]("uptr", 5, 7, 2)
	ops[D8]("d8", 100, 100, 4)
	ops[DU16]("du16", 65535, 65535, 9)
	div[int8]("div8", -128, -1)
	div[int16]("div16", -32768, -1)
	div[int32]("div32", math.MinInt32, -1)
	div[int64]("div64", math.MinInt64, -1)
	div[int]("divint", math.MinInt, -1)
	div[D8]("divD8", -128, -1)
	div[int]("div0", 1, 0)
	div[uint8]("div0u", 1, 0)
	div[int]("divn", -7, 2)
	div[int]("divn2", 7, -2)
	// non generic
	var i8 int8 = -128
	var i16 int16 = -32768
	var i32 int32 = math.MinInt32
	var i64 int64 = math.MinInt64
	var in int = math.MinInt
	var m1 = -1
	var z int
	try("ng8", func() any { return fmt.Sprint(i8/int8(m1), i8%int8(m1), -i8, i8-1, i8*int8(m1)) })
	try("ng16", func() any { return fmt.Sprint(i16/int16(m1), i16%int16(m1), -i16, i16-1, i16*int16(m1)) })
	try("ng32", func() any { return fmt.Sprint(i32/int32(m1), i32%int32(m1), -i32, i32-1, i32*int32(m1)) })
	try("ng64", func() any { return fmt.Sprint(i64/int64(m1), i64%int64(m1), -i64, i64-1, i64*int64(m1)) })
	try("ngint", func() any { return fmt.Sprint(in/m1, in%m1, -in, in-1, in*m1) })
	try("ngint-const", func() any { return fmt.Sprint(in/-1, in%-1, i64/-1, i64%-1, i32/-1, i32%-1, i8/-1) })
	try("ng asg", func() any { a := in; a /= m1; b := in; b %= m1; c := i32; c /= int32(m1); c2 := i32; c2 %= int32(m1); return fmt.Sprint(a, b, c, c2) })
	try("mod0", func() any { return 5 % z })
	try("div0 asg", func() any { a := 5; a /= z; return a })
	try("mod0 asg u8", func() any { a := uint8(5); a %= uint8(z); return a })
	try("fdiv0", func() any { f := 1.0; return fmt.Sprint(f/float64(z), -f/float64(z), float64(z)/float64(z)) })
	try("cdiv0", func() any { c := complex(1, 1); return fmt.Sprint(c/complex(float64(z), 0), complex(0, 0)/complex(float64(z), 0)) })
	// shifts
	sh := func(n int) {
		try(fmt.Sprint("shift", n), func() any {
			return fmt.Sprint(1<<n, int8(1)<<n, uint8(255)>>n, int8(-128)>>n, uint32(1)<<n, int64(-5)>>n, uint64(1<<63)>>n, i32>>n, uint16(65535)<<n)
		})
	}
	for _, n := range []int{0, 1, 7, 8, 15, 31, 32, 33, 63, 64, 65, 128, 256, 1 << 32, math.MaxInt, -1} {
		sh(n)
	}
	try("shl asg neg", func() any { x := 1; x <<= m1; return x })
	try("shr asg neg i8", func() any { x := 1; x >>= int8(m1); return x })
	try("sh u8 cnt", func() any { c := uint8(200); return fmt.Sprint(1<<c, -1>>c, uint64(1)<<c, uint32(3)>>c) })
	try("sh u64 cnt", func() any { c := uint64(1) << 40; x := 5; x <<= c; y := -5; y >>= c; return fmt.Sprint(x, y) })
	var s uint = 33
	var w int64 = 1 << s
	var f32sh = uint32(1) << s
	var j = 1<<s == 1<<33
	fmt.Println("spec sh:", w, f32sh, j, int32(1)<<s, uint8(1<<s>>s))
	// mixed precedence
	a, b, c := 12, 5, 3
	fmt.Println(a&b == 4, a+b<<c, a|b&c, a^b|c, a&^b+c, a<<2+1, -a%b, -a/b, a-b-c, a/b*c, ^a&b, a<<b>>c, a*b%c)
	// conversions
	var u32 uint32 = 0xdeadbeef
	fmt.Println(int32(u32), int8(u32), int16(u32), uint8(u32), int64(u32), int64(int32(u32)), uint64(int32(u32)), uint64(int8(u32)), uint(int16(u32)), uintptr(int8(u32)))
	fmt.Println(byte(a*100), rune(1<<40+a), uint16(m1), uint64(m1))
	var f = 3.99
	fmt.Println(int(f), int(-f), uint8(f), int64(1e18), float32(16777217), float64(float32(0.1)), float32(f)*3, uint64(float64(1<<63)))
	fmt.Println(float64(i64), float32(i64), float64(uint64(math.MaxUint64)), float32(uint64(math.MaxUint64)), float32(33554435), float32(uint32(4294967295)))
	fmt.Println(KB, MB, GB, c1, c2, c4, fl, th, hf, hff, ch, chf, cc, float32(th), big/(big-1))
	fmt.Printf("%T %T %T %T %T %T\n", ch, chf, cc, th, c4, hf)
	fmt.Println(math.MaxUint32, uint64(math.MaxUint64), math.MinInt64, math.Pi, float32(math.Pi), math.SmallestNonzeroFloat64, math.MaxFloat64, float32(math.MaxFloat32), math.SmallestNonzeroFloat32)
	fmt.Println(1e100, 1e20, 1e21, 1e-4, 1e-5, 123456789.0, 1e6, 100000.0, 0.1+0.2, float32(0.1)+float32(0.2), 1/3.0, 2.0, -0.0)
	x, y := 0.1, 0.2
	x32, y32 := float32(0.1), float32(0.2)
	fmt.Println(x+y, x32+y32, float64(x32)*float64(y32), float64(x32*y32), x32/y32, x*y, x-y, x32*10-1, float32(x)+y32)
	var acc float32
	for range 1000 {
		acc += 0.1
	}
	fmt.Println(acc, acc*acc, math.Sqrt(float64(acc)), float32(math.Sqrt(float64(acc))))
	nan, inf := math.NaN(), math.Inf(1)
	nz := math.Copysign(0, -1)
	fmt.Println(nan, inf, -inf, nz, -nz, 0*nz, nz+0, nz-0, nz+nz, 1/nz, -nan, inf-inf, inf*0, nz == 0)
	fmt.Println(nan == nan, nan != nan, nan < 1, nan > 1, nan <= nan, !(nan < 1), nan >= nan)
	fmt.Println(min(1, nan), min(nan, 1), max(1.0, nan), min(0, nz), min(nz, 0), max(nz, 0), max(0, nz), min(inf, 1), max(-inf, -1, -5), min(3, 1, 2), min("b", "a", "ab"), max("a", "b"), max(2, 1.5), min(x32, 0.05))
	fmt.Println(math.Mod(-7, 3), math.Remainder(7, 4), math.Trunc(-1.5), math.Round(-2.5), math.RoundToEven(2.5), math.Floor(-0.5), math.Ceil(-0.5), math.Max(nan, inf), math.Min(nz, 0), math.Pow(0, -1), math.Pow(-8, 1.0/3), math.Hypot(inf, nan), math.Signbit(nz), math.FMA(x, y, -0.02), math.Float64bits(nz), math.Float32bits(x32), math.IsNaN(nan))
	c12 := complex(1.5, -2)
	c6 := complex64(c12)
	fmt.Println(c12, c12*c12, c12/complex(0, 1), -c12, real(c12), imag(c12), c6*c6, c6/3, c12 == complex(1.5, -2), cmplx.Abs(3+4i), cmplx.Sqrt(-1), cmplx.Exp(1i*math.Pi), complex(nan, inf), complex(nz, nz), cmplx.Pow(2i, 2))
	c12 += 1
	c12 *= 2i
	fmt.Printf("%v %.2f %g %e %8.1f %T %T %+v\n", c12, c12, c6, c12, c12, c6, real(c6), c12)
	fmt.Println(bits.LeadingZeros8(1), bits.TrailingZeros(0), bits.OnesCount(255), bits.Reverse8(1), bits.RotateLeft8(129, 1), bits.RotateLeft32(1, -1), bits.Len(0), bits.Len64(1<<63), bits.ReverseBytes16(0x1234))
	hi, lo := bits.Mul64(math.MaxUint64, math.MaxUint64)
	sm, cr := bits.Add64(math.MaxUint64, 1, 0)
	fmt.Println(hi, lo, sm, cr)
	try("bits.Div", func() any { q, r := bits.Div64(1, 0, 1); return fmt.Sprint(q, r) })
	try("bits.Div0", func() any { q, r := bits.Div64(0, 1, uint64(z)); return fmt.Sprint(q, r) })
	h := uint32(2166136261)
	for _, ch := range []byte("hash me") {
		h ^= uint32(ch)
		h *= 16777619
	}
	h2 := 5381
	for _, ch := range "hash me please ok long enough" {
		h2 = h2<<5 + h2 + int(ch)
	}
	var h3 uint64 = 14695981039346656037
	for i := 0; i < 5; i++ {
		h3 = (h3 ^ uint64(i)) * 1099511628211
		h3 ^= h3 >> 33
		h3 = h3<<13 | h3>>(64-13)
	}
	fmt.Println(h, h2, h3, int32(h), int(h)*int(h)*int(h))
	var u8 uint8 = 200
	fmt.Println(u8+100, u8*2, u8<<1, u8<<1>>1, (u8+100)/2, u8+100 > 50, int(u8)+100, -u8, ^u8, u8 - 201, u8-uint8(201) > 0, u8&0x0f<<4)
	var arr [4]int
	idx := uint8(255)
	idx += 3
	arr[idx] = 1
	fmt.Println(arr, idx)
	for i := uint8(250); i >= 250; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()
	const c64 = uint64(1) << 63
	fmt.Println(c64, int64(c64>>1), ^uint32(0), ^0, -5>>1, -5/2, uint8(255)&^uint8(0x0f), 0x1p-2, 0b101, 0o17, 1_000, 'x', '\n')
}
