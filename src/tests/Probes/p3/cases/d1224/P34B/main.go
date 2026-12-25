// Deferred and started calls with constant expressions as arguments.
package main

import (
	"fmt"
	"time"
)

type Flag bool
type Name string
type MyInt int

const (
	scale  = 10
	fscale = 10.0
	big    = 1 << 40
	cB     = true
	cS     = "cs"
)

type rec struct{ out []string }

func (r *rec) add(k string, v any) { r.out = append(r.out, fmt.Sprintf("%s=%v", k, v)) }
func (r *rec) i(n int)             { r.add("i", n) }
func (r *rec) i64(n int64)         { r.add("i64", n) }
func (r *rec) u64(n uint64)        { r.add("u64", n) }
func (r *rec) u8(n uint8)          { r.add("u8", n) }
func (r *rec) f(x float64)         { r.add("f", x) }
func (r *rec) r(c rune)            { r.add("r", c) }
func (r *rec) s(s string)          { r.add("s", s) }
func (r *rec) n(s Name)            { r.add("n", s) }
func (r *rec) b(b bool)            { r.add("b", b) }
func (r *rec) fl(b Flag)           { r.add("fl", b) }
func (r *rec) d(d time.Duration)   { r.add("d", d) }
func (r *rec) my(m MyInt)          { r.add("my", m) }
func (r *rec) any(v any)           { r.add("any", fmt.Sprintf("%T:%v", v, v)) }
func (r *rec) vs(ns ...int)        { r.add("vs", ns) }
func (r *rec) two(a int, s string) { r.add("two", fmt.Sprint(a, s)) }
func (r rec) val(n int) string     { return fmt.Sprint("val", n) }

type taker interface {
	i(n int)
	f(x float64)
}

type outer struct{ *rec }

type box[T any] struct{ got []T }

func (b *box[T]) push(v T) { b.got = append(b.got, v) }

func gpush[T any](dst *[]T, v T) { *dst = append(*dst, v) }

func methods() []string {
	r := &rec{}
	func() {
		defer r.i(5 << 1)
		defer r.i(scale * 2)
		defer r.i(1 << 40)
		defer r.i(big / 3)
		defer r.i(7 / 2)
		defer r.i(len("abc") + 1)
		defer r.i(-scale)
		defer r.i(^0)
		defer r.i64(1<<62 + 1)
		defer r.u64(1<<64 - 1)
		defer r.u8('a' + 1)
		defer r.u8(^0 & 0xff)
		defer r.f(7 / 2)
		defer r.f(7 / 2.0)
		defer r.f(scale / 4)
		defer r.f(fscale / 4)
		defer r.r('a' + 1)
	}()
	return r.out
}

func texts() []string {
	r := &rec{}
	func() {
		defer r.s("a" + "b")
		defer r.s(cS + "x")
		defer r.n("a" + "b")
		defer r.n(cS + "x")
		defer r.b(!cB)
		defer r.b(1 < 2)
		defer r.fl(scale > 5)
		defer r.d(2 * time.Second)
		defer r.d(scale * 3)
		defer r.my(scale << 2)
		defer r.any(5 << 1)
		defer r.any(scale * 2.5)
		defer r.any('a' + 1)
		defer r.any("a" + "b")
		defer r.vs(1<<3, scale*2, 7/2)
		defer r.two(scale+1, cS+"y")
	}()
	return r.out
}

func others() []string {
	r := &rec{}
	var t taker = r
	o := outer{r}
	b := &box[int]{}
	bf := &box[float64]{}
	var ints []int
	f := r.i
	func() {
		defer t.i(scale * 2)
		defer t.f(1 << 3)
		defer o.i(5 << 1)
		defer f(3 << 2)
		defer b.push(5 << 1)
		defer bf.push(7 / 2)
		defer gpush(&ints, 5<<1)
		defer gpush[int](&ints, scale*3)
		defer fmt.Sprint(r.val(1 << 4))
	}()
	return append(r.out, fmt.Sprint(b.got, bf.got, ints))
}

func started() []string {
	r := &rec{}
	done := make(chan bool)
	wait := func(start func()) { start(); <-done }
	fin := func(n int) { done <- n > 0 }
	wait(func() { go func() { r.i(0); done <- true }() })
	wait(func() { go fin(1 << 3) })
	wait(func() { go fin(scale * 2) })
	c := col(make(chan string))
	go c.i(5 << 1)
	a := <-c
	go c.f(scale / 4)
	b := <-c
	go c.s("a" + "b")
	return append(r.out, a, b, <-c)
}

type col chan string

func (c col) i(n int)     { c <- fmt.Sprint("i", n) }
func (c col) f(x float64) { c <- fmt.Sprint("f", x) }
func (c col) s(s string)  { c <- "s" + s }

func main() {
	fmt.Println(1, methods())
	fmt.Println(2, texts())
	fmt.Println(3, others())
	fmt.Println(4, started())
}
