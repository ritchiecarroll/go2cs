package main

import (
	"errors"
	"fmt"
	"iter"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"tw1/lib"
)

func load(n int, d time.Duration) iter.Seq[int] {
	time.Sleep(d)
	return func(yield func(int) bool) {
		for i := range 3 {
			if !yield(n + i) {
				return
			}
		}
	}
}

// waits calls a function that can wait inside the iterator itself, before, between and after the values.
func waits(n int) iter.Seq[int] {
	time.Sleep(time.Millisecond)
	return func(yield func(int) bool) {
		time.Sleep(time.Millisecond)
		for i := range n {
			if !yield(i) {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}
}

// two has two literals that can become iterators, and a variable that both capture and that changes after the wait.
func two(first bool, c chan int) iter.Seq[int] {
	sum := 1
	sum += <-c
	if first {
		return func(yield func(int) bool) {
			sum++
			yield(sum)
		}
	}
	sum += <-c
	return func(yield func(int) bool) {
		for range 2 {
			sum += 10
			if !yield(sum) {
				return
			}
		}
	}
}

// inner has a literal inside the iterator, and one beside it that waits.
func inner(c chan int) iter.Seq[string] {
	get := func() int { return <-c }
	a := get()
	return func(yield func(string) bool) {
		f := func(x int) string { a += x; return strconv.Itoa(a) }
		for i := range 2 {
			if !yield(f(i + 1)) {
				return
			}
		}
	}
}

// addressed captures a variable whose address the function takes, and one that a goroutine writes before the return.
func addressed(c chan int) iter.Seq[int] {
	n := 0
	p := &n
	*p = <-c
	var wg sync.WaitGroup
	m := 0
	wg.Add(1)
	go func() { defer wg.Done(); m = <-c }()
	wg.Wait()
	return func(yield func(int) bool) {
		if !yield(n) {
			return
		}
		if !yield(m) {
			return
		}
	}
}
func generic[T any](v T, c chan T) iter.Seq[T] {
	w := <-c
	return func(yield func(T) bool) {
		if !yield(v) {
			return
		}
		yield(w)
	}
}

type arrays struct{ a [2]int }

func (s arrays) cells(c chan int) iter.Seq2[int, [2]int] {
	s.a[1] = <-c
	return func(yield func(int, [2]int) bool) {
		for i := range s.a {
			s.a[0]++
			if !yield(i, s.a) {
				return
			}
		}
	}
}
func deferred(c chan int, log *[]string) iter.Seq[int] {
	defer func() { *log = append(*log, "deferred") }()
	v := <-c
	return func(yield func(int) bool) { yield(v) }
}
func selects(a, b chan int) iter.Seq[int] {
	var got []int
	for range 2 {
		select {
		case v := <-a:
			got = append(got, v)
		case v := <-b:
			got = append(got, -v)
		}
	}
	slices.Sort(got)
	return func(yield func(int) bool) {
		for _, v := range got {
			if !yield(v) {
				return
			}
		}
	}
}
func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			err, _ := e.(error)
			fmt.Println(name, "recovered:", e, errors.Is(err, lib.ErrBad))
		}
	}()
	f()
}
func send(vs ...int) chan int {
	c := make(chan int)
	go func() {
		for _, v := range vs {
			time.Sleep(time.Millisecond)
			c <- v
		}
		close(c)
	}()
	return c
}

func sheet() {
	p := fmt.Println
	for v := range load(1, time.Millisecond) {
		p("load", v)
	}
	for v := range lib.Load(2, time.Millisecond) {
		if v == 21 {
			break
		}
		p("lib load", v)
	}
	for v := range waits(2) {
		time.Sleep(time.Millisecond)
		p("waits", v)
	}
	for _, first := range []bool{true, false} {
		s := two(first, send(5, 6))
		for range 2 {
			for v := range s {
				p("two", first, v)
			}
		}
	}
	for v := range inner(send(7)) {
		p("inner", v)
	}
	for v := range addressed(send(8, 9)) {
		p("addressed", v)
	}
	for v := range generic("g", func() chan string { c := make(chan string); go func() { c <- "w" }(); return c }()) {
		p("generic", v)
	}
	for i, a := range (arrays{[2]int{1, 2}}).cells(send(30)) {
		a[1]++
		p("cells", i, a)
	}
	var log []string
	for v := range deferred(send(11), &log) {
		p("deferred", v, log)
	}
	for v := range selects(send(1, 2), nil) {
		p("selects", v)
	}
	for k, v := range lib.Gate(send(3)) {
		p("gate", k, v)
	}
	try("gate nil", func() {
		c := make(chan int)
		close(c)
		for range lib.Gate(c) {
		}
	})
	s := lib.NewStore("a", "b", "c")
	for r := range s.Rows() {
		for q := range s.Held(time.Millisecond) {
			p("rows", r, q, s.Uses())
			if q == r {
				break
			}
		}
	}
	for _, n := range []int{0, 2, 1} {
		for v := range lib.Early(n, send(4-n*3)) {
			p("early", n, v)
		}
	}
	try("early nil", func() {
		for range lib.Early(-1, nil) {
		}
	})
	for when := range 4 {
		try("bad "+strconv.Itoa(when), func() {
			for v := range lib.Bad(when) {
				p("bad", when, v)
			}
		})
	}
	next, stop := iter.Pull(load(5, time.Millisecond))
	a, ok := next()
	p("pull", a, ok)
	stop()
	p(slices.Collect(lib.Load(6, time.Millisecond)), slices.Collect(waits(3)))
	f := load
	p(slices.Collect(f(7, time.Millisecond)))
}

