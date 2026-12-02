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

func (a lacc) pair() (int, int) { lnote("pair"); return a.n, 1 }

type lpt struct{ A, B int }

var lpVal, lqVal bool

func lp() bool { lnote("p"); return lpVal }

func lq() bool { lnote("q"); return lqVal }

func lfb(a, b int) bool { lnote("fb"); return a+b < 0 }

func lcnt(xs []any) int { lnote(fmt.Sprint("cnt ", xs[0])); return len(xs) }

var lpv = lh() == lf(lg())
var lpv2 = lk(lh(), lf(lg()))

// Near miss: a call inside the spread itself (its receiver) runs as part of it and is not moved.
var lpp = lf(lmk(2).pair())
var lpr = llater + lh() + lf(lg())
var llater = 1

func lret() int { return lh() + lf(lg()) }

// lrs is read by statements that also call lgw, which writes it: the read trigger orders those statements.
var lrs = []int{10, 20}

func lgw() (int, int) { lnote("g"); lrs[0] = 5; return 1, 2 }

func lidx() int { lnote("idx"); return 0 }

func lst() int { lnote("st"); return 0 }

func lstr(a, b int) string { lnote("str"); return fmt.Sprint(a + b) }

func lwrap(a, b int) any { lnote("wrap"); return a + b }

func lretAnd(p bool) bool { return lh() == lf(lg()) && p }

func lb2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func lretPair() (int, int) { return lh(), lf(lg()) }

func printLeftCalls() {
	lflush("left package level")
	fmt.Println(lpv, lpv2, lpr, lpp)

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

	// The moved unit is parenthesized in an operand's prefix: C#'s `is` binds tighter than ==, &&, || and &.
	for _, pv := range []bool{false, true} {
		lpVal, lqVal = pv, true
		ok := true
		u := ok && (lp() && lq()) == lfb(lg())
		lflush(fmt.Sprintf("left grouped and %v %v", pv, u))
		switch {
		case (lp() || lq()) == lfb(lg()):
			lnote("case")
		}
		lflush(fmt.Sprintf("left grouped case %v", pv))
		ba, bb := 1, 2
		if pv {
			bb = 1
		}
		c := ok && lcnt([]any{ba == bb, lf(lg())}) > 0
		lflush(fmt.Sprintf("left equality element %v %v", pv, c))
		bx, by := pv, false
		d := ok && lcnt([]any{bx == by, lf(lg())}) > 0
		lflush(fmt.Sprintf("left bool equality element %v %v", pv, d))
	}

	// A spread in the LEFT operand of an && or || runs whenever the && does, so what precedes it moves too; the
	// right operand stays where it is and runs only when the left lets it.
	_ = lretAnd(true)
	lflush("left in a left operand")
	for _, qv := range []bool{false, true} {
		pv := true
		e := pv && (lh() == lf(lg()) || qv)
		lflush(fmt.Sprintf("left in a nested left operand %v %v", qv, e))
	}
	lpVal = true
	kk := lk(1, 2) + lb2i(lfb(lg()) && lp())
	lflush(fmt.Sprintf("left of the and %d", kk))
	lm := map[int]int{lh(): lf(lg())}
	lflush(fmt.Sprintf("left in a map literal %d", len(lm)))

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
	_ = lh() + lf(lmk(5).pair())
	lflush("inside the spread")
	// A read the operand order orders, beside a spread: the spread joins the read trigger's hoists in Go's order.
	rx := lrs[lidx()] + lf(lgw())
	lflush(fmt.Sprintf("read beside a spread %d", rx))
	lrs[0] = 10
	ry := lk(lrs[lidx()], 0) + lrs[0] + lf(lgw())
	lflush(fmt.Sprintf("read beside a spread, later read %d", ry))
	// A comma-ok form orders the calls of its operand as a single-value read does.
	lcm := map[int]int{3: 7}
	cv, cok := lcm[lidx()+lf(lg())]
	lflush(fmt.Sprintf("comma-ok map read %d %v", cv, cok))
	cv, cok = lcm[lidx()+lf(lg())]
	lflush(fmt.Sprintf("comma-ok map assignment %d %v", cv, cok))
	lchs := []chan int{nil, nil, nil, make(chan int, 1)}
	lchs[3] <- 9
	cr, crok := <-lchs[lidx()+lf(lg())]
	lflush(fmt.Sprintf("comma-ok receive %d %v", cr, crok))
	lifs := []any{0, 0, 0, 5}
	cn, cnok := lifs[lidx()+lf(lg())].(int)
	lflush(fmt.Sprintf("comma-ok assertion %d %v", cn, cnok))
	// An assignment's left side runs its calls first, as a single-value assignment's does.
	lsa := []int{0, 0}
	loks := []bool{false, false}
	lsa[lst()], cok = lcm[lf(lg())]
	lflush(fmt.Sprintf("comma-ok left-side call %v %v", lsa, cok))
	lchs[3] <- 9
	lsa[lst()], loks[lst()] = <-lchs[lidx()+lf(lg())]
	lflush(fmt.Sprintf("comma-ok left-side calls %v %v", lsa, loks))
	// A select receive case's channel operand orders its calls the same way.
	lchs[3] <- 9
	select {
	case sv := <-lchs[lidx()+lf(lg())]:
		lflush(fmt.Sprintf("select receive %d", sv))
	}
	// A spread in a switch tag: the tag is evaluated once, ahead of the cases, with the spread just before it.
	switch lf(lg()) {
	case 3:
		lnote("three")
	}
	lflush("switch tag")
	switch lh() == lf(lg()) {
	case true:
		lnote("equal")
	}
	lflush("switch tag with a left call")
	switch lstr(lg()) {
	case "3":
		lnote("three")
		fallthrough
	case "4":
		lnote("four")
	}
	lflush("string switch tag with fallthrough")
	// A spread in a type switch's guard, and in a tagless switch's label that compares with a constant.
	switch lv := lwrap(lg()).(type) {
	case int:
		lnote(fmt.Sprint("int ", lv))
	case string, bool:
		lnote(fmt.Sprint("other ", lv))
	}
	lflush("type switch guard")
	switch lwrap(lg()).(type) {
	case int:
		lnote("int")
	}
	lflush("bare type switch")
	switch {
	case lf(lg()) == 4:
		lnote("four")
	case lh()+lf(lg()) == 6:
		lnote("six")
	}
	lflush("tagless pattern label")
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
