package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

type Perm uint8

const (
	R Perm = 1 << iota
	W
	_
	X
	All = R | W | X
)
const (
	_  = iota
	KB = 1 << (10 * iota)
	MB
	GB
	TB
	PB
	EB
	ZB
)
const (
	a0, b0 = iota, iota * 10
	a1, b1
	_, _
	a3, b3
)

type Day int

const (
	Sun Day = iota
	Mon
	Tue
	nDays
)

var dayNames = [...]string{Sun: "sun", Tue: "tue", Mon: "mon"}
var perDay [nDays]int
var table = [nDays][2]string{Mon: {"m", "n"}, Sun: {1: "s"}}

func (d Day) String() string { return dayNames[d] }

const (
	hello          = "héllo"
	hl             = len(hello)
	half           = 1 / 2
	halff          = 1 / 2.0
	third          = 1.0 / 3
	big            = 1 << 100
	small          = big >> 98
	timeout        = 3 * time.Second
	ratio          = 0.75
	mask           = ^uint32(0)
	minus          = -5 % 3
	ch             = 'a' + 2
	str            = "x" + "y"
	isBig          = big > 1000
	flt    float32 = 0.1
	fl2            = flt * 3
	cplx           = 1 + 2i
	maxu           = math.MaxUint64
	eps            = 1e-9
	huge           = 1e300 * 1e300 / 1e300
	i8c    int8    = -1 << 7
	sz             = unsafeLen
	unsafeLen      = 4
	bits           = 32 << (^uint(0) >> 63)
	raw            = `a\n` + "b\n"
	mode           = os.O_RDWR | os.O_CREATE
	perm           = os.ModeDir | 0o755
)

type P struct{ X, Y int }
type Line struct {
	A, B P
	Tag  *P
	L    []P
	M    map[string]P
	In   struct{ V []*P }
}

func scale(f float64) float64 { return f }
func dur(d time.Duration) string { return d.String() }

func main() {
	fmt.Println(R, W, X, All, All&^W, KB, MB, GB, TB, PB, EB, ZB/EB, float64(ZB), a0, b0, a1, b1, a3, b3)
	fmt.Printf("%T %T %T %T %T %T %T %T %T %T %T\n", R, All, KB, half, halff, ch, timeout, fl2, mask, cplx, perm)
	fmt.Println(Mon, nDays-1, len(dayNames), len(perDay), table, Day(1)+1, Day(2)-Mon)
	fmt.Println(hl, half, halff, third, small, timeout, ratio*4, mask, minus, ch, string(rune(ch)), str, isBig, flt, fl2, cplx, uint64(maxu), eps, huge, i8c, sz, bits, raw, mode, perm)
	fmt.Println(time.Duration(1.5*float64(time.Second)), time.Duration(ratio*1000)*time.Millisecond, dur(2*time.Minute+30*time.Second), timeout/2, timeout.Seconds()*ratio, 5*timeout > 14*time.Second)
	var n = 3
	fmt.Println(n*KB, n/2*2.0, float64(n)*ratio, float64(n)/2, n<<2+1, n*1e3, time.Duration(n)*time.Second, scale(1/2), scale(1/2.0), scale(third*3), scale(7/2*2), n%small)
	var f32 float32 = 16777217
	var f64 float64 = 1 << 53
	var u8 uint8 = 'a' + 1
	var r rune = '\u00e9'
	var i64 int64 = math.MinInt64
	var u uint = math.MaxUint
	var fc float32 = third
	fmt.Println(f32, f64+1, u8, r, i64, u, fc, float32(0.1)+0.2, f32*ratio, u8-'a', math.MaxInt64, uint32(1<<32-1), 1<<31, int32(-1<<31), 0x7fffffff+1, -0x80000000-1, 4294967296, 1<<40, 3000000000*2, 100000*100000)
	x := 1 << 40
	y := 3000000000
	z := 1<<31 - 1 + 5
	arr := []int64{1 << 35, 2147483648, -2147483649, 65536 * 65536}
	fmt.Println(x, y, z, arr, y*3, 1000000*n*1000000)
	fmt.Printf("%T %T %T %v %v\n", x, y, z, 86400*1000*1000*1000, 24*60*60*1000000000)
	var iv any = 65536 * 65536
	fmt.Println(iv, iv == 4294967296, iv.(int)>>32)
	ms := map[string]int64{"d": 24 * 60 * 60 * 1e9}
	fmt.Println(ms, len(hello[1:3]), hello[0], hello[1], str[1:], raw)
	pts := []P{{1, 2}, {Y: 3}, {}}
	pp := []*P{{1, 2}, nil, {X: 5}}
	mp := map[string]*P{"a": {1, 2}}
	mk := map[P]string{{1, 2}: "k", {}: "z"}
	ms2 := map[string][]P{"a": {{1, 1}}, "b": nil, "c": {}}
	mm := map[string]map[string]int{"a": {"b": 1}, "c": {}}
	aa := [3][2]P{{{1, 1}}, 2: {1: {2, 2}}}
	sp := [...]string{3: "d", 1: "b", "c"}
	fmt.Println(pts, *pp[0], pp[1], pp[2].X, *mp["a"], mk[P{1, 2}], mk[P{}], len(ms2["a"]), ms2["b"] == nil, ms2["c"] == nil, mm, aa, sp, len(sp))
	l := Line{A: P{1, 2}, Tag: &P{3, 4}, L: []P{{5, 6}}, M: map[string]P{"q": {7, 8}}}
	l.In.V = append(l.In.V, &P{9, 9})
	l2 := l
	l2.A.X = 100
	l2.L[0].X = 200
	l2.Tag.X = 300
	fmt.Println(l.A, l2.A, l.L, l.Tag.X, l.M, *l.In.V[0])
	anon := []struct {
		name string
		in   []int
		want map[string]bool
		f    func(int) int
	}{
		{"a", []int{1}, map[string]bool{"x": true}, func(i int) int { return i + n }},
		{name: "b", f: func(i int) int { return i * n }},
	}
	for _, tt := range anon {
		fmt.Print(tt.name, tt.in, tt.want, tt.f(4), " ")
	}
	fmt.Println()
	sl := []rune{'a', 5: 'z', 0x100}
	bs := []byte{'a', "bc"[1], 0xff, 10: 1}
	vowels := [128]bool{'a': true, 'e': true}
	fmt.Println(sl, bs, len(bs), vowels['a'], vowels['b'], string(sl[0]), strings.Repeat("=", KB>>8))
	switch {
	case KB == 1024 && isBig:
		fmt.Println("const switch")
	}
	switch u8 {
	case 'a', 'c':
		fmt.Println("ac")
	case 'a' + 1:
		fmt.Println("b")
	}
	const local, local2 = 5, "l"
	{
		const local = local * 2
		fmt.Print(local, " ")
	}
	fmt.Println(local, local2)
	var fl float64 = 5
	fl /= 2
	fl += 1 << 3
	var i32 int32 = 5
	i32 *= 2.0
	i32 -= 'a'
	fmt.Println(fl, i32, i32/2, float64(i32)/2, 1.5+float64(i32), math.Pi, float32(math.Pi), math.E*2, math.Sqrt2, math.MaxInt8+1, uint8(math.MaxUint8), math.Inf(-1), -5.0/2, -5/2, 0.1+0.2, 0.1*3, 1/3.0+1/3.0, 2/3.0)
}
