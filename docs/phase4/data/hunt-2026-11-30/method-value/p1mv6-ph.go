package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

type G interface{ Get() int }

func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func say(s string) int                    { fmt.Println("  call", s); return 0 }

func main() {
	var k C
	switch x := any(use3(0, k.Get, k.Inc())).(type) {
	case int, int8:
		fmt.Println("guard, two-type arm", x)
	}

	var a C
	switch x := any(use3(0, a.Get, a.Inc())).(type) {
	case int:
		fmt.Println("guard, one-type arm", x)
	}

	var b C
	switch any(use3(say("b"), b.Get, b.Inc())).(type) {
	case int:
		fmt.Println("guard, no binding", b.n)
	}

	e := &C{}
	switch x := any(use3(0, e.Get, e.Inc())).(type) {
	case int:
		fmt.Println("guard, pointer", x)
	}

	var i G = C{1}
	reset := func() int { i = C{2}; return 0 }
	switch x := any(use3(0, i.Get, reset())).(type) {
	case int:
		fmt.Println("guard, interface", x)
	}

	var d C
	switch y := use3(0, d.Get, d.Inc()); x := any(y + use3(0, d.Get, d.Inc())).(type) {
	case int:
		fmt.Println("guard with init", x)
	}
}
