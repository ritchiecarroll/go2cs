package main

import (
	"cmp"
	"fmt"
	"slices"

	"P3XB/lib"
)

type (
	small uint8
	wide  uint64
	label string
	flag  bool
	I8    int8
	R     rune
)

const (
	prefix = "p"
	most   = 200
	yes    = true
	big    = 1 << 40
)

type cell[T any] struct{ v T }

func (c *cell[T]) set(v T) *cell[T] { c.v = v; return c }

func second[T any](a, b T) T                   { return b }
func last[T any](a T, more ...T) T             { return more[len(more)-1] }
func called[T any](f func(T) T, v T) T         { return f(v) }
func value[K comparable, V any](k K, a, b V) V { return b }
func through[T any](p *T, v T) T               { *p = v; return *p }
func add[T ~uint8](a, b T) T                   { return a + b }
func show[T any](n int, a, b T)                { fmt.Printf("%02d %T=%v\n", n, b, b) }

func p(n int, v any) { fmt.Printf("%02d %T=%v\n", n, v, v) }

func main() {
	n := 4
	s := small(5)

	w := second(s, 200+50)
	w += 10
	p(1, w)
	p(2, second(s, 2.0))
	p(3, second(s, 6/2.0))
	p(4, second(s, 1<<n))
	p(5, second(wide(1), 1<<64-1))
	p(6, second(wide(1), 1<<63))
	p(7, second(uint64(1), 1<<63))
	p(8, second(uint64(1), 1<<64-1))
	p(9, second(uint32(1), 1<<32-1))
	p(10, second(uint(1), 1<<63))
	p(11, second(uintptr(1), ^0&0xff))
	p(12, second(I8(1), -(128)))
	p(13, second(I8(1), 'a'-200))
	p(14, second(uint8(1), 'a'))
	p(15, second(uint8(1), 'a'+1))
	p(16, second(label("a"), prefix))
	p(17, second(label("a"), prefix+prefix))
	p(18, second(label("a"), lib.Pre+"y"))
	p(19, second(lib.Name("a"), lib.Pre))
	p(20, second(lib.Name("a"), `r`+"x"))
	p(21, second(flag(true), n > 2))
	p(22, second(flag(true), yes))
	p(23, second(flag(true), yes && !yes))
	p(24, second(flag(true), lib.Max > 5))
	p(25, second(flag(true), "a" < "b"))
	p(26, second(lib.Level(1), lib.Max+1))
	p(27, second(lib.Level(1), -lib.Max))
	p(28, last(s, 1, 1+2, most+1))
	p(29, slices.Index([]small{1, 3}, 1+2))
	p(30, slices.Contains([]label{"px"}, prefix+"x"))
	p(31, cmp.Compare(small(3), 1+2))
	p(32, cmp.Compare(label("a"), prefix))
	p(33, second[small](250+5, 1))
	p(34, second[flag](n > 2, true))
	p(35, second[label](prefix, "x"))
	p(36, value(label("k"), s, 1+1))
	p(37, value(prefix+"k", s, 1+1))
	p(38, (&cell[small]{}).set(250+5).v)
	p(39, (&cell[label]{}).set(prefix+"z").v)
	p(40, (&cell[flag]{}).set(n > 2).v)
	p(41, through(&s, 2*3))
	p(42, called(func(v label) label { return v + "!" }, prefix+"q"))
	p(43, add(small(250), 3+3))
	p(44, second(s, most))
	p(45, second(s, (most)))
	p(46, second(s, +most))
	p(47, second(wide(1), big*big>>40))
	p(48, second(func() small { return 1 }(), 1+2))
	p(49, second(second(s, 250+1), 250+2))
	p(50, second(any(1), 1+2))
	p(51, second(uint8(200), 100+100))
	p(52, second(flag(true), n > 2 && yes))
	p(53, second(flag(true), !yes))
	p(54, second(R('a'), 'b'+1))
	p(55, second(s, 'a'+1))
	p(56, second(wide(1), most*most))
	p(57, second(uint16(1), 1<<16-1))
	p(58, second(int8(1), -1<<7))
	p(59, second(I8(1), 0x7f))
	func() {
		defer show(60, s, 250+5)
		defer show(61, label("a"), prefix+"d")
		defer show(62, flag(false), n > 2)
	}()
	done := make(chan bool)
	go func() { show(63, s, 5+6); done <- true }()
	<-done
}
