package main

import "fmt"

var g int

func bump() int { g++; return g }

type T struct{ a, b int }

func main() {
	x, y := 4, 0
	t := T{1, 0}
	xs := []int{1}
	k := 5
	var m map[string]*T
	run := func(n string, f func()) {
		g = 0
		func() { defer func() { fmt.Println(n, recover(), g) }(); f() }()
	}
	run("div", func() { fmt.Println(x/y, bump()) })
	run("mod", func() { fmt.Println(x%y, bump()) })
	run("fld", func() { fmt.Println(t.a/t.b, bump()) })
	run("idx", func() { fmt.Println(xs[k], bump()) })
	run("nil", func() { fmt.Println(m["a"].a, bump()) })
	run("sum", func() { _ = x/y + bump() })
	run("asg", func() { z := x / y * bump(); _ = z })
	run("ret", func() { _ = func() (int, int) { return x / y, bump() }; fmt.Println(func() (int, int) { return x / y, bump() }()) })
	run("lit", func() { _ = []int{x / y, bump()} })
	run("if", func() { if x/y == bump() { fmt.Println("x") } })
	run("typ", func() { var a any = 1; fmt.Println(a.(string), bump()) })
	func() {
		var x, y = 4, 0
		run("loc", func() { a, b := x/y, bump(); _, _ = a, b })
	}()
}
