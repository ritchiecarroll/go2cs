package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if len(s) > 90 {
				s = s[:90]
			}
			fmt.Println(name+": panic:", s)
		}
	}()
	fmt.Println(name+":", f())
}

type strHdr struct {
	p *byte
	n int
}
type sliP struct {
	p    uintptr
	n, c int
}
type sliU struct {
	p    unsafe.Pointer
	n, c int
}
type sliN struct {
	p    unsafe.Pointer
	n, c int32
}
type strP struct {
	p uintptr
	n int
}
type eface struct{ typ, data unsafe.Pointer }
type iface struct {
	tab  *int
	data unsafe.Pointer
}

func headers() {
	try("slice uintptr read", func() string { s := []int{1, 2, 3}; return fmt.Sprint((*sliP)(unsafe.Pointer(&s)).n, (*sliP)(unsafe.Pointer(&s)).c) })
	try("slice uintptr store", func() string { s := []int{1, 2, 3}; (*sliP)(unsafe.Pointer(&s)).n = 1; return fmt.Sprint(s) })
	try("slice uintptr store, named", func() string { s := []int{1, 2, 3}; h := (*sliP)(unsafe.Pointer(&s)); h.n = 1; return fmt.Sprint(s) })
	try("slice pointer store", func() string { s := []int{1, 2, 3}; (*sliU)(unsafe.Pointer(&s)).n = 1; return fmt.Sprint(s) })
	try("slice pointer data store", func() string { s, u := []int{1, 2, 3}, []int{4, 5, 6}; (*sliU)(unsafe.Pointer(&s)).p = unsafe.Pointer(&u[0]); return fmt.Sprint(s) })
	try("string uintptr store", func() string { s := "hello"; (*strP)(unsafe.Pointer(&s)).n = 2; return s })
	try("string uintptr read", func() string { s := "hello"; return fmt.Sprint((*strP)(unsafe.Pointer(&s)).n) })
	try("eface read", func() string { n := 5; var i any = &n; return fmt.Sprint(*(*int)((*eface)(unsafe.Pointer(&i)).data)) })
	try("eface store", func() string { a, b := 1, 2; var i any = &a; (*eface)(unsafe.Pointer(&i)).data = unsafe.Pointer(&b); return fmt.Sprint(*i.(*int)) })
	try("eface store, named", func() string { a, b := 1, 2; var i any = &a; e := (*eface)(unsafe.Pointer(&i)); e.data = unsafe.Pointer(&b); return fmt.Sprint(*i.(*int)) })
	try("eface op", func() string { a := [2]int{1, 2}; var i any = &a[0]; (*eface)(unsafe.Pointer(&i)).data = unsafe.Add((*eface)(unsafe.Pointer(&i)).data, 8); return fmt.Sprint(*i.(*int)) })
	try("iface read", func() string { n := 5; var i any = &n; return fmt.Sprint(*(*int)((*iface)(unsafe.Pointer(&i)).data)) })
	try("reflect style type word", func() string { var i, j any = 5, "x"; return fmt.Sprint((*eface)(unsafe.Pointer(&i)).typ == (*eface)(unsafe.Pointer(&j)).typ) })
	try("eface type store", func() string { var i, j any = 5, int(6); (*eface)(unsafe.Pointer(&i)).typ = (*eface)(unsafe.Pointer(&j)).typ; return fmt.Sprint(i) })
}

type src struct {
	p    *int
	u    uint64
	a, b uint32
	f    float64
	ok   bool
	k    [2]int32
	s    string
	sl   []int
	i    any
	in   struct{ x, y int32 }
	fn   func() int
	w    int
}

func mk() *src {
	n := 7
	return &src{&n, 0x1111111122222222, 3, 4, 1.5, true, [2]int32{5, 6}, "str", []int{1, 2}, 9, struct{ x, y int32 }{7, 8}, func() int { return 3 }, 42}
}

type vSplit struct { // u as two halves, a and b as one word, f as bits, k as one word, in as one word
	p      *int
	lo, hi uint32
	ab     uint64
	f      uint64
	ok     uint8
	k      int64
	s      string
	sl     []int
	i      any
	in     int64
	fn     func() int
	w      int
}
type vRef struct { // references read as numbers and other references
	p  uintptr
	u  int64
	ab [2]uint32
	f  float64
	ok bool
	k  struct{ a, b int32 }
	s  struct {
		p unsafe.Pointer
		n int
	}
	sl []uint
	i  any
	in [2]int32
	fn unsafe.Pointer
	w  uint
}
type vSwap struct { // a number where the source holds a pointer, and the reverse, later fields shifted
	u uint64
	p *int
	r [4]uint64
	w int
}
type vShort struct {
	p *int
	u uint64
}

