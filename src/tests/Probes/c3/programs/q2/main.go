package main

import (
	"fmt"
	"sync"
	"time"
)

type Msg struct {
	id   int
	data [4]byte
	resp chan [4]byte
}
type Log struct {
	mu   sync.Mutex
	ring [4][2]int
	n    int
}

func (l *Log) Add(e [2]int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ring[l.n%len(l.ring)] = e
	l.n++
}
func (l *Log) Snap() [4][2]int { l.mu.Lock(); defer l.mu.Unlock(); return l.ring }

type W struct {
	arr [2]int
	fn  func() [2]int
}

func gen(n int) <-chan [2]int {
	c := make(chan [2]int)
	go func() {
		defer close(c)
		var a [2]int
		for i := range n {
			a[0], a[1] = i, i*i
			c <- a
		}
	}()
	return c
}

func seq(a *[3]int) func(func([3]int) bool) {
	return func(y func([3]int) bool) {
		for i := range a {
			a[i]++
			if !y(*a) {
				return
			}
		}
	}
}

func main() {
	c := make(chan Msg)
	go func() {
		for m := range c {
			m.data[0]++
			m.resp <- m.data
		}
	}()
	r := make(chan [4]byte, 1)
	m := Msg{1, [4]byte{1, 2, 3, 4}, r}
	c <- m
	got := <-r
	c <- m
	got2 := <-r
	got2[1] = 0
	close(c)
	fmt.Println("01", m.data, got, got2)
	var all [][2]int
	for a := range gen(4) {
		all = append(all, a)
	}
	fmt.Println("02", all)
	l := &Log{}
	e := [2]int{}
	for i := range 6 {
		e[0] = i
		l.Add(e)
	}
	s := l.Snap()
	l.Add([2]int{9, 9})
	fmt.Println("03", s, l.ring)
	q := make(chan [2]int, 3)
	x := [2]int{1, 1}
	for i := range 3 {
		x[1] = i
		select {
		case q <- x:
		default:
		}
	}
	x[0] = 50
	fmt.Println("04", <-q, <-q, <-q)
	var got3 [2]int
	g3 := got3[:]
	q <- x
	select {
	case got3 = <-q:
	case <-time.After(time.Second):
	}
	fmt.Println("05", got3, g3)
	sl := make([][2]int, 2)
	q <- x
	sl[1] = <-q
	x[1] = 51
	fmt.Println("06", sl, x)
	var ok bool
	mp := map[string][2]int{}
	q <- x
	mp["k"], ok = <-q
	x[1] = 52
	fmt.Println("07", mp, ok)
	arr := [3]int{}
	var seen [][3]int
	for v := range seq(&arr) {
		v[0] = -1
		seen = append(seen, v)
	}
	fmt.Println("08", arr, seen)
	var wg sync.WaitGroup
	res := [4][2]int{}
	for i := range res {
		wg.Go(func() { res[i] = [2]int{i, i}; res[i][1]++ })
	}
	wg.Wait()
	fmt.Println("09", res)
	w := W{arr: [2]int{1, 2}}
	w.fn = func() [2]int { return w.arr }
	w2 := w
	w2.arr[0] = 5
	z := w2.fn()
	z[1] = 6
	fmt.Println("10", w.arr, w2.arr, z)
	func(a [2]int) {
		f := func() { a[0]++ }
		f()
		f()
		fmt.Println("11", a, w.arr)
	}(w.arr)
	b := [2]int{1, 2}
	h := func() [2]int { return b }
	b2 := h()
	b[0] = 7
	b3 := h()
	b3[1] = 8
	fmt.Println("12", b, b2, b3)
	defer func(a [2]int) { fmt.Println("18", a, b) }(h())
	b[0] = 8
	oc := sync.OnceValue(func() [2]int { return b })
	o1 := oc()
	o1[0] = 99
	fmt.Println("13", oc(), o1, b)
	pool := sync.Pool{New: func() any { return new([2]int) }}
	pp := pool.Get().(*[2]int)
	pp[0] = 3
	fmt.Println("14", *pp)
	cc := make(chan *[2]int, 1)
	cc <- &b
	(<-cc)[1] = 77
	fmt.Println("15", b)
	ca := [2]chan [1]int{make(chan [1]int, 1), make(chan [1]int, 1)}
	cb := ca
	cb[1] <- [1]int{4}
	fmt.Println("16", <-ca[1], ca == cb)
	fs := [3]func() int{}
	for i := range fs {
		fs[i] = func() int { i *= 2; return i }
	}
	fmt.Println("17", fs[2](), fs[2](), fs[1]())
}
