package main

import "fmt"

type L struct{ a, b int }
type S2 struct{ s string; n int }
type P1 struct{ p *int }
type B5 struct{ a, b, c, d, e int }
type U8 struct{ a, b uint8 }
type One struct{ n int }
type W struct{ in L }

var sink func() int
var g int

func id(f func() int) func() int { return f }
func apply(f func() int) int { return f() }

//go:noinline
func applyN(f func() int) int { return f() }
func setPtr(p *L) int { p.a = 9; return 1 }
func (l *L) set() int { l.a = 9; return 1 }

//go:noinline
func (l *L) setN() int { l.a = 9; return 1 }

func param(l L) { set := func() int { l.a = 9; return 1 }; fmt.Println("param", l, set()) }
func result() (l L) { l = L{1, 2}; set := func() int { l.a = 9; return 1 }; fmt.Println("result", l, set()); return }

func main() {
	{ l := L{1, 2}; set := func() int { l.a = 9; return 1 }; fmt.Println("once", l, set()) }
	{ l := L{1, 2}; set := func() int { l.a = 9; return 1 }; fmt.Println("twice", l, set(), set()) }
	{ l := L{1, 2}; fmt.Println("iife", l, func() int { l.a = 9; return 1 }()) }
	{ l := L{1, 2}; set := func() int { defer func() { g++ }(); l.a = 9; return 1 }; fmt.Println("defer inside", l, set()) }
	{ l := L{1, 2}; set := func() int { for i := 0; i < 3; i++ { l.a += i }; return 1 }; fmt.Println("loop inside", l, set()) }
	{ l := L{1, 2}; set := func() int { fmt.Print(); l.a = 9; return 1 }; fmt.Println("call inside", l, set()) }
	{ l := L{1, 2}; set := func() int { l.a = 9; return 1 }; sink = set; fmt.Println("stored", l, set()) }
	{ l := L{1, 2}; set := func() int { l.a = 9; return 1 }; fmt.Println("id", l, id(set)()) }
	{ l := L{1, 2}; fmt.Println("apply", l, apply(func() int { l.a = 9; return 1 })) }
	{ l := L{1, 2}; fmt.Println("applyN", l, applyN(func() int { l.a = 9; return 1 })) }
	{ l := L{1, 2}; var set func() int; set = func() int { l.a = 9; return 1 }; fmt.Println("var then set", l, set()) }
	{ l := L{1, 2}; fmt.Println("ptr", l, setPtr(&l)) }
	{ l := L{1, 2}; fmt.Println("meth", l, l.set()) }
	{ l := L{1, 2}; fmt.Println("methN", l, l.setN()) }
	{ l := S2{"a", 1}; set := func() int { l.s = "z"; return 1 }; fmt.Println("string field", l, set()) }
	{ x, y := 1, 2; l := P1{&x}; set := func() int { l.p = &y; return 1 }; fmt.Println("ptr struct", *any(l).(P1).p, set()); q := []any{l, func() int { l.p = &x; return 1 }()}; fmt.Println(*q[0].(P1).p) }
	{ l := B5{a: 1}; set := func() int { l.a = 9; return 1 }; fmt.Println("five fields", l, set()) }
	{ l := U8{1, 2}; set := func() int { l.a = 9; return 1 }; fmt.Println("two bytes", l, set()) }
	{ l := One{1}; set := func() int { l.n = 9; return 1 }; fmt.Println("one int", l, set()) }
	{ l := W{L{1, 2}}; set := func() int { l.in.a = 9; return 1 }; fmt.Println("inner", l.in, set()) }
	{ b := true; set := func() int { b = false; return 1 }; fmt.Println("bool", b, set()) }
	{ b := uint8(1); set := func() int { b = 9; return 1 }; fmt.Println("byte", b, set()) }
	{ x, y := 1, 2; b := &x; set := func() int { b = &y; return 1 }; q := []any{b, set()}; fmt.Println("pointer", *q[0].(*int)) }
	{ b := complex(1, 0); set := func() int { b = 9; return 1 }; fmt.Println("complex", b, set()) }
	{ b := [1]int{1}; set := func() int { b[0] = 9; return 1 }; fmt.Println("arr1", b, set()) }
	{ b := [1]bool{true}; set := func() int { b[0] = false; return 1 }; fmt.Println("arr1 bool", b, set()) }
	{ b := map[string]int{}; set := func() int { b = nil; return 1 }; q := []any{b, set()}; fmt.Println("map", q[0].(map[string]int) == nil) }
	{ l := L{1, 2}; done := make(chan int); go func() { l.a = 9; done <- 1 }(); fmt.Println("go", l, <-done) }
	param(L{1, 2})
	result()
}