func mixed() {
	try("halves", func() string {
		w := mk()
		r := fmt.Sprintf("%x %x", (*vSplit)(unsafe.Pointer(w)).lo, (*vSplit)(unsafe.Pointer(w)).hi)
		return r
	})
	try("halves store", func() string { w := mk(); (*vSplit)(unsafe.Pointer(w)).hi = 0xf; return fmt.Sprintf("%x", w.u) })
	try("joined", func() string { return fmt.Sprintf("%x", (*vSplit)(unsafe.Pointer(mk())).ab) })
	try("joined store", func() string { w := mk(); (*vSplit)(unsafe.Pointer(w)).ab = 0x500000006; return fmt.Sprint(w.a, w.b) })
	try("float bits", func() string { return fmt.Sprintf("%x", (*vSplit)(unsafe.Pointer(mk())).f) })
	try("float bits store", func() string { w := mk(); (*vSplit)(unsafe.Pointer(w)).f = 0x4000000000000000; return fmt.Sprint(w.f) })
	try("bool as byte", func() string { return fmt.Sprint((*vSplit)(unsafe.Pointer(mk())).ok) })
	try("array as word", func() string { return fmt.Sprintf("%x", (*vSplit)(unsafe.Pointer(mk())).k) })
	try("array as word store", func() string { w := mk(); (*vSplit)(unsafe.Pointer(w)).k = 0x100000002; return fmt.Sprint(w.k) })
	try("struct as word", func() string { return fmt.Sprintf("%x", (*vSplit)(unsafe.Pointer(mk())).in) })
	try("struct as word store", func() string { w := mk(); (*vSplit)(unsafe.Pointer(w)).in = 0x100000002; return fmt.Sprint(w.in) })
	try("same fields", func() string {
		w := mk()
		(*vSplit)(unsafe.Pointer(w)).s += "!"
		(*vSplit)(unsafe.Pointer(w)).sl[0] = 9
		(*vSplit)(unsafe.Pointer(w)).i = "new"
		(*vSplit)(unsafe.Pointer(w)).w++
		return fmt.Sprint(w.s, w.sl, w.i, w.w, *(*vSplit)(unsafe.Pointer(w)).p, (*vSplit)(unsafe.Pointer(w)).fn())
	})
	try("pointer as number", func() string { return fmt.Sprint((*vRef)(unsafe.Pointer(mk())).p != 0) })
	try("sign", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).u = -1; return fmt.Sprintf("%x", w.u) })
	try("two numbers as array", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).ab[1] = 40; return fmt.Sprint((*vRef)(unsafe.Pointer(w)).ab, w.b) })
	try("array as struct", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).k.b = 60; return fmt.Sprint((*vRef)(unsafe.Pointer(w)).k, w.k) })
	try("string as struct", func() string { return fmt.Sprint((*vRef)(unsafe.Pointer(mk())).s.n) })
	try("string as struct store", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).s.n = 1; return w.s })
	try("slice of another type", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).sl[1] = 20; return fmt.Sprint((*vRef)(unsafe.Pointer(w)).sl, w.sl) })
	try("struct as array", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).in[0] = 70; return fmt.Sprint((*vRef)(unsafe.Pointer(w)).in, w.in) })
	try("last word", func() string { w := mk(); (*vRef)(unsafe.Pointer(w)).w++; return fmt.Sprint(w.w) })
	try("swapped number", func() string { return fmt.Sprint((*vSwap)(unsafe.Pointer(mk())).u != 0) })
	try("swapped tail", func() string { w := mk(); return fmt.Sprintf("%x", (*vSwap)(unsafe.Pointer(w)).r[0]) })
	try("swapped last", func() string { w := mk(); (*vSwap)(unsafe.Pointer(w)).w = 5; return fmt.Sprint((*vSwap)(unsafe.Pointer(w)).w, w.w) })
	try("short view", func() string { w := mk(); (*vShort)(unsafe.Pointer(w)).u++; return fmt.Sprintf("%x %d", w.u, *(*vShort)(unsafe.Pointer(w)).p) })
	try("interior", func() string { w := mk(); (*struct4)(unsafe.Pointer(&w.u)).c = 30; return fmt.Sprint(w.a, w.b) })
	try("slice of refs, element", func() string { s := []src{*mk(), *mk()}; (*vShort)(unsafe.Pointer(&s[1])).u = 1; return fmt.Sprint(s[0].u, s[1].u) })
}

type struct4 struct{ a, b, c, d uint32 }
type same struct {
	p *int
	n int
}
type sameView struct {
	p *int
	n int
}

func speed() {
	buf := make([]byte, 64)
	q := unsafe.Pointer(&buf[0])
	w, arr := &same{}, &[4]uint32{}
	loop := func(name string, f func(int)) {
		f(200000)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t := time.Now()
		f(2000000)
		d := time.Since(t)
		runtime.ReadMemStats(&b)
		println("SPEED", name, int(d.Nanoseconds()/2000000), "ns", int((b.TotalAlloc-a.TotalAlloc)/2000000), "B")
	}
	loop("native", func(n int) {
		for i := 0; i < n; i++ {
			(*struct4)(q).c += uint32(i)
		}
	})
	loop("array view", func(n int) {
		for i := 0; i < n; i++ {
			(*struct4)(unsafe.Pointer(arr)).c += uint32(i)
		}
	})
	loop("struct view", func(n int) {
		for i := 0; i < n; i++ {
			(*sameView)(unsafe.Pointer(w)).n += i
		}
	})
	loop("same type", func(n int) {
		for i := 0; i < n; i++ {
			(*same)(w).n += i
		}
	})
}

func main() {
	headers()
	mixed()
	speed()
}
