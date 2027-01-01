// `s := string(b)` copies the bytes: a write to them through any other name must not show in s. Each function here writes
// them in its own way while s is still read. kept() has nothing that writes, and its s stays a view.
package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type reader struct{ buf []byte }

func (r *reader) next() { r.buf[0] = 'X' }

// the method writes the bytes through r, while s is live
func viaField(r *reader) bool {
	b := r.buf
	s := string(b)
	r.next()
	return s == "fig"
}

// a local of a func literal, the writer a sibling literal
func viaClosure(key []byte) bool {
	mutate := func() { key[0] = 'X' }
	f := func() bool {
		s := string(key)
		mutate()
		return s == "fig"
	}
	return f()
}

// two parameters over one array
func viaParam(a, b []byte) bool {
	s := string(a)
	b[0] = 'X'
	return s == "fig"
}

var shared = []byte("fig")

func touch() { shared[0] = 'X' }

func viaGlobal() bool {
	s := string(shared)
	touch()
	return s == "fig"
}

// the source is an alias made in the function
func viaLocalAlias() bool {
	a := []byte("fig")
	b := a[:]
	s := string(a)
	b[0] = 'X'
	return s == "fig"
}

// repeated conversions in place share one temporary
func inPlaceAfterWrite(r *reader) (bool, bool) {
	b := r.buf
	x := string(b) == "fig"
	r.next()
	y := string(b) == "fig"
	return x, y
}

// the other operand of a comparison cannot write
func callOperand(r *reader) bool {
	return string(r.buf) == r.changed()
}

func (r *reader) changed() string { r.next(); return "fig" }

// a write in a loop, after the read in the text
func inLoop(r *reader) (n int) {
	b := r.buf
	s := string(b)
	for i := 0; i < 2; i++ {
		if s == "fig" {
			n++
		}
		r.next()
	}
	return
}

// append into the spare capacity of a shorter slice, and copy
func viaAppend(a []byte) (bool, bool) {
	c := a[:0]
	s := string(a)
	c = append(c, 'X')
	x := s == "fig"
	t := string(a)
	d := a[1:]
	copy(d, "zz")
	return x, t == "Xig" && len(c) == 1
}

// another goroutine writes
func viaChannel(a []byte) (bool, byte) {
	go_, done := make(chan int), make(chan int)
	w := a[:1]
	go func() { <-go_; w[0] = 'X'; done <- 1 }()
	s := string(a)
	go_ <- 1
	<-done
	return s == "fig", s[0]
}

// the writer is the other operand, the index and a sibling argument
func viaOperand(r *reader) (bool, byte, string) {
	b := r.buf
	s := string(b)
	x := s == r.changed()
	r.buf[0] = 'f'
	t := string(b)
	y := t[r.zero()]
	r.buf[0] = 'f'
	u := string(b)
	return x, y, fmt.Sprint(u == "fig", r.zero())
}

func (r *reader) zero() int { r.next(); return 0 }

// through a pointer, a struct and an array
func viaPointer() (bool, bool, bool) {
	var a [3]byte
	b := a[:]
	p := &a
	s := string(b)
	*p = [3]byte{1, 2, 3}
	x := s == "\x00\x00\x00"
	h := struct{ in [3]byte }{}
	d := h.in[:]
	t := string(d)
	h.in = [3]byte{1}
	y := t == "\x00\x00\x00"
	q := &a[0]
	u := string(b)
	*q = 9
	return x, y, u == "\x01\x02\x03"
}

// a switch: a clause writes, the code after it reads
func viaSwitch(r *reader, k int) bool {
	b := r.buf
	s := string(b)
	switch k {
	case 1:
		r.next()
	case 2:
	}
	return s == "fig"
}

// a goroutine started before the conversion, held back by a lock
func viaEarlierGoroutine(b []byte) bool {
	w := b[:1]
	var mu sync.Mutex
	done := make(chan bool)
	mu.Lock()
	go func() {
		mu.Lock()
		w[0] = 'X'
		mu.Unlock()
		close(done)
	}()
	s := string(b)
	mu.Unlock()
	<-done
	return s == "fig"
}

// a deferred call reads s where the defer stands
func viaDefer(r *reader) (n int) {
	b := r.buf
	s := string(b)
	defer func(x bool, y int) { n += y; fmt.Println("defer", x) }(s == "fig", len(s))
	r.next()
	return 4
}

// a wider number over the same bytes
func viaWider(b []byte) bool {
	c := b[:]
	w := unsafe.Slice((*uint32)(unsafe.Pointer(&c[0])), 1)
	s := string(b)
	w[0] = 0
	return s == "figs"
}

// KEPT VIEWS: nothing can write before the last read
func kept(b []byte, n map[string]int, c chan int) int {
	s := string(b)
	if s == "a" {
		fmt.Println("a")
		return 1
	} else if s == "b" {
		fmt.Println("b")
		return 2
	}
	n["x"]++
	total := 0
	for i := 0; i < len(s); i++ {
		if s[i] == 'i' {
			total += int(s[i])
		}
	}
	switch s {
	case "fig":
		c <- total
	}
	return total + len(s)
}

func writes() {
	nr := func() *reader { return &reader{[]byte("fig")} }
	fmt.Println("field", viaField(nr()))
	fmt.Println("closure", viaClosure([]byte("fig")))
	k := []byte("fig")
	fmt.Println("param", viaParam(k, k))
	fmt.Println("global", viaGlobal())
	fmt.Println("local", viaLocalAlias())
	fmt.Println(inPlaceAfterWrite(nr()))
	fmt.Println("operand", callOperand(nr()))
	fmt.Println("loop", inLoop(nr()))
	fmt.Println(viaAppend([]byte("fig")))
	fmt.Println(viaChannel([]byte("fig")))
	fmt.Println(viaOperand(nr()))
	fmt.Println(viaPointer())
	fmt.Println("switch", viaSwitch(nr(), 1), viaSwitch(nr(), 2))
	fmt.Println("goroutine", viaEarlierGoroutine([]byte("fig")))
	fmt.Println(viaDefer(nr()))
	fmt.Println("wider", viaWider([]byte("figs")))
	c := make(chan int, 1)
	fmt.Println("kept", kept([]byte("fig"), map[string]int{}, c), kept([]byte("a"), nil, c), kept([]byte("b"), nil, c), <-c)
	order()
}
