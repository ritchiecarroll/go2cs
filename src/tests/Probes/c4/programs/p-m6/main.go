package main

import (
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
)

type Conn interface{ Close() error }
type tcp struct{ id int }

func (c *tcp) Close() error { return nil }

type Err struct{ c int }

func (e *Err) Error() string { return "E" }

type Val struct{ n int }

func (Val) Close() error { return nil }

func main() {
	// registry keyed by connection
	var conns sync.Map
	c := &tcp{1}
	conns.Store(c, "alice")
	var i Conn = c
	name, ok := conns.Load(i)
	fmt.Println("load via interface:", name, ok)
	_, loaded := conns.LoadOrStore(i, "bob")
	conns.Delete(i)
	n := 0
	conns.Range(func(k, v any) bool { n++; return true })
	fmt.Println("loaded:", loaded, "left:", n)

	// callback receiving the interface deletes what the owner stored
	var open sync.Map
	for k := range 3 {
		open.Store(&tcp{k}, k)
	}
	open.Range(func(k, v any) bool { open.Delete(k.(Conn)); return true })
	n = 0
	open.Range(func(k, v any) bool { n++; return true })
	fmt.Println("open left:", n)

	// value receiver
	var vals sync.Map
	vals.Store(Val{1}, 1)
	_, ok = vals.Load(Conn(Val{1}))
	fmt.Println("value:", ok)

	// std types
	p1, p2 := net.Pipe()
	defer p2.Close()
	var m sync.Map
	m.Store(p1, 1)
	_, a := m.Load(io.Reader(p1))
	_, b := m.Load(io.Closer(p1))
	_, d := m.Load(any(p1))
	fmt.Println("net.Conn:", a, b, d)

	// CompareAndSwap / CompareAndDelete values
	var s sync.Map
	s.Store("k", c)
	fmt.Println("cas:", s.CompareAndSwap("k", i, 2))
	s.Store("k", i)
	fmt.Println("cas2:", s.CompareAndSwap("k", c, 2))
	s.Store("k", c)
	fmt.Println("cad:", s.CompareAndDelete("k", i))
	var av atomic.Value
	av.Store(c)
	fmt.Println("atomic.Value:", av.CompareAndSwap(i, &tcp{2}))

	// plain map control
	pm := map[any]string{c: "alice"}
	_, ok = pm[i]
	fmt.Println("map:", ok)
}
