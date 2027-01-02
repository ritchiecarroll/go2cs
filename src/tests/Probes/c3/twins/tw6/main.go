package main

import (
	"fmt"
	"iter"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"tw6/lib"
)

const d = 250 * time.Millisecond

func seq(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			if !yield(i) {
				return
			}
		}
	}
}

// both waits before it returns the iterator, and in it.
func both(n int) iter.Seq[int] {
	time.Sleep(d)
	return func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			if !yield(i) {
				return
			}
		}
	}
}

// kept says what it does after a false yield in two statements.
func kept(n int) iter.Seq[int] {
	time.Sleep(d)
	return func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			more := yield(i)
			if !more {
				return
			}
		}
	}
}
func named(n int) iter.Seq[int] {
	time.Sleep(d)
	f := func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			if !yield(i) {
				return
			}
		}
	}
	return f
}
func keptDirect() (s int) {
	for x := range kept(3) {
		s += x + 1
	}
	return
}
func namedDirect() (s int) {
	for x := range named(3) {
		s += x + 1
	}
	return
}
func bothDirect() (s int) {
	for x := range both(3) {
		s += x + 1
	}
	return
}
func bothVariable() (s int) {
	q := both(3)
	for x := range q {
		s += x + 1
	}
	return
}
func bothCalled() (s int) {
	q := both(3)
	q(func(x int) bool { s += x + 1; return true })
	return
}
func sleeps() int { time.Sleep(3 * d); return 1 }

// other has a form that stays a delegate: it does more after a false yield.
func other(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			if !yield(i) {
				sum.Add(1)
				return
			}
		}
	}
}

func direct() (s int) {
	for x := range seq(3) {
		s += x + 1
	}
	return
}
func variable() (s int) {
	q := seq(3)
	for x := range q {
		s += x + 1
	}
	return
}
func take(q iter.Seq[int]) (s int) {
	for x := range q {
		s += x + 1
	}
	return
}
func generic[T any](q iter.Seq[T]) (s int) {
	for range q {
		s++
	}
	return
}

type holder struct{ q iter.Seq[int] }

func (h holder) field() (s int) {
	for x := range h.q {
		s += x + 1
	}
	return
}
func called() (s int) {
	seq(3)(func(x int) bool { s += x + 1; return true })
	return
}
func calledVariable() (s int) {
	q := seq(3)
	q(func(x int) bool { s += x + 1; return true })
	return
}
func pulled() (s int) {
	next, stop := iter.Pull(seq(3))
	defer stop()
	for {
		x, ok := next()
		if !ok {
			return
		}
		s += x + 1
	}
}
func collect() int  { return len(slices.Collect(seq(3))) }
func collect2() int { return len(maps.Collect((&lib.T{N: 3, D: d}).All())) }
func library() (s int) {
	for x := range lib.Seq(3, d) {
		s += x + 1
	}
	return
}
func method() (s int) {
	t := &lib.T{N: 3, D: d}
	for i, v := range t.All() {
		s += i + len(v)
	}
	return
}
func otherDirect() (s int) {
	for x := range other(3) {
		s += x + 1
	}
	return
}
func otherCalled() (s int) {
	other(3)(func(x int) bool { s += x + 1; return true })
	return
}
func literal() (s int) {
	for x := range func(yield func(int) bool) {
		time.Sleep(2 * d)
		_ = yield(1) && yield(2)
	} {
		s += x
	}
	return
}

var logger = lib.New(2 * d)

func printf() int { return logger.Printf("%d %s", 7, "x") }

var (
	wg  sync.WaitGroup
	sum atomic.Int64
)

func dodirect()         { defer wg.Done(); sum.Add(int64(direct())) }
func dovariable()       { defer wg.Done(); sum.Add(int64(variable())) }
func dotake()           { defer wg.Done(); sum.Add(int64(take(seq(3)))) }
func dogeneric()        { defer wg.Done(); sum.Add(int64(generic(seq(3)))) }
func dofield()          { defer wg.Done(); sum.Add(int64(holder{seq(3)}.field())) }
func docalled()         { defer wg.Done(); sum.Add(int64(called())) }
func docalledVariable() { defer wg.Done(); sum.Add(int64(calledVariable())) }
func dopulled()         { defer wg.Done(); sum.Add(int64(pulled())) }
func docollect()        { defer wg.Done(); sum.Add(int64(collect())) }
func docollect2()       { defer wg.Done(); sum.Add(int64(collect2())) }
func dolibrary()        { defer wg.Done(); sum.Add(int64(library())) }
func domethod()         { defer wg.Done(); sum.Add(int64(method())) }
func dootherDirect()    { defer wg.Done(); sum.Add(int64(otherDirect())) }
func dootherCalled()    { defer wg.Done(); sum.Add(int64(otherCalled())) }
func doliteral()        { defer wg.Done(); sum.Add(int64(literal())) }
func doprintf()         { defer wg.Done(); sum.Add(int64(printf())) }
func dobothDirect()     { defer wg.Done(); sum.Add(int64(bothDirect())) }
func dobothVariable()   { defer wg.Done(); sum.Add(int64(bothVariable())) }
func dobothCalled()     { defer wg.Done(); sum.Add(int64(bothCalled())) }
func dobothTake()       { defer wg.Done(); sum.Add(int64(take(both(3)))) }
func dobothField()      { defer wg.Done(); sum.Add(int64(holder{both(3)}.field())) }
func dobothCollect()    { defer wg.Done(); sum.Add(int64(len(slices.Collect(both(3))))) }
func dosleeps()         { defer wg.Done(); sum.Add(int64(sleeps())) }
func dokeptDirect()     { defer wg.Done(); sum.Add(int64(keptDirect())) }
func donamedDirect()    { defer wg.Done(); sum.Add(int64(namedDirect())) }
func dokeptTake()       { defer wg.Done(); sum.Add(int64(take(kept(3)))) }
func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	_, t, _ := strings.Cut(string(b), "Threads:\t")
	t, _, _ = strings.Cut(t, "\n")
	return t
}
func main() {
	for _, name := range os.Args[1:] {
		sum.Store(0)
		for range 2000 {
			wg.Add(1)
			switch name {
			case "bothDirect":
				go dobothDirect()
			case "bothVariable":
				go dobothVariable()
			case "bothCalled":
				go dobothCalled()
			case "bothTake":
				go dobothTake()
			case "bothField":
				go dobothField()
			case "bothCollect":
				go dobothCollect()
			case "sleeps":
				go dosleeps()
			case "keptDirect":
				go dokeptDirect()
			case "namedDirect":
				go donamedDirect()
			case "keptTake":
				go dokeptTake()
			case "direct":
				go dodirect()
			case "variable":
				go dovariable()
			case "take":
				go dotake()
			case "generic":
				go dogeneric()
			case "field":
				go dofield()
			case "called":
				go docalled()
			case "calledVariable":
				go docalledVariable()
			case "pulled":
				go dopulled()
			case "collect":
				go docollect()
			case "collect2":
				go docollect2()
			case "library":
				go dolibrary()
			case "method":
				go domethod()
			case "otherDirect":
				go dootherDirect()
			case "otherCalled":
				go dootherCalled()
			case "literal":
				go doliteral()
			case "printf":
				go doprintf()
			}
		}
		time.Sleep(400 * time.Millisecond)
		t := threads()
		wg.Wait()
		fmt.Println(name, sum.Load())
		fmt.Fprintln(os.Stderr, name, t)
	}
}
