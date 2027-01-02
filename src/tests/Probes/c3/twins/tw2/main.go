package main

import (
	"context"
	"fmt"
	"iter"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

func nap() { time.Sleep(time.Millisecond) }
func get(c chan int) int {
	return <-c
}
func feed(vs []int) chan int {
	c := make(chan int)
	go feeder(c, vs)
	return c
}
func feeder(c chan int, vs []int) {
	for _, v := range vs {
		nap()
		c <- v
	}
	close(c)
}

type item struct {
	n int
	a [2]int
}
type box struct {
	mu   sync.Mutex
	cond *sync.Cond
	rows []item
	m    map[string]int
	on   func(int)
}

// params: every parameter is changed after the wait and before it, and the literal changes them too
func params(n int, s string, a [2]int, it item, xs []int, c chan int) iter.Seq2[int, string] {
	n++
	a[0]++
	n += <-c
	s += "!"
	it.a[1] = <-c
	xs = append(xs, n)
	return func(yield func(int, string) bool) {
		n *= 2
		it.n++
		for i, x := range xs {
			a[1] += x
			if !yield(i+n, fmt.Sprint(s, a, it, len(xs))) {
				return
			}
		}
		s += "?"
	}
}

// branches: an iterator in each branch, with waits between them, in a switch, in a loop and after one
func branches(k int, c chan int) iter.Seq[int] {
	for i := 0; ; i++ {
		v := get(c)
		switch {
		case v == k:
			w := <-c
			return func(yield func(int) bool) {
				for j := range 2 {
					if !yield(v*100 + w + i + j) {
						return
					}
				}
			}
		case v > 5:
			return func(yield func(int) bool) { yield(-v) }
		case v == 0:
			nap()
			return nil
		}
	}
}

// nested: the literal ranges over another function that waits, and calls one that parks
func nested(c chan int) iter.Seq[int] {
	t := <-c
	return func(yield func(int) bool) {
		nap()
		for v := range branches(1, feed([]int{1, 2})) {
			t += v
		}
		for i := range 2 {
			t += get(feed([]int{i}))
			if !yield(t) {
				return
			}
		}
	}
}

// literals: one that waits before the return, one in the iterator that waits, one that is yielded
func literals(c chan int) iter.Seq[func() int] {
	add := func(a int) int { nap(); return a + <-c }
	x := add(1)
	x = add(x)
	return func(yield func(func() int) bool) {
		slow := func() int { nap(); x++; return x }
		if !yield(slow) {
			return
		}
		if !yield(func() int { return x * 10 }) {
			return
		}
	}
}
func (b *box) all(ctx context.Context) iter.Seq2[int, item] {
	b.mu.Lock()
	for len(b.rows) == 0 {
		b.cond.Wait()
	}
	rows := b.rows
	b.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil
	case <-time.After(time.Millisecond):
	}
	return func(yield func(int, item) bool) {
		for i, r := range rows {
			r.a[0] += i
			b.on(i)
			if !yield(i, r) {
				return
			}
		}
	}
}
func (b box) keys(c chan int) iter.Seq[string] {
	<-c
	ks := slices.Sorted(maps.Keys(b.m))
	return func(yield func(string) bool) {
		for _, k := range ks {
			if !yield(k) {
				return
			}
		}
	}
}

type pair[K comparable, V any] struct {
	k K
	v V
}

func (p pair[K, V]) once(c chan int) iter.Seq2[K, V] {
	n := <-c
	return func(yield func(K, V) bool) {
		for range n {
			if !yield(p.k, p.v) {
				return
			}
		}
	}
}
func mapped[T, U any](s iter.Seq[T], f func(T) U, c chan int) iter.Seq[U] {
	var us []U
	for t := range s {
		<-c
		us = append(us, f(t))
	}
	return func(yield func(U) bool) {
		for _, u := range us {
			if !yield(u) {
				return
			}
		}
	}
}
func text(c chan int, b []byte) iter.Seq[string] {
	n := <-c
	return func(yield func(string) bool) {
		s := string(b[:n])
		b[0] = 'X'
		if s == "ab" && !yield(s) {
			return
		}
		for w := range strings.FieldsSeq(string(b)) {
			b[1]++
			n += len(w)
		}
		if !yield(string(b)) {
			return
		}
		if !yield(s) {
			return
		}
	}
}
func where() string {
	pc := make([]uintptr, 8)
	fs := runtime.CallersFrames(pc[:runtime.Callers(2, pc)])
	var out []string
	for {
		f, more := fs.Next()
		if strings.HasPrefix(f.Function, "main.") {
			out = append(out, fmt.Sprint(f.Function[5:], ":", f.Line))
		}
		if !more {
			return strings.Join(out, " ")
		}
	}
}
func placed(c chan int) iter.Seq[string] {
	a := where()
	<-c
	b := where()
	return func(yield func(string) bool) {
		if !yield(a) {
			return
		}
		if !yield(b) {
			return
		}
	}
}
func tuple(c chan int) (iter.Seq[int], error) {
	n, ok := <-c
	if !ok {
		return nil, fmt.Errorf("closed")
	}
	return func(yield func(int) bool) { yield(n) }, nil
}
func outer(n int, c chan int) iter.Seq[int] {
	if n%2 == 0 {
		<-c
		return branches(3, c)
	}
	return nested(c)
}
func guard(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "recovered", e)
		}
	}()
	f()
}

