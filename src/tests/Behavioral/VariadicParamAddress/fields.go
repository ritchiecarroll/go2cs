package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// A pointer into an argument: the address of a field, of an array's element or of a field of one, and the pointer that a
// method takes when it keeps its receiver, is deferred, or is a value. Each needs the arguments in a slice on the heap.

type packInner struct{ k int }

func (i *packInner) up() *packInner { i.k++; return i }
func (i *packInner) add()           { i.k += 5 }

type packItem struct {
	n  int
	mu sync.Mutex
	at atomic.Int32
	in [2]packInner
	packInner
	b packText
}
type packText struct{ s []string }

func (b *packText) w(s string) *packText { b.s = append(b.s, s); return b }
func (c *packItem) inc()                 { c.n++ }
func (c *packItem) lock() func()         { c.mu.Lock(); return c.mu.Unlock }

func g1(in ...packItem) int { defer in[0].inc(); return in[0].n }
func g2(in ...packItem) int { in[0].mu.Lock(); in[0].n++; in[0].mu.Unlock(); return in[0].n }
func g3(in ...packItem) int {
	in[0].at.Add(3)
	in[0].at.Store(in[0].at.Load() + 1)
	return int(in[0].at.Load())
}
func g4(in ...packItem) int {
	in[0].in[1].up()
	in[0].in[1].add()
	in[0].up()
	return in[0].in[1].k*10 + in[0].k
}
func g5(in ...packItem) int { defer in[0].lock()(); in[0].b.w("a").w("b"); return len(in[0].b.s) }
func g6(in ...packItem) int {
	done := make(chan int)
	go func() { in[0].inc(); done <- 1 }()
	return <-done + in[0].n
}
func g7(in ...packItem) int { (in[0].inc)(); (&in[0]).inc(); (*packItem).inc(&in[0]); return in[0].n }
func g8(in ...packItem) int {
	in[0].in[0], in[0].in[1].k = packInner{3}, 4
	in[0].n += 2
	return in[0].in[0].k*10 + in[0].in[1].k + in[0].n
}
func g9(in ...packItem) int {
	for i := range in {
		in[i].inc()
		in[i].up().add()
	}
	s := 0
	for i := range in {
		s += in[i].n + in[i].k
	}
	return s
}
func g10[T any, P interface {
	*T
	inc()
}](in ...T) T {
	P(&in[0]).inc()
	return in[0]
}
func g11(in ...sync.Mutex) bool    { in[0].Lock(); return !in[0].TryLock() }
func g12(in ...atomic.Int64) int64 { return in[0].Add(4) + in[0].Load() }
func g13(in ...packText) string    { return fmt.Sprint(in[0].w("x").w("y").s, in[0].s) }

func a1(in ...packItem) int { p := &in[0].n; *p = 5; return in[0].n }
func a2(in ...packItem) int { p := &in[0].in[1].k; *p = 6; return in[0].in[1].k }
func a3(in ...packItem) int { p := &(in[0]).in[1]; p.k = 7; return in[0].in[1].k }
func a4(in ...packItem) int { s := in[0].in[:]; s[1].k = 8; return in[0].in[1].k }
func a5(in ...packItem) int { f := in[0].inc; f(); f(); return in[0].n }
func a6(in ...packItem) int { p := &in[0].k; *p += 4; return in[0].k }
func a7(in ...*packItem) int {
	p := &in[0].n
	*p += 5
	in[0].inc()
	f := in[0].inc
	f()
	return in[0].n
}
func a8(in ...[2]int) int {
	p := &in[0][1]
	*p = 5
	s := in[1][:]
	s[0] = 6
	return in[0][1]*10 + in[1][0]
}
func a9(in ...packItem) *int { return &in[0].n }
func a10(in ...packItem) int {
	f := func(in ...packInner) int { p := &in[0].k; *p++; return in[0].k }
	return f(in[0].in[0], in[0].packInner)
}

// elementFields runs each function with the caller's slice, which its stores reach, and with arguments of its own.
func elementFields() {
	y := make([]packItem, 1)
	fmt.Println(a1(y...), a2(y...), a3(y...), a4(y...), a5(y...), a6(y...), a7(&y[0]), a10(y...), y[0].n, y[0].in, y[0].k)
	*a9(y...) = 77
	fmt.Println(y[0].n, a1(packItem{}), a2(packItem{}), a3(packItem{}), a4(packItem{}), a5(packItem{}), a6(packItem{}), a7(&packItem{}), a8([2]int{}, [2]int{}), *a9(packItem{n: 4}), a10(packItem{}))
	x := make([]packItem, 2)
	fmt.Println(g1(x...), g2(x...), g3(x...), g4(x...), g5(x...), g6(x...), g7(x...), g8(x...), g9(x...))
	fmt.Println(x[0].n, x[1].n, x[0].in, x[0].k, x[0].at.Load(), x[0].b)
	fmt.Println(g1(packItem{}), g2(packItem{}), g3(packItem{}), g4(packItem{}), g5(packItem{}), g6(packItem{}), g7(packItem{}), g8(packItem{}), g9(packItem{}, packItem{}))
	v := g10[packItem](packItem{n: 2})
	fmt.Println(v.n, g11(sync.Mutex{}), g12(atomic.Int64{}), g13(packText{}))
}
