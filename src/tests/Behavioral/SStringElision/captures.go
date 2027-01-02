// `s := string(b)` read in a func literal, or in the body of a range over a func. Both are lambdas in C#, which cannot
// hold a stack string, so s is an ordinary string there and stays a view only in the function that declares it.
package main

import (
	"fmt"
	"sort"
)

var words = []string{"apple", "fig", "kiwi", "pear"}

// the reported shape: sort.Search reads s in a func literal
func find(key []byte) int {
	s := string(key)
	i := sort.Search(len(words), func(i int) bool { return words[i] >= s })
	if i < len(words) && words[i] == s {
		return i
	}
	return -1
}

// called at once
func atOnce(key []byte) bool {
	s := string(key)
	return func() bool { return s == "fig" }()
}

// a literal inside a literal
func nested(key []byte) int {
	s := string(key)
	f := func() func() int { return func() int { return len(s) } }
	return f()()
}

// declared and read in the same literal: no capture
func own(key []byte) bool {
	f := func() bool {
		s := string(key)
		return s == "pear" && s[0] == 'p'
	}
	return f()
}

// declared in a literal, read in a literal inside it
func inner(key []byte) bool {
	f := func() bool {
		s := string(key)
		g := func() bool { return s != "kiwi" }
		return g()
	}
	return f()
}

// no capture at all: stays a view
func plain(key []byte) bool {
	s := string(key)
	return s == "apple" && len(s) == 5
}

func deferred(key []byte) (n int) {
	s := string(key)
	defer func() { n += len(s) }()
	return 1
}

func deferArg(key []byte) {
	s := string(key)
	defer fmt.Println("deferArg", len(s), s == "fig", s+"!")
	defer show(len(s))
}

func show(n int) { fmt.Println("show", n) }

func goArg(key []byte) {
	s := string(key)
	done := make(chan int)
	go send(done, len(s))
	fmt.Println("goArg", <-done)
	go func() { done <- int(s[0]) }()
	fmt.Println("goLit", <-done)
}

func send(c chan int, n int) { c <- n }

func seq(yield func(string) bool) {
	for _, w := range words {
		if !yield(w) {
			return
		}
	}
}

func seqAny[T any](v T) func(func(T) bool) { return func(y func(T) bool) { _ = y(v) && y(v) } }

// the body of a range over a func
func rangeFunc(key []byte) int {
	s := string(key)
	n := 0
	for w := range seq {
		if w == s {
			break
		}
		n++
	}
	for w := range seqAny("fig") {
		if s == w {
			n += 10
		}
	}
	return n
}

// declared in the body of a range over a func, read there
func rangeFuncOwn(key []byte) int {
	n := 0
	for w := range seq {
		s := string(key)
		if s == w {
			n += len(s)
		}
	}
	return n
}

func sw(key []byte) string {
	s := string(key)
	var out string
	func() {
		switch s {
		case "fig":
			out = "is fig"
		default:
			out = "other"
		}
	}()
	return out
}

func recovers(key []byte) (out string) {
	s := string(key)
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint(r, len(s))
		}
	}()
	if s == "fig" {
		panic("p")
	}
	return s + "-"
}

func selects(key []byte) int {
	s := string(key)
	c := make(chan int, 1)
	select {
	case c <- len(s):
	default:
	}
	select {
	case n := <-c:
		if s[0] == 'f' {
			return n + 100
		}
		return n
	}
}

// conversions in place, in a literal and beside one
func inPlace(key []byte) int {
	n := 0
	f := func(w string) bool { return string(key) == w }
	for _, w := range words {
		if string(key) == w || f(w) {
			n++
		}
	}
	return n
}

// conversions in place that share one temporary, in the body of a range over a func and beside it
func inPlaceRange(key []byte) int {
	n := 0
	for w := range seq {
		if string(key) == w {
			n++
		}
	}
	if string(key) == "fig" || string(key) == "pear" {
		n += 10
	}
	return n
}

// a loop in a loop over a func, all in place
func inPlaceOnlyRange(key []byte) int {
	n := 0
	for w := range seq {
		for i := 0; i < 2; i++ {
			if string(key) == w || string(key) > "x" {
				n++
			}
		}
	}
	return n
}

// a goto-free select and a switch in a range over a func
func rangeSwitch(key []byte) (n int) {
	s := string(key)
	for w := range seq {
		switch s {
		case w:
			n++
		case "zzz":
			n += 2
		}
	}
	return
}

// a package variable
var g = func(b []byte) func() int {
	s := string(b)
	return func() int { return len(s) }
}

func captures() {
	for _, k := range []string{"fig", "pear", "zzz"} {
		b := []byte(k)
		fmt.Println(k, find(b), atOnce(b), nested(b), own(b), inner(b), plain(b), deferred(b))
		deferArg(b)
		goArg(b)
		fmt.Println(rangeFunc(b), rangeFuncOwn(b), sw(b), recovers(b), selects(b), inPlace(b), g(b)(), inPlaceRange(b), inPlaceOnlyRange(b), rangeSwitch(b))
	}
	// the source changes after the capture: s keeps its bytes
	b := []byte("fig")
	f := keep(b)
	b[0] = 'X'
	fmt.Println(f(), string(b))
}

func keep(b []byte) func() bool {
	s := string(b)
	return func() bool { return s == "fig" }
}
