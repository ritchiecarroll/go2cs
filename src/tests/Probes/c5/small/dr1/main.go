package main

import "fmt"

type T struct{ n int }

func (t *T) rec() { fmt.Println("rec", t.n, recover()) }

func h1(x int) { fmt.Println("h1", x, recover()) }

var handlers = []func(int){h1}

type reg struct{ m map[string]func(int) }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "outer", recover()) }()
	f()
}

func recovers()  { fmt.Println("inner", recover()) }
func helper()    { recovers() }
func helper1(int) { recovers() }

func main() {
	t := &T{1}
	try("methodexpr", func() { me := (*T).rec; defer me(t); panic("a") })
	try("methodvalue", func() { mv := t.rec; defer mv(); panic("b") })
	try("slice", func() { defer handlers[0](2); panic("c") })
	r := reg{map[string]func(int){"k": h1}}
	try("map", func() { defer r.m["k"](3); panic("d") })
	try("var", func() { f := h1; defer f(4); panic("e") })
	try("helper", func() { defer helper(); panic("f") })
	try("helper1", func() { defer helper1(1); panic("g") })
	try("helperlit", func() { defer func() { recovers() }(); panic("h") })
	hv := helper
	try("helpervar", func() { defer hv(); panic("i") })
	try("direct", func() { defer h1(5); panic("j") })
}
