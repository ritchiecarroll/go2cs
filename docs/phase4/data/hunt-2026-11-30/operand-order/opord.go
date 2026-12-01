package main

import "fmt"

type S struct{ a, b int }
type W struct{ s S }

var gi int = 1
var gflag = false
var gs = S{1, 1}
var gw = W{S{1, 1}}
var gsl = []int{1}
var gany any = 1
var gm = map[string]int{"k": 1}
var gch = make(chan int, 4)

func reset() { gi = 1; gflag = false; gs = S{1, 1}; gw = W{S{1, 1}}; gsl = []int{1}; gany = 1; gm = map[string]int{"k": 1} }
func mut() int {
	gi = 10; gflag = true; gs = S{10, 10}; gw = W{S{10, 10}}; gsl = []int{10, 10, 10}; gany = 10; gm = map[string]int{"k": 10}
	return 2
}
func two(a, b any) string       { return fmt.Sprint(a, b) }
func three(a, b, c any) string  { return fmt.Sprint(a, b, c) }
func ti3(a, b, c int) string    { return fmt.Sprint(a, b, c) }
func tb(a bool, n int) string   { return fmt.Sprint(a, n) }
func say(s string) int          { fmt.Print(s, " "); return 0 }

func main() {
	row := func(name string, f func() string) { reset(); fmt.Printf("%-34s %s\n", name, f()) }
	row("iface: bool var", func() string { return two(gflag, mut()) })
	row("iface: comparison", func() string { return two(gi > 5, mut()) })
	row("iface: !flag", func() string { return two(!gflag, mut()) })
	row("bool param: comparison", func() string { return tb(gi > 5, mut()) })
	row("iface: uint8(x)", func() string { return two(uint8(gi), mut()) })
	row("iface: int32(x)", func() string { return two(int32(gi), mut()) })
	row("iface: int16(x)", func() string { return two(int16(gi), mut()) })
	row("iface: x+1 (int)", func() string { return two(gi+1, mut()) })
	row("iface: struct field of global", func() string { return two(gw.s, mut()) })
	row("iface: [2]int{x,0}", func() string { return two([2]int{gi, 0}, mut()) })
	row("iface: []int{x}", func() string { return two([]int{gi}, mut()) })
	row("iface: struct lit w/ later call", func() string { return fmt.Sprint(S{gi, mut()}) })
	row("mixed: global, len, call", func() string { return ti3(gi, len(gsl), mut()) })
	row("mixed: global, assert, call", func() string { return ti3(gi, gany.(int), mut()) })
	row("mixed: global, map idx, call", func() string { return ti3(gi, gm["k"], mut()) })
	row("recv then global then call", func() string { gch <- 5; return ti3(<-gch, gi, mut()) })
	row("call order across oror", func() string { return fmt.Sprint(gi, say("L") == 1 || say("R") == 0, say("after")) })
	row("printf style", func() string { return fmt.Sprintf("%v %d", gi == 1, mut()) })
}