func main() {
	p := fmt.Println
	for range 2 {
		s := params(1, "s", [2]int{1, 2}, item{3, [2]int{4, 5}}, []int{7, 8}, feed([]int{10, 20}))
		for range 2 {
			for k, v := range s {
				p("params", k, v)
			}
		}
	}
	for _, vs := range [][]int{{4, 3, 9}, {1, 8}, {2, 0}, {}} {
		guard("branches", func() {
			for v := range branches(3, feed(vs)) {
				p("branches", v)
			}
		})
	}
	for v := range nested(feed([]int{1000})) {
		p("nested", v)
	}
	for f := range literals(feed([]int{5, 6})) {
		p("literals", f(), f())
	}
	b := &box{m: map[string]int{"y": 1, "x": 2}}
	b.cond = sync.NewCond(&b.mu)
	seen := 0
	b.on = func(i int) { seen += i + 1 }
	go func() {
		nap()
		b.mu.Lock()
		b.rows = []item{{1, [2]int{1, 1}}, {2, [2]int{2, 2}}, {3, [2]int{3, 3}}}
		b.mu.Unlock()
		b.cond.Broadcast()
	}()
	for i, r := range b.all(context.Background()) {
		r.a[1] = 99
		p("box", i, r, seen)
		if i == 1 {
			break
		}
	}
	p(b.rows)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b.rows = b.rows[:1]
	guard("cancelled", func() {
		for range b.all(ctx) {
			p("either")
		}
		panic("none")
	})
	for k := range (box{m: b.m}).keys(feed([]int{1})) {
		p("keys", k)
	}
	for k, v := range (pair[string, [2]int]{"k", [2]int{1, 2}}).once(feed([]int{2})) {
		v[0]++
		p("pair", k, v)
	}
	for u := range mapped(branches(3, feed([]int{3, 1})), func(i int) string { nap(); return fmt.Sprint("u", i) }, feed([]int{1, 1})) {
		p("mapped", u)
	}
	for s := range text(feed([]int{2}), []byte("ab cd")) {
		p("text", s)
	}
	for s := range placed(feed([]int{1})) {
		p("placed", s)
	}
	q, err := tuple(feed([]int{5}))
	p(slices.Collect(q), err)
	_, err = tuple(feed(nil))
	p(err)
	for n := range 2 {
		for v := range outer(n, feed([]int{1, 3, 7})) {
			p("outer", n, v)
		}
	}
	var wg sync.WaitGroup
	res := make([]string, 50)
	for i := range res {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range branches(i%4+1, feed([]int{4, 3, 2, 1, 9})) {
				for k, w := range params(v, "z", [2]int{}, item{}, nil, feed([]int{i, i})) {
					res[i] += fmt.Sprint(k, w, ";")
				}
			}
		}()
	}
	wg.Wait()
	p(strings.Join(res, "\n"))
	next, stop := iter.Pull2(params(1, "p", [2]int{}, item{}, []int{1, 2}, feed([]int{1, 1})))
	p(next())
	stop()
	for range placed(nil2()) {
	}
}
func nil2() chan int {
	c := make(chan int)
	close(c)
	var w sync.WaitGroup
	w.Add(1)
	go lastly(&w)
	w.Wait()
	return c
}
func lastly(w *sync.WaitGroup) { defer w.Done(); last() }
func last()                    { fail(feed([]int{1})) }
func fail(c chan int) {
	for v := range bad(c) {
		fmt.Println(v)
	}
}
func bad(c chan int) iter.Seq[int] {
	v := <-c
	if v == 1 {
		time.Sleep(time.Millisecond)
	}
	return func(yield func(int) bool) { yield(v) }
}
