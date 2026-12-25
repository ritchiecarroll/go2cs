package main

import (
	"fmt"
	"math"
	"time"
)

const big = 1 << 100
const day = 24 * 60 * 60 * 1000000000
const gib = 1 << 30
const (
	kb = 1 << (10 * (iota + 1))
	mb
	gb
	tb
)

type Size int64
type Mask uint32

func i64(x int64) int64     { return x }
func u64(x uint64) uint64   { return x }
func f64(x float64) float64 { return x }

type C struct {
	N int
	L int64
	D time.Duration
	F float64
}

func main() {

	fmt.Println(big >> 98)
	fmt.Println(1<<40>>38, 1<<33/1024)
	fmt.Println((1<<64 - 1) / 5)
	fmt.Println((1<<63)/2, (1<<62)*2-1+(-1))
	fmt.Println(0x7fffffff + 1)
	fmt.Println(-0x80000000 - 1)
	fmt.Println(3000000000 * 2)
	fmt.Println(100000 * 100000)
	fmt.Println(65536 * 65536)
	fmt.Println(1 << 31)
	fmt.Println(1<<31 - 1 + 5)
	fmt.Println(24 * 60 * 60 * 1000 * 1000 * 1000)
	fmt.Println(2147483647 + 1 - 1)
	a := 100000 * 100000
	b := 24 * 60 * 60 * 1000 * 1000
	c := 1 << 40
	d := 1<<31 | 1
	e := -2147483648 - 1
	f := 10 * 1024 * 1024 * 1024
	fmt.Println(a, b, c, d, e, f)
	var g int64 = 10 * 1024 * 1024 * 1024
	var h uint64 = 1<<63
	var i float64 = 100000 * 100000
	var j Size = 4 * 1024 * 1024 * 1024
	var k time.Duration = 24 * 60 * 60 * 1000 * 1000 * 1000
	var l uint = 1<<32 - 1 + 1
	fmt.Println(g, h, i, j, k, l)
	x := 3
	fmt.Println(x*100000*100000, x*(100000*100000), x+65536*65536, x < 65536*65536, x-5*1024*1024*1024)
	fmt.Println(i64(1024*1024*1024*8), u64(1<<63), f64(1<<40), f64(65536*65536), i64(-(1 << 40)))
	fmt.Println(C{8 * gib, 8 * gib, 100 * day, 4 * gib}, day, 10*gib, gib*gib, tb*4, 5*gb+1)
	fmt.Println(time.Duration(365*24*60*60)*time.Second, 365*24*time.Hour, 86400*1e9*time.Nanosecond)
	s := []int{65536 * 65536, 1 << 35, -1 << 40}
	m := map[int]int{1 << 33: 1 << 34}
	arr := [1 << 3]int{}
	fmt.Println(s, m, len(arr), 7*1e9, 1e9*10, int64(1e18), uint32(1<<32-1))
	if x < 1<<40 && x > -(1<<40) {
		fmt.Println("cmp")
	}
	switch c {
	case 1024 * 1024 * 1024 * 1024:
		fmt.Println("case")
	}
	x += 1 << 36
	x -= 65536 * 65536
	x ^= 1 << 35
	fmt.Println(x, x/(1024*1024*1024*4), x%(100000*100000), x&(1<<36-1), x>>(1<<2))
	var iv any = 70000 * 70000
	n, ok := iv.(int)
	fmt.Println(n, ok, iv == any(4900000000))
	fmt.Println(big/(1<<98), big/1e29, float64(big), big%7, math.MaxUint32+1, math.MaxInt32*2, math.MaxInt32+x*0, -math.MinInt32, math.MaxInt64/2+1, math.MinInt64/-2)
	fmt.Println(float32(1<<24)+1, 1<<24+0.5, 1/2+0.5, 3/2*2.0, 3/2.0*2, 7%4*1.0, 'a'*2, 'a'*1.0, "a"+string(rune('a'+1)), 1<<10/3.0, 5.0/2*2, 1_000_000*1_000_000)
	fmt.Println(Mask(1<<31), Mask(1)<<31|1, ^Mask(0), Size(1)<<40, -Size(1)<<40, Mask(math.MaxUint32)>>1, ^Mask(0)>>4, ^0, ^1<<3, -1>>1, ^uint64(0)>>1, uint64(1)<<63|1)
	fmt.Println(0.1+0.2 == 0.3, 1e400/1e399, 1.0/3*3 == 1, 1<<1.0, 0x1p10, 1e2+1, 0.5+0.5, 2.5*2, 10.0/4, 10/4*4.0)
}
