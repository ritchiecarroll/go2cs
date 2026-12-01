package main

import "fmt"

type H struct {
	f  func(string, ...int)
	g  func(string)
	fs []func(string, ...int)
}

func f1(s string, xs ...int) { fmt.Println("f1", s, xs) }
func f2(s string, xs ...int) { fmt.Println("f2", s, xs) }
func g1(s string)            { fmt.Println("g1", s) }
func g2(s string)            { fmt.Println("g2", s) }

func main() {
	xs := []int{1}
	h := &H{f: f1, g: g1, fs: []func(string, ...int){f1}}
	defer h.f("ptr field spread", xs...)
	defer h.f("ptr field variadic", 1, 2)
	defer h.f("ptr field no variadic args")
	defer h.g("ptr field plain")
	h.f = f2
	h.g = g2
	fs := []func(string, ...int){f1}
	defer fs[0]("slice spread", xs...)
	defer fs[0]("slice variadic", 1)
	fs[0] = f2
	gs := []func(string){g1}
	defer gs[0]("slice plain")
	gs[0] = g2
	fm := map[string]func(string, ...int){"k": f1}
	defer fm["k"]("map spread", xs...)
	defer fm["k"]("map variadic", 1)
	fm["k"] = f2
	var pf *func(string, ...int)
	fv := f1
	pf = &fv
	defer (*pf)("deref spread", xs...)
	defer (*pf)("deref variadic", 1)
	*pf = f2
	fmt.Println("body done")
}
