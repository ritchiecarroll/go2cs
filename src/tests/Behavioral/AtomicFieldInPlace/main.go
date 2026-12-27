package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

// A call of an atomic's method on a field reads and writes that field: through a receiver, a parameter, a pointer local,
// a pointer field, a nested struct, a package variable, an element and a call's result. go, defer and a method value
// take the field's address when the statement runs, whatever the pointer is set to later.

type counters struct {
	hits  atomic.Int64
	on    atomic.Bool
	small atomic.Int32
	word  atomic.Uint32
	big   atomic.Uint64
	ptr   atomic.Uintptr
	any   atomic.Value
}

type server struct {
	name  string
	stats counters
	next  *server
	mu    sync.Mutex
}

type embeds struct {
	counters
	label string
}

type padded struct {
	flag byte
	n    atomic.Int64
	text string
}

type box[T any] struct {
	value T
	uses  atomic.Int32
}

func (b *box[T]) get() T { b.uses.Add(1); return b.value }

func (c *counters) hit() int64        { return c.hits.Add(1) }
func (s *server) hit() int64          { return s.stats.hits.Add(1) }
func (s *server) hitNext() int64      { return s.next.stats.hits.Add(1) }
func through(s *server) int64         { return s.stats.hits.Add(1) }
func newServer(name string) *server   { return &server{name: name} }
func (s *server) self() *server       { return s }
func recovered(what string, f func()) { defer func() { fmt.Println(what, recover()) }(); f() }
func slow(v int64) int64              { runtime.Gosched(); return v }
func received(c chan int64) int64     { return <-c }

var global server
var globalPointer = newServer("global pointer")

func roots() {
	s := newServer("a")
	s.next = newServer("b")
	fmt.Println("receiver", s.hit(), s.stats.hit(), "parameter", through(s))
	fmt.Println("pointer local", s.stats.hits.Add(10), s.stats.hits.Load())
	fmt.Println("pointer field", s.next.stats.hits.Add(5), s.hitNext(), s.next.stats.hits.Load())
	fmt.Println("package variable", global.stats.hits.Add(3), global.stats.hits.Load(), globalPointer.stats.hits.Add(4), globalPointer.stats.hits.Load())
	fmt.Println("call result", s.self().stats.hits.Add(100), s.stats.hits.Load())

	var value server
	fmt.Println("value local", value.stats.hits.Add(7), value.hit(), value.stats.hits.Load())

	all := []server{{}, {}}
	byName := map[string]*server{"x": s}
	array := [2]counters{}
	fmt.Println("element", all[1].stats.hits.Add(2), all[1].stats.hits.Load(), byName["x"].stats.hits.Add(1000), array[1].hits.Add(6), array[1].hits.Load())

	e := &embeds{label: "e"}
	fmt.Println("promoted", e.hits.Add(8), e.counters.hits.Load(), e.hit())

	p := &padded{text: "t"}
	fmt.Println("beside others", p.n.Add(9), p.flag, p.text)

	b := &box[string]{value: "generic"}
	fmt.Println(b.get(), b.get(), b.uses.Load())
}

func kinds() {
	c := &counters{}
	c.on.Store(true)
	fmt.Println(c.on.Load(), c.on.Swap(false), c.on.CompareAndSwap(false, true), c.on.Load())
	fmt.Println(c.small.Add(-3), c.small.And(12), c.small.Or(2), c.small.Load())
	fmt.Println(c.word.Add(^uint32(0)), c.word.And(0xF0), c.word.Or(1), c.word.Load())
	fmt.Println(c.big.Add(1<<40), c.big.Swap(5), c.big.CompareAndSwap(5, 6), c.big.CompareAndSwap(5, 7), c.big.Load())
	c.ptr.Store(77)
	fmt.Println(c.ptr.Load(), c.ptr.Add(1))
	fmt.Println(c.any.Load(), c.any.CompareAndSwap(nil, "first"), c.any.Swap("second"), c.any.Load())
	recovered("another type:", func() { c.any.Store(1) })
}

func later() {
	first, second := newServer("first"), newServer("second")
	s := first

	add := s.stats.hits.Add
	load := s.stats.hits.Load
	s = second
	add(1)
	fmt.Println("method value", load(), first.stats.hits.Load(), second.stats.hits.Load())

	func() {
		s := first
		defer s.stats.hits.Add(10)
		defer func() { s.stats.hits.Add(100) }()
		s = second
	}()
	fmt.Println("defer", first.stats.hits.Load(), second.stats.hits.Load())

	var wg sync.WaitGroup
	wg.Add(1)
	s = first
	s.next = &server{}
	go func() { defer wg.Done(); s.stats.hits.Add(1000) }()
	wg.Wait()
	done := make(chan bool)
	s.stats.any.Store(1)
	grow := s.stats.hits.Add
	go grow(10000)
	s = second
	go func() {
		for first.stats.hits.Load() != 11011 {
			runtime.Gosched()
		}
		done <- true
	}()
	<-done
	fmt.Println("go", first.stats.hits.Load(), second.stats.hits.Load())
}

// The argument may park the goroutine, move its stack, or set the pointer.
func arguments() {
	s := newServer("args")
	c := make(chan int64)
	go func() { c <- 4 }()
	fmt.Println(s.stats.hits.Add(received(c)), s.stats.hits.Add(slow(3)), s.stats.hits.Load())

	go func() { c <- 40 }()
	s.stats.hits.Store(<-c)
	fmt.Println(s.stats.hits.Load(), s.stats.hits.CompareAndSwap(slow(40), slow(41)), s.stats.hits.Load())

	go func() { c <- 1; c <- 2; c <- 3 }()
	s.stats.hits.Add(received(c))
	wait := func() int64 { return <-c }
	s.stats.hits.Add(wait())
	if s.stats.hits.Add(received(c)) == 47 {
		fmt.Println("parked arguments", s.stats.hits.Load())
	}

	kept := s
	set := func() int64 { s = newServer("other"); return 1 }
	kept.stats.hits.Add(set())
	fmt.Println(kept.stats.hits.Load(), s.name, s.stats.hits.Load())
}

func closures(s *server) {
	var value server
	var wg sync.WaitGroup
	local := s

	for range 8 {
		wg.Go(func() {
			for range 1000 {
				s.stats.hits.Add(1)
				local.stats.small.Add(1)
				value.stats.hits.Add(1)
				global.stats.big.Add(1)
			}
		})
	}

	wg.Wait()
	fmt.Println(s.stats.hits.Load(), local.stats.small.Load(), value.stats.hits.Load(), global.stats.big.Load())
}

func nils() {
	var s *server
	recovered("nil pointer:", func() { s.stats.hits.Add(1) })
	recovered("nil receiver:", func() { s.hit() })
	recovered("nil next:", func() { newServer("x").next.stats.hits.Load() })
	recovered("nil parameter:", func() { through(nil) })
	recovered("nil method value:", func() { _ = s.stats.hits.Add })
}

func allocations() {
	s := newServer("allocs")
	s.next = newServer("next")
	var total int64

	for i := range 100 {
		total += s.stats.hits.Add(int64(i)) + s.next.stats.hits.Add(1)
	}

	fmt.Println("total", total)
}

func main() {
	roots()
	kinds()
	later()
	arguments()
	closures(newServer("shared"))
	nils()
	allocations()
}
