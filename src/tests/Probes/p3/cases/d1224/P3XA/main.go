package main

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"P3XA/lib"
)

type (
	Celsius int
	I64     int64
	I32     int32
	U16     uint16
	F64     float64
	F32     float32
	C128    complex128
	Alias   = Celsius
)

const (
	most = 200
	bigc = 1 << 40
	fl   = 2.5
	neg  = -3
)

type cell[T any] struct{ v T }

func (c *cell[T]) set(v T) *cell[T] { c.v = v; return c }

func second[T any](a, b T) T                   { return b }
func last[T any](a T, more ...T) T             { return more[len(more)-1] }
func called[T any](f func(T) T, v T) T         { return f(v) }
func value[K comparable, V any](k K, a, b V) V { return b }
func show[T any](n int, a, b T)                { fmt.Printf("%02d %T=%v\n", n, b, b) }

func p(n int, v any) { fmt.Printf("%02d %T=%v\n", n, v, v) }

func main() {
	const local = 3
	n := 4
	c := Celsius(5)
	f := 1.5
	d := time.Duration(5)

	p(1, second(c, 1+2))
	p(2, second(c, most+1))
	p(3, second(c, bigc>>38))
	p(4, second(I64(5), 1<<40))
	p(5, second(I64(5), bigc+1))
	p(6, second(I64(1), 1<<62))
	p(7, second(I64(5), -1<<63))
	p(8, second(I32(5), 'a'+1))
	p(9, second(I32(5), 1<<30))
	p(10, second(c, local*2))
	p(11, second(c, neg-1))
	p(12, second(F64(1.5), 1+2))
	p(13, second(F64(1.5), 7/2))
	p(14, second(F64(1.5), 7/2.0))
	p(15, second(F64(1.5), fl*2))
	p(16, second(F64(1.5), 1<<3))
	p(17, second(F64(1), 1e3))
	p(18, second(F32(1.5), 7/2))
	p(19, second(F32(1.5), 1.0/4))
	p(20, second(f, 7/2))
	p(21, second(1.5, 7/2))
	p(22, second(float32(1), 7/2))
	p(23, second(f, 1<<3))
	p(24, second(f, 9%4))
	p(25, second(d, 1e9))
	p(26, second(time.Second, 2*1000))
	p(27, second(time.Second, 1<<20))
	p(28, second(c, 6/2.0))
	p(29, second(C128(1), 2i+1))
	p(30, second(complex(1, 2), 1+2))
	p(31, second(C128(1), (2)))
	p(32, second(c, 1<<n))
	p(33, second(c, 1<<62))
	p(34, (&cell[Celsius]{}).set(1+2).v)
	p(35, last(c, 1, 1+2, most))
	p(36, second[Celsius](1+2, 3*4))
	p(37, second[float64](1, 7/2))
	p(38, called(func(v Celsius) Celsius { return v + 1 }, 20+5))
	p(39, value("k", c, 1+1))
	p(40, second(second(c, 1+2), 3+4))
	p(41, second(Alias(5), 2*most))
	p(42, lib.Second(lib.Count(1), lib.Max+1))
	p(43, second(lib.Count(1), lib.Big>>30))
	p(44, cmp.Compare(d, 1<<10))
	p(45, cmp.Compare(c, -(1)))
	p(46, slices.Index([]Celsius{1, 3}, 1+2))
	p(47, slices.Contains([]F64{3}, 7/2))
	p(48, slices.Contains([]float64{3}, 7/2))
	p(49, second(d, 2*time.Second/1e3))
	p(50, second(c, (7/2)+(1)))
	p(51, second(I64(5), 0x7fffffffffffffff))
	p(52, second(I64(5), -0x8000000000000000))
	p(53, second(U16(5), 1<<15))
	p(54, second(F64(1), 1<<62))
	p(55, second(F64(1), 10/4*1.0))
	show(56, c, 1+2)
	func() {
		defer show(57, c, 3+4)
		defer show(58, F64(1), 7/2)
	}()
	done := make(chan bool)
	go func() { show(59, c, 5+6); done <- true }()
	<-done
}
