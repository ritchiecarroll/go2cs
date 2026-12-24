package main

import (
	"fmt"
	"sync"
)

// A panic that goes past functions with deferred calls of their own before a handler reads its stack: an unlock, a deferred call
// registered on another path, a function that recovers and panics again, recursion, a method, a closure, a generic function. Go
// keeps all of them on the stack.
var qnever bool

type qstore struct {
	mu   sync.Mutex
	data map[string]int
}

func (s *qstore) set(k string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k]++
}

func qcond(s *qstore) {
	if qnever {
		defer fmt.Println("never")
	}
	s.set("k")
}

func qrecurse(d int, s *qstore) {
	defer func() {}()
	if d > 0 {
		qrecurse(d-1, s)
		return
	}
	qcond(s)
}

func qagain(f func()) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprint(r, ", again"))
		}
	}()
	f()
}

func qgeneric[T any](v T, f func(T)) {
	defer func() {}()
	f(v)
}

//go:noinline
func qplain(f func()) { f() }

//go:noinline
func qclosure(s *qstore) {
	inner := func() {
		defer func() {}()
		qplain(func() { qrecurse(1, s) })
	}
	inner()
}

func qpassing(s *qstore) {
	defer func() { recover() }()
	defer pshow("on its way out", nil)
	defer func() {}()
	qrecurse(1, s)
}

func panicPaths() {
	s := &qstore{}
	pkind("past an unlock", func() { s.set("k") })
	pkind("past a call not deferred", func() { qcond(s) })
	pkind("past a recursion", func() { qrecurse(2, s) })
	pkind("raised again on the way", func() { qagain(func() { s.set("k") }) })
	pkind("raised again twice", func() { qagain(func() { qplain(func() { qagain(func() { qcond(s) }) }) }) })
	pkind("past a generic function", func() { qgeneric(s, qcond) })
	pkind("past a closure", func() { qclosure(s) })
	pkind("past sync.Once", func() { new(sync.Once).Do(func() { s.set("k") }) })
	qpassing(s)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		pkind("in a goroutine", func() { qcond(s) })
	}()
	wg.Wait()
	s.mu.Lock()
	fmt.Println("unlocked each time")
}
