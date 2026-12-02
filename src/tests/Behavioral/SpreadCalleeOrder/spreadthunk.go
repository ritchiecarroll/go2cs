package main

import (
	"fmt"
	"strings"
)

// A go or defer statement evaluates its function value, its receiver and its arguments at the statement. When its
// own call spreads a multi-value call (`defer gt.m(g())`), the thunk receives the spread's tuple; the receiver or
// func value it calls is evaluated at the statement too, not when the thunk runs.

var ttrace []string

func tnote(s string) { ttrace = append(ttrace, s) }

func tflush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(ttrace, ","))
	ttrace = nil
}

type tval struct{ n int }

func (t tval) m(a, b int)   { tnote(fmt.Sprint("m", t.n, a+b)) }
func (t *tval) pm(a, b int) { tnote(fmt.Sprint("pm", t.n, a+b)) }

type tholder struct{ fn func(int, int) }

func tg() (int, int) { tnote("g"); return 1, 2 }

func tidx() int { tnote("idx"); return 0 }

var tgv = tval{1}
var tgp = &tval{1}
var tgf = func(a, b int) { tnote(fmt.Sprint("gf1 ", a+b)) }

func tdefers() {
	defer tgv.m(tg())
	tgv = tval{9}
	arr := []tval{{1}, {2}}
	i := 0
	defer arr[i].m(tg())
	i++
	defer tgp.pm(tg())
	tgp = &tval{9}
	defer tgf(tg())
	tgf = func(a, b int) { tnote(fmt.Sprint("gf2 ", a+b)) }
	fns := []func(int, int){func(a, b int) { tnote(fmt.Sprint("fn0 ", a+b)) }, func(a, b int) { tnote(fmt.Sprint("fn1 ", a+b)) }}
	j := 0
	defer fns[j](tg())
	j = 1
	h := &tholder{fn: func(a, b int) { tnote(fmt.Sprint("h1 ", a+b)) }}
	defer h.fn(tg())
	h.fn = func(a, b int) { tnote(fmt.Sprint("h2 ", a+b)) }
	defer arr[tidx()].m(tg())
	// Near misses: a local receiver and a local func variable are copied at the statement already.
	lv := tval{1}
	defer lv.m(tg())
	lv = tval{9}
	lf := func(a, b int) { tnote(fmt.Sprint("lf1 ", a+b)) }
	defer lf(tg())
	lf = func(a, b int) { tnote(fmt.Sprint("lf2 ", a+b)) }
	tnote("body")
}

var tgo = tval{1}

var trelease, tdone chan struct{}

func (t tval) gom(a, b int) {
	<-trelease
	tnote(fmt.Sprint("gom", t.n, a+b))
	close(tdone)
}

func tf(a, b int) int { tnote("f"); return a + b }

func th() int { tnote("h"); return 3 }

func tk() int { tnote("k"); return 4 }

func tp() bool { tnote("p"); return true }

func tuse(b bool, n int) { tnote(fmt.Sprint("use ", b, n)) }

// A spread nested inside an argument, evaluated at the statement with the other arguments.
func targs() {
	defer func(b bool) { tnote(fmt.Sprint("lit ", b)) }(th() == tf(tg()))
	defer tuse(th() == tf(tg()), tk())
	// The thunk's parameters share names with the tuple temps of the spread in its argument (`ᴛ1`, `ᴛ2`).
	lt := tval{7}
	defer lt.m(tf(tg()), 1)
	trelease, tdone = make(chan struct{}), make(chan struct{})
	close(trelease)
	go func(b bool) { tnote(fmt.Sprint("go ", b)); close(tdone) }(th() == tf(tg()) && tp())
	<-tdone
	tnote("body")
}

func printThunkSpreads() {
	tdefers()
	tflush("deferred spreads")
	targs()
	tflush("spread in an argument")

	trelease, tdone = make(chan struct{}), make(chan struct{})
	go tgo.gom(tg())
	tgo = tval{9}
	close(trelease)
	<-tdone
	tflush("spawned spread")
}
