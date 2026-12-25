package main

import "fmt"

var log string
var x, y int
var a [4]int
var c = make(chan int, 40)
var m = map[int]int{}

type S struct{ v int }

var s S

func f() *int                      { log += "f"; return &x }
func i() int                       { log += "i"; return 1 }
func ps() *S                       { log += "s"; return &s }
func g() chan int                  { log += "g"; c <- 1; return c }
func gm() map[int]int              { log += "m"; return m }
func two(ch chan int) (int, error) { v := <-ch; log += "t"; return v, nil }
func one(ch chan int) int          { v := <-ch; log += "o"; return v }
func show(what string)             { fmt.Println(what, log); log = "" }

func main() {
	var ok bool
	var err error
	*f(), ok = <-g()
	show("*f(), ok = <-g()")
	*f() = <-g()
	show("*f() = <-g()")
	a[i()] = <-g()
	show("a[i()] = <-g()")
	a[i()], ok = <-g()
	show("a[i()], ok = <-g()")
	ps().v = <-g()
	show("ps().v = <-g()")
	ps().v, ok = <-g()
	show("ps().v, ok = <-g()")
	gm()[i()] = <-g()
	show("gm()[i()] = <-g()")
	gm()[i()], ok = <-g()
	show("gm()[i()], ok = <-g()")
	*f(), err = two(g())
	show("*f(), err = two(g())")
	*f() = one(g())
	show("*f() = one(g())")
	*f() += <-g()
	show("*f() += <-g()")
	*f(), y = <-g(), i()
	show("*f(), y = <-g(), i()")
	a[i()], *f() = one(g()), one(g())
	show("a[i()], *f() = one(g()), one(g())")
	fmt.Println(i(), <-g(), *f())
	show("args")
	z := i() + <-g()
	show("i() + <-g()")
	fmt.Println(ok, err, z)
}
