package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

type G interface{ Get() int }

func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func no() bool                            { return false }
func say(s string) bool                   { fmt.Println("  call", s); return true }

func main() {
	var a C
	for no() && use3(0, a.Get, a.Inc()) < 303 {
	}
	fmt.Println("for, false left", a.n)

	var b C
	for i := 0; i < 3 && use3(0, b.Get, b.Inc()) < 9999; i++ {
	}
	fmt.Println("for, counted left", b.n)

	var c C
	for say("left") && use3(0, c.Get, c.Inc()) < 202 {
	}
	fmt.Println("for, call left", c.n)

	var d C
	for use1(d.Get) < 2 && d.Inc() > 0 {
	}
	fmt.Println("for, copy left call right", d.n)

	var e C
	for n := 0; n < 2 || use3(0, e.Get, e.Inc()) < 202; n++ {
	}
	fmt.Println("for, or", e.n)

	var i G = C{1}
	reset := func() int { i = C{i.Get() + 1}; return 0 }
	for no() && use3(0, i.Get, reset()) < 0 {
	}
	fmt.Println("for, interface false left", i.Get())

	p := &C{}
	for k := 0; k < 2 && use3(0, p.Get, p.Inc()) < 9999; k++ {
	}
	fmt.Println("for, pointee counted", p.n)
}
