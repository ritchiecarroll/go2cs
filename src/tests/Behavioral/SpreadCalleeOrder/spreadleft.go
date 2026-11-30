package main

import (
	"fmt"
	"strings"
)

// Go runs the calls of a statement in lexical order, so a call written to the left of a multi-value call spread into
// another call (`h() == f(g())`) runs before it. The converter evaluates the spread's results ahead of the expression
// that holds them, so whatever Go runs before the spread is moved ahead of it too, in order: into the statement's
// prelude, into an && or || operand's sequencing prefix, or into a package-level holder.

var ltrace []string

func lnote(s string) { ltrace = append(ltrace, s) }

func lflush(label string) {
	fmt.Printf("%s: %s\n", label, strings.Join(ltrace, ","))
	ltrace = nil
}

var lslice = []int{1}
var lch = make(chan int, 1)

func lg() (int, int) { lnote("g"); lslice = append(lslice, 9); return 1, 2 }

func lgr() (int, int) {
	select {
	case lch <- 5:
		lnote("sent")
	default:
		lnote("full")
	}
	return 1, 2
}

func lf(a, b int) int { lnote("f"); return a + b }

func lh() int { lnote("h"); return 3 }

func lk(a, b int) int { lnote("k"); return a + b }

func lpick() func(int, int) int { lnote("pick"); return lf }

func ltwo() (int, int) { lnote("two"); return 4, 5 }

type lacc struct{ n int }

func lmk(n int) lacc { lnote("mk"); return lacc{n} }

func (a lacc) add(x, y int) int { lnote("add"); return x + y + a.n }

type lpt struct{ A, B int }

var lpv = lh() == lf(lg())
var lpv2 = lk(lh(), lf(lg()))
var lpr = llater + lh() + lf(lg())
var llater = 1

func lret() int { return lh() + lf(lg()) }

func lretPair() (int, int) { return lh(), lf(lg()) }

func printLeftCalls() {
	lflush("left package level")
	fmt.Println(lpv, lpv2, lpr)

	x := lh() == lf(lg())
	lflush("left define")
	var y = lh() + lf(lg())
	lflush("left var")
	z := 0
	z = lh() + lf(lg())
	lflush("left assign")
	z += lh() + lf(lg())
	lflush("left op-assign")
	lk(lh(), lf(lg()))
	lflush("left argument")
	a, b := lh(), lf(lg())
	lflush("left tuple")
	_ = lret()
	lflush("left return")
	_, _ = lretPair()
	lflush("left return list")
	if lh() == lf(lg()) {
		lnote("then")
	}
	lflush("left if")
	for i := 0; i < 1 && lh() == lf(lg())-i; i++ {
		lnote("body")
	}
	lflush("left for")
	switch {
	case lh() == lf(lg()):
		lnote("case")
	}
	lflush("left case")
	switch 6 {
	case 1, lh() + lf(lg()):
		lnote("case")
	}
	lflush("left tagged case")
	p := lpt{A: lh(), B: lf(lg())}
	lflush("left literal")

	for _, ok := range []bool{false, true} {
		w := ok && lh() == lf(lg())
		lflush(fmt.Sprintf("left and %v", ok))
		w = !ok || lh() == lf(lg())
		lflush(fmt.Sprintf("left or %v", ok))
		_ = w
	}

	n := len(lslice) + lf(lg())
	lflush(fmt.Sprintf("left len %d", n))
	lch <- 7
	r := <-lch + lf(lgr())
	lflush(fmt.Sprintf("left receive %d", r))
	_ = lf(lg()) + lh() + lf(ltwo())
	lflush("left two spreads")
	_ = lh() + lpick()(lg())
	lflush("left callee")
	_ = lh() + lmk(lh()).add(lg())
	lflush("left receiver")
	_ = lk(lf(lg()), lh())
	lflush("right of the spread")
	fmt.Println(x, y, z, a, b, p, n, r)

	func() {
		defer func() { lflush("left deferred") }()
		defer lk(lh(), lf(lg()))
		lflush("left defer statement")
	}()

	for len(lch) > 0 {
		<-lch
	}
}
