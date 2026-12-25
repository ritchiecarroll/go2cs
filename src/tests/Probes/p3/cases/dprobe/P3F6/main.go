// Bytes allocated by one call of a function that defers one method call.
package main

import (
	"fmt"
	"sync"
)

var allocBytes = func() int64 { return 424242 }

type closer interface{ Close() error }
type resetter interface{ Reset() }

type conn struct{ n int }

func (c *conn) Close() error { c.n++; return nil }
func (c *conn) Reset()       { c.n++ }

type srv struct {
	mu sync.Mutex
	l  sync.Locker
	c  closer
	p  *conn
	n  int
}

func mutexLocal(mu *sync.Mutex) { mu.Lock(); defer mu.Unlock() }
func (s *srv) mutexField()      { s.mu.Lock(); defer s.mu.Unlock(); s.n++ }
func (s *srv) lockerField()     { s.l.Lock(); defer s.l.Unlock(); s.n++ }
func (s *srv) closerField()     { s.n += s.p.n; _ = s.c; defer s.c.Close(); s.n++ }
func (s *srv) ptrField()        { s.p.Reset(); defer s.p.Close(); s.n++ }
func ptrClose(p *conn)          { defer p.Close() }
func ptrReset(p *conn)          { defer p.Reset() }
func ifaceClose(c closer)       { defer c.Close() }
func ifaceReset(r resetter)     { defer r.Reset() }
func lockerLocal(l sync.Locker) { l.Lock(); defer l.Unlock() }

func measure(name string, f func()) {
	for i := 0; i < 3000; i++ {
		f()
	}
	const n = 20000
	before := allocBytes()
	for i := 0; i < n; i++ {
		f()
	}
	fmt.Println(name, (allocBytes()-before)/n)
}

func main() {
	var mu sync.Mutex
	p := &conn{}
	s := &srv{l: &sync.Mutex{}, c: p, p: p}
	measure("mutex local", func() { mutexLocal(&mu) })
	measure("mutex field", func() { s.mutexField() })
	measure("locker field", func() { s.lockerField() })
	measure("closer field", func() { s.closerField() })
	measure("pointer field", func() { s.ptrField() })
	measure("pointer close", func() { ptrClose(p) })
	measure("pointer reset", func() { ptrReset(p) })
	measure("interface close", func() { ifaceClose(p) })
	measure("interface reset", func() { ifaceReset(p) })
	measure("locker local", func() { lockerLocal(&mu) })
}
