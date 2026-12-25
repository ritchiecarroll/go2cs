package main

import (
	"fmt"
	"time"

	"tord4/lib"
)

type cur struct{ v, w int }

var l = &lib.Log{}
var c = make(chan int)
var a [8]int
var sl = make([]int, 8)
var m = map[int]int{}

func (x *cur) next(n int) int { l.S += "n"; return n }
func (x cur) val(n int) int   { l.S += "v"; return n }
func (x *cur) box() *cur      { l.S += "b"; return x }
func (x cur) key() int        { l.S += "k"; return 3 }

type outer struct {
	cur
	z int
}
type pouter struct{ *cur }
type xouter struct{ lib.Cur }
type nexter interface{ next(n int) int }
type gen[T any] struct{ t T }

func (x *gen[T]) at(n int) int { l.S += "t"; return n }
func (x *gen[T]) me() *gen[T]  { l.S += "e"; return x }

type num int

func (n num) idx() int { l.S += "i"; return int(n) }

func g() chan int             { l.S += "g"; go func() { time.Sleep(time.Millisecond); c <- 1 }(); return c }
func one(ch chan int) int     { v := <-ch; l.S += "o"; return v }
func (x *cur) wait(ch chan int) int { v := <-ch; l.S += "w"; return v }
func show(what string)        { fmt.Println(what, l.S); l.S = "" }

func main() {
	x := &cur{}
	var xv cur
	o := outer{}
	p := pouter{x}
	xo := &xouter{lib.Cur{L: l}}
	lc := &lib.Cur{L: l}
	var n nexter = x
	gn := &gen[int]{}
	a[x.next(1)] = <-g()
	show("ptr method")
	a[xv.next(1)] = <-g()
	show("ptr method of a value")
	a[xv.val(1)] = <-g()
	show("val method")
	a[x.val(1)] = one(g())
	show("val method through a pointer")
	a[o.next(1)] = <-g()
	show("promoted ptr method")
	a[o.val(1)] = one(g())
	show("promoted val method")
	a[p.next(1)] = <-g()
	show("promoted through a pointer")
	a[xo.Next(1)] = <-g()
	show("promoted from another package")
	a[xo.Val(1)] = one(g())
	show("promoted val from another package")
	a[lc.Next(1)] = <-g()
	show("another package's method")
	lc.Box().N = <-g()
	show("another package's box")
	a[lib.Idx(l, 1)] = <-g()
	show("another package's func")
	a[n.next(1)] = <-g()
	show("interface")
	x.box().v = <-g()
	show("box field")
	x.box().box().v = one(g())
	show("box box field")
	o.box().w = <-g()
	show("promoted box field")
	m[x.key()] = <-g()
	show("map key")
	sl[x.next(1)], x.box().v = <-g(), one(g())
	show("two and two")
	x.box().v, sl[o.val(2)] = x.wait(g()), o.wait(g())
	show("two and two, methods")
	a[gn.at(2)] = <-g()
	show("generic method")
	gn.me().t = one(g())
	show("generic box")
	a[num(2).idx()] = <-g()
	show("defined int")
	var ok bool
	a[x.next(1)], ok = <-g()
	show("comma ok")
	a[x.next(1)] += <-g()
	show("op")
	func() { sl[x.next(xv.key())] = x.wait(g()) }()
	show("literal")
	f := x.next
	a[f(1)] = <-g()
	show("method value")
	a[(*cur).next(x, 1)] = <-g()
	show("method expression")
	x.box().v++
	*x.box() = cur{one(g()), 2}
	show("deref box")
	fmt.Println(ok, m, x.w)
}

func init() {
	a[func() int { l.S += "1"; return 1 }()] = <-g()
	show("literal called")
	a[func() (r int) { defer func() { l.S += "D"; r = 2 }(); l.S += "1"; return 1 }()] = <-g()
	show("deferring literal called")
	a[len(myErr{}.Error())] = <-g()
	show("error method, concrete")
	var e error = myErr{}
	a[len(e.Error())] = <-g()
	show("error interface")
	a[min(len(fmt.Sprint(stringer{})), 3)] = <-g()
	show("library call that calls back")
}

type myErr struct{}

func (myErr) Error() string { l.S += "E"; return "e" }

type stringer struct{}

func (stringer) String() string { l.S += "T"; return "t" }
