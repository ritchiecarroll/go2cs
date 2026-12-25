package main

import (
	"fmt"
	"math"
	"slices"
	"sync"
	"time"
	"unicode/utf8"
)

type (
	Small uint8
	I16   int16
	Wide  uint64
	Ptr   uintptr
	F32   float32
	Cx    complex64
	Name  string
	Flag  bool
	Day   int8
)

const (
	Mon Day = iota
	Tue
)

const (
	kA = iota + 1
	kB
	kC
)

func (d Day) String() string { return fmt.Sprintf("day%d", int8(d)) }

func two[T any](a, b T) T { return b }
func say[T any](a T, bs ...T) {
	fmt.Printf("%T %v", a, a)
	for _, b := range bs {
		fmt.Printf(" %T %v", b, b)
	}
	fmt.Println()
}

type Opt[T any] struct{ v T }

func (o *Opt[T]) Or(v T) T { return v }
func some[T any](v, w T) *Opt[T] { return &Opt[T]{w} }

type Num interface{ ~uint8 | ~int16 | ~uint64 }

func inner[N Num](x N) N {
	y := two(x, 1+2)
	return two(y, 3) + two(two(x, 4*2), (5))
}
func outer[N Num](x N) { say(x, 1+2, N(3), inner(x)) }

func sum[T Num](init T, vs ...T) T {
	for _, v := range vs {
		init += v
	}
	return init
}

func kv[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

var pkg = two(Small(1), 250+5)

func main() {
	n := 3
	s := Small(5)
	say(two(uint64(1), 1<<63+1), math.MaxUint64-1, 1<<63)
	say(two(Wide(1), 1<<63+1), math.MaxUint64-1, math.MaxInt64+1)
	say(two(Ptr(1), 1<<20+1), 0xff<<8|1)
	say(two(uint32(1), math.MaxUint32-1), ^0&0xffff)
	say(two(I16(1), math.MinInt16+1), -(1<<4), +3, 7%4, 7/2, 7&^2)
	say(two(F32(1), math.Pi*2), 1/3.0, 1<<3, 7/2, -(2.5), 'a'+0.5)
	say(two(Cx(1), 1+2i), 2*3i, 3+4, (1i))
	say(two(float64(1), 7/2), 1/2.0, math.Pi/2)
	say(two(Mon, 1+1), Tue, Tue+1, 3-1)
	say(two(time.Second, 5*1000), 2*time.Second, 1+1)
	say(two(s, kB+kC), kA, kC*2, utf8.UTFMax+1, 3, 'x'-'a')
	say(two(s, 1<<n), s<<1, s+1+2, -s)
	say(two(uint8(5), 1<<n), 200+55)
	say(two(Name("a"), "b"+"c"), ("d"), "e"+Name("f"), Name("g")+"h"+"i")
	say(two(Flag(false), n == 3), !(n == 3), n > 1 || n > 2, s > 1+2, Flag(n > 2) && n > 1, false || true)
	say(some(s, 200+50).Or(1+2))
	say(some(Name("q"), "r"+"s").v)
	outer(s)
	outer(I16(300))
	outer(Wide(1 << 40))
	fmt.Println(sum(s, 100+50, 100+1), sum(I16(30000), 2000+768), pkg)
	m := map[Name]Small{}
	kv(m, "k"+"1", 200+1)
	kv(m, ("k2"), 1+1)
	kv(m, "k3", 7)
	mf := map[Flag]I16{}
	kv(mf, n > 2, -(3))
	fmt.Println(m, mf)
	func() {
		defer say(s, 1+2, 9)
		defer say(Name("a"), "x"+"y")
		defer say(Flag(true), n > 2)
		defer say(I16(4), -(-4))
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); say(s, 2+2) }()
	wg.Wait()
	done := make(chan bool)
	go func(c chan bool) { c <- two(true, n > 2) }(done)
	fmt.Println(<-done)
	f := two[Small]
	fmt.Println(f(1+2, 200+50)+10, slices.Max([]Small{two(s, 3*3)}))
	fs := []func(Small) Small{func(x Small) Small { return two(x, 7+1) }}
	fmt.Printf("%T %v\n", fs[0](1), fs[0](1))
	var e any = two(s, 1+2)
	switch v := e.(type) {
	case int32:
		fmt.Println("int32", v)
	case Small:
		fmt.Println("Small", v+254)
	}
	am := map[any]int{two(s, 1+2): 1}
	fmt.Println(am[Small(3)])
}
