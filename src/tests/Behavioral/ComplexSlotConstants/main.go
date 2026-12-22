// A constant whose kind is not the kind of its slot: a float constant where Go wants a complex value, and a complex
// constant with no imaginary part where Go wants a real one.
package main

import (
	"fmt"
	"math"
	"time"
)

type wave complex128
type small complex64
type level uint8
type ratio float32

const (
	frac            = 0.25
	whole           = 3
	letter          = 'a'
	big             = 1 << 40
	square          = 1i * 1i
	plain           = 3 + 0i
	quarter         = 0.25 + 0i
	tf      float64 = 0.5
)

type sample struct {
	c complex128
	s complex64
	w wave
	n int
	f float32
}

var (
	global  complex128 = frac
	globalN int        = square
	globalF float64    = quarter
)

func echo(c complex128) complex128    { return c }
func echo64(c complex64) complex64    { return c }
func echoN(n int) int                 { return n }
func echoF(f float64) float64         { return f }
func all(cs ...complex128) complex128 { return cs[0] + cs[len(cs)-1] }
func give() (complex128, wave, small) { return frac, math.Pi, frac }
func giveReal() (int, float32, level) { return square, quarter, plain }

func main() {
	var a complex128 = frac
	var b complex128 = math.Pi
	var c complex64 = frac
	var d wave = math.E
	var e small = frac
	var f complex128 = whole
	var g complex128 = letter
	var h complex64 = big
	var i complex128 = -frac
	var j complex128 = frac * 2
	var k complex128 = (math.Pi)
	var l complex64 = math.Pi / 2
	fmt.Println(a, b, c, d, e, f, g, h, i, j, k, l)
	fmt.Println(global, globalN, globalF)

	a = math.Sqrt2
	c = math.Sqrt2
	d = frac
	a += frac
	c *= frac
	fmt.Println(a, c, d)
	fmt.Println(echo(frac), echo(math.Pi), echo64(math.Pi), all(frac, 1, math.Pi), echo(complex(frac, tf)))
	fmt.Println(give())
	fmt.Println(sample{c: frac, s: math.Pi, w: frac, n: plain, f: quarter}, sample{frac, frac, frac, 3 + 0i, 0.25 + 0i})
	fmt.Println([]complex128{frac, math.Pi}, [2]complex64{1: frac}, map[complex128]complex64{frac: math.Pi}, map[string]wave{"k": math.Pi})
	fmt.Println(complex128(frac), complex64(math.Pi), wave(frac), a == frac, frac != a, c == math.Pi, a+frac, frac*a, d-math.Pi)
	ch := make(chan complex128, 1)
	ch <- frac
	p := &a
	*p = math.Pi
	fmt.Println(<-ch, a, func() complex64 { return frac }())
	switch a {
	case frac, math.Pi:
		fmt.Println("pi")
	}

	var t uint8 = 3 + 0i
	var n int = 1i * 1i
	var o float64 = 2.5 + 0i
	var q float32 = quarter
	var r level = plain
	var s ratio = 1.5 + 0i
	var u rune = 'a' + 0i
	var v int = (2 + 1i) * (2 - 1i)
	var w int64 = plain * 2
	var x int = -(1i * 1i)
	y := float64(real(2 + 3i))
	z := int(imag(2 + 3i))
	fmt.Println(t, n, o, q, r, s, u, v, w, x, y, z)
	n = plain
	n += square
	o = 1i * 1i
	o /= quarter
	fmt.Println(n, o, echoN(plain), echoN(1i*1i), echoF(quarter), echoF(1i*1i))
	fmt.Println(giveReal())
	fmt.Println([]int{plain, 1i * 1i}, []float64{quarter, 2 + 0i}, map[int]float32{plain: quarter}, [plain]int{}, []int{plain: 7})
	fmt.Println(int(plain), float64(quarter), uint8(3+0i), n == plain, o < quarter, n+plain, n*(3+0i), 1<<plain, n<<plain)
	list := make([]int, plain, 5+0i)
	fmt.Println(len(list), list[1+0i], list[:plain-1])
	switch n {
	case 2 + 0i:
		fmt.Println("two")
	case plain:
		fmt.Println("three")
	}
	const (
		tie   = 1 + 1.0/(1<<24) + 1.0/(1<<60)
		zero  = 0.0
		uns   = 1<<63 + 1<<11
		huge  = 1 << 100
		exact = 1<<53 + 1 + 0i
		low   = -7 + 0i
	)
	var once complex64 = tie
	var neg complex128 = -zero
	var past complex128 = uns
	var far complex64 = huge
	var i64 int64 = exact
	var u64 uint64 = 1<<63 + 0i
	var u32 uint32 = 4000000000 + 0i
	var up uintptr = exact
	var wide level = 200 + 0i
	fmt.Println(once, complex64(tie), once == tie, neg, past, far, i64, u64, u32, up, wide, exact+n, n-low, int(low), -low+n)
	fmt.Println(complex128(real(quarter)), []complex128{min(frac, 1), max(frac, math.Pi), imag(2i), real(quarter) * 2, -math.Pi})
	var viaCall int = complex(3, 0)
	var shifted uint8 = 1 << (2 + 0i)
	var boxed any = int8(low)
	fmt.Println(viaCall, shifted, boxed, float32(low), ratio(quarter), time.Duration(plain)*time.Second, time.Second*plain, uint64(exact))
	fmt.Println(real(quarter), imag(plain), real(1i*1i), math.Sqrt(4+0i), quarter, square, plain)
}
