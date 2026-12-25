package main

import "fmt"

type Str string
type Num int
type Bl bool
type Flt float64

const cs = "k"
const cn = 7

func showS(x Str)      { fmt.Println("showS", x) }
func showN(x Num)      { fmt.Println("showN", x) }
func showB(x Bl)       { fmt.Println("showB", x) }
func showF(x Flt)      { fmt.Println("showF", x) }
func two(a Str, b Num) { fmt.Println("two", a, b) }

type T struct{ n int }

func (t *T) set(x Str) { fmt.Println("set", t.n, x) }
func (t T) num(x Num)  { fmt.Println("num", t.n, x) }

func a() { defer func(x Str) { fmt.Println("a", x) }("x") }
func b() { defer func(x Str) { fmt.Println("b", x) }("a" + "b") }
func c() { defer func(x Str) { fmt.Println("c", x) }(cs) }
func d() { defer func(x Num) { fmt.Println("d", x) }(3) }
func e() { defer func(x Num) { fmt.Println("e", x) }(cn + 1) }
func f() { defer func(x Bl) { fmt.Println("f", x) }(true) }
func g() { defer func(x Flt) { fmt.Println("g", x) }(1.5) }
func h() { defer showS("x") }
func i() { defer showS("a" + "b") }
func j() { defer showN(5) }
func k() { defer showB(cn > 3) }
func l() { defer showF(2) }
func m() { t := &T{1}; defer t.set("x") }
func n() { t := &T{2}; defer t.set("a" + "b") }
func o() { t := &T{3}; defer t.set(cs) }
func p() { t := T{4}; defer t.num(6) }
func q() { fn := func(x Str) { fmt.Println("q", x) }; defer fn("y") }
func r() { defer two("s", 9) }
func s() {
	done := make(chan bool)
	go func(x Str) { fmt.Println("s", x); done <- true }("z")
	<-done
	go func(x Num) { fmt.Println("s", x); done <- true }(cn)
	<-done
}

func main() {
	for _, fn := range []func(){a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q, r, s} {
		fn()
	}
}