func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	_, t, _ := strings.Cut(string(b), "Threads:\t")
	t, _, _ = strings.Cut(t, "\n")
	return t
}

var (
	wg   sync.WaitGroup
	sum  atomic.Int64
	gate chan struct{}
	pipe chan int
	st   = lib.NewStore("x", "yy")
)

const wait = 400 * time.Millisecond

func storm(name string, n int) {
	sum.Store(0)
	gate = make(chan struct{})
	pipe = make(chan int, n)
	t := time.Now()
	for i := range n {
		wg.Add(1)
		switch name {
		case "load":
			go doLoad(i)
		case "lib":
			go doLib(i)
		case "held":
			go doHeld(i)
		case "channel":
			go doChannel(i)
		case "early":
			go doEarly(i)
		case "body":
			go doBody(i)
		case "inside":
			go doInside(i)
		case "panics":
			go doPanics(i)
		}
	}
	close(gate)
	time.Sleep(wait / 2)
	th := threads()
	for i := range n {
		pipe <- i
	}
	wg.Wait()
	fmt.Println("storm", name, sum.Load())
	fmt.Fprintln(os.Stderr, name, time.Since(t).Round(time.Millisecond), "threads", th, runtime.NumGoroutine())
}

func doLoad(i int) {
	defer wg.Done()
	<-gate
	for v := range load(i, wait) {
		sum.Add(int64(v))
	}
}

func doLib(i int) {
	defer wg.Done()
	<-gate
	for v := range lib.Load(i, wait) {
		if v%10 == 2 {
			break
		}
		sum.Add(int64(v))
	}
}

func doHeld(i int) {
	defer wg.Done()
	<-gate
	for r := range st.Held(wait) {
		sum.Add(int64(len(r)))
	}
}

func doChannel(i int) {
	defer wg.Done()
	<-gate
	for v := range generic(1, pipe) {
		sum.Add(int64(v))
	}
}

func doEarly(i int) {
	defer wg.Done()
	<-gate
	for v := range lib.Early(i%2, pipe) {
		sum.Add(int64(v))
	}
}

func doBody(i int) {
	defer wg.Done()
	<-gate
	for v := range load(i, 0) {
		time.Sleep(wait)
		sum.Add(int64(v))
	}
}

func doInside(i int) {
	defer wg.Done()
	<-gate
	for v := range pauses(wait) {
		sum.Add(int64(v))
	}
}

func doPanics(i int) {
	defer wg.Done()
	defer func() {
		if recover() != nil {
			sum.Add(1)
		}
	}()
	<-gate
	for v := range fails(i%3, wait) {
		sum.Add(int64(v))
	}
}

func main() {
	sheet()
	n := 2000
	if len(os.Args) > 1 {
		n, _ = strconv.Atoi(os.Args[1])
	}
	for _, name := range []string{"load", "lib", "held", "channel", "early", "body", "inside", "panics"} {
		if len(os.Args) < 3 || os.Args[2] == name {
			storm(name, n)
		}
	}
}

// pauses waits inside the iterator.
func pauses(d time.Duration) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range 2 {
			time.Sleep(d)
			if !yield(i) {
				return
			}
		}
	}
}

// fails panics before the wait, after it, or in the iterator.
func fails(when int, d time.Duration) iter.Seq[int] {
	if when == 0 {
		panic("before")
	}
	time.Sleep(d)
	if when == 1 {
		panic("after")
	}
	return func(yield func(int) bool) {
		if !yield(5) {
			return
		}
		panic("inside")
	}
}
