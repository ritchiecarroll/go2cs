package main

import (
	"errors"
	"fmt"
	"net/url"
	"sync/atomic"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

type inner struct{ v, w int }

func (i *inner) Inc()    { i.v++ }
func (i inner) Sum() int { return i.v + i.w }

type full struct {
	p    *int
	b, c int
	s    string
	arr  [3]int
	sa   [2]string
	sl   []int
	m    map[string]int
	in   inner
	f    func(int) int
	a    any
	e    error
	ch   chan int
	anon struct{ q, r int }
	z    struct{}
	ia   [2]inner
}
type fullView struct {
	p    *int
	b, c int
	s    string
	arr  [3]int
	sa   [2]string
	sl   []int
	m    map[string]int
	in   inner
	f    func(int) int
	a    any
	e    error
	ch   chan int
	anon struct{ q, r int }
	z    struct{}
	ia   [2]inner
}

func mk() *full {
	n := 7
	return &full{p: &n, b: 1, c: 2, s: "s", arr: [3]int{1, 2, 3}, sa: [2]string{"x", "y"}, sl: []int{1}, m: map[string]int{"k": 1},
		in: inner{1, 2}, f: func(i int) int { return i * 2 }, a: "any", e: errors.New("e"), ch: make(chan int, 2), ia: [2]inner{{1, 1}, {2, 2}}}
}

func fields() {
	try("read all", func() string {
		w := mk()
		return fmt.Sprint(*(*fullView)(unsafe.Pointer(w)).p, (*fullView)(unsafe.Pointer(w)).b, (*fullView)(unsafe.Pointer(w)).s, (*fullView)(unsafe.Pointer(w)).arr,
			(*fullView)(unsafe.Pointer(w)).sa, (*fullView)(unsafe.Pointer(w)).sl, (*fullView)(unsafe.Pointer(w)).m, (*fullView)(unsafe.Pointer(w)).in,
			(*fullView)(unsafe.Pointer(w)).a, (*fullView)(unsafe.Pointer(w)).e, (*fullView)(unsafe.Pointer(w)).anon, (*fullView)(unsafe.Pointer(w)).z)
	})
	try("store all", func() string {
		w := mk()
		k := 9
		(*fullView)(unsafe.Pointer(w)).p = &k
		(*fullView)(unsafe.Pointer(w)).b = 10
		(*fullView)(unsafe.Pointer(w)).s = "new"
		(*fullView)(unsafe.Pointer(w)).arr = [3]int{4, 5, 6}
		(*fullView)(unsafe.Pointer(w)).sa = [2]string{"p", "q"}
		(*fullView)(unsafe.Pointer(w)).sl = nil
		(*fullView)(unsafe.Pointer(w)).in = inner{8, 9}
		(*fullView)(unsafe.Pointer(w)).a = 5
		(*fullView)(unsafe.Pointer(w)).e = nil
		(*fullView)(unsafe.Pointer(w)).anon = struct{ q, r int }{3, 4}
		(*fullView)(unsafe.Pointer(w)).anon.r = 6
		(*fullView)(unsafe.Pointer(w)).z = struct{}{}
		return fmt.Sprint(*w.p, w.b, w.s, w.arr, w.sa, w.sl == nil, w.in, w.a, w.e == nil, w.anon)
	})
	try("ops", func() string {
		w := mk()
		(*fullView)(unsafe.Pointer(w)).b += 5
		(*fullView)(unsafe.Pointer(w)).b++
		(*fullView)(unsafe.Pointer(w)).b <<= 1
		(*fullView)(unsafe.Pointer(w)).s += "t"
		(*fullView)(unsafe.Pointer(w)).b, (*fullView)(unsafe.Pointer(w)).c = (*fullView)(unsafe.Pointer(w)).c, (*fullView)(unsafe.Pointer(w)).b
		return fmt.Sprint(w.b, w.c, w.s)
	})
	try("array", func() string {
		w := mk()
		(*fullView)(unsafe.Pointer(w)).arr[1] = 20
		(*fullView)(unsafe.Pointer(w)).arr[2]++
		x := (*fullView)(unsafe.Pointer(w)).arr
		x[0] = 99
		sl := (*fullView)(unsafe.Pointer(w)).arr[:]
		sl[0] = 77
		p := &(*fullView)(unsafe.Pointer(w)).arr[1]
		*p++
		(*fullView)(unsafe.Pointer(w)).sa[1] = "yy"
		(*fullView)(unsafe.Pointer(w)).ia[1].v = 30
		(*fullView)(unsafe.Pointer(w)).ia[0].Inc()
		t := 0
		for i, v := range (*fullView)(unsafe.Pointer(w)).arr {
			w.arr[2] = 1000
			t += i * v
		}
		return fmt.Sprint(w.arr, x, sl, t, len((*fullView)(unsafe.Pointer(w)).arr), w.sa, w.ia)
	})
	try("containers", func() string {
		w := mk()
		(*fullView)(unsafe.Pointer(w)).sl = append((*fullView)(unsafe.Pointer(w)).sl, 2, 3)
		(*fullView)(unsafe.Pointer(w)).sl[0] = 11
		(*fullView)(unsafe.Pointer(w)).m["j"] = 5
		(*fullView)(unsafe.Pointer(w)).m["k"]++
		delete((*fullView)(unsafe.Pointer(w)).m, "none")
		(*fullView)(unsafe.Pointer(w)).ch <- 4
		(*fullView)(unsafe.Pointer(w)).ch <- 5
		(*fullView)(unsafe.Pointer(w)).b = <-(*fullView)(unsafe.Pointer(w)).ch
		select {
		case (*fullView)(unsafe.Pointer(w)).c = <-(*fullView)(unsafe.Pointer(w)).ch:
		default:
		}
		return fmt.Sprint(w.sl, w.m, w.b, w.c)
	})
	try("calls", func() (r string) {
		w := mk()
		defer func() { r += fmt.Sprint(" ", w.b) }()
		defer func(i int) { w.b = i }((*fullView)(unsafe.Pointer(w)).b)
		(*fullView)(unsafe.Pointer(w)).b = 50
		(*fullView)(unsafe.Pointer(w)).in.Inc()
		g := (*fullView)(unsafe.Pointer(w)).in.Inc
		g()
		h := (*fullView)(unsafe.Pointer(w)).in.Sum
		w.in.w = 100
		q := &(*fullView)(unsafe.Pointer(w)).in.w
		*q++
		k := &(*fullView)(unsafe.Pointer(w)).in
		k.v++
		done := make(chan int)
		go func() { done <- (*fullView)(unsafe.Pointer(w)).f(21) }()
		f := (*fullView)(unsafe.Pointer(w)).f
		return fmt.Sprint((*fullView)(unsafe.Pointer(w)).f(3), f(4), <-done, h(), (*fullView)(unsafe.Pointer(w)).in.Sum(), w.in, k == &w.in)
	})
	try("flow", func() string {
		w := mk()
		n := 0
		for (*fullView)(unsafe.Pointer(w)).b = 0; (*fullView)(unsafe.Pointer(w)).b < 3; (*fullView)(unsafe.Pointer(w)).b++ {
			n++
		}
		for (*fullView)(unsafe.Pointer(w)).c = range []int{1, 2, 3} {
		}
		switch x := (*fullView)(unsafe.Pointer(w)).a.(type) {
		case string:
			n += len(x)
		}
		switch (*fullView)(unsafe.Pointer(w)).b {
		case 3:
			n += 100
		}
		v, ok := (*fullView)(unsafe.Pointer(w)).a.(string)
		return fmt.Sprint(n, w.b, w.c, v, ok, (*fullView)(unsafe.Pointer(w)).in == inner{1, 2}, (*(*fullView)(unsafe.Pointer(w))).b, ((*fullView)(unsafe.Pointer(w))).b)
	})
	try("unevaluated", func() string {
		return fmt.Sprint(len((*fullView)(nil).arr), unsafe.Sizeof((*fullView)(nil).b), unsafe.Offsetof((*fullView)(nil).c))
	})
	try("nil read", func() string { return fmt.Sprint((*fullView)(nil).b) })
	try("nil var read", func() string { var p *full; return fmt.Sprint((*fullView)(unsafe.Pointer(p)).b) })
	try("nil store order", func() (r string) {
		var p *full
		called := false
		defer func() { recover(); r = fmt.Sprint("called ", called) }()
		(*fullView)(unsafe.Pointer(p)).b = func() int { called = true; return 1 }()
		return ""
	})
}

func (w *full) viaReceiver() int {
	(*fullView)(unsafe.Pointer(w)).b = 41
	(*full)(w).b++
	return (*full)(w).b
}

func main() {
	fields()
	try("receiver", func() string { w := mk(); return fmt.Sprint(w.viaReceiver(), w.b) })
	embeds()
	names()
	generics()
	native()
	defined()
}

var _ = atomic.AddInt32
var _ url.URL
