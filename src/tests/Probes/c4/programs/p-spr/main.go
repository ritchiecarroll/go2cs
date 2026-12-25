package main

import "fmt"

var log string

func call(s string) string             { log += s + " "; return s }
func two(s string) (string, string)    { log += s + " "; return s, s }
func join(a, b string) string          { log += "join "; return a + b }
func three(a, b, c string) string      { log += "three "; return a + b + c }
func check(name string, values ...any) { fmt.Println(name, log); log = "" }

func main() {
	a := append([]string{}, call("a"), join(two("b")))
	check("append", a)
	b := []any{append([]string{}, call("a"), join(two("b")))}
	check("append in a slice", b)
	c := []any{append([]string{}, call("a"), join(two("b"))), call("c")}
	check("append in a slice, a call after", c)
	d := three("x", call("a"), join(two("b")))
	check("call", d)
	e := three(three("x", call("a"), join(two("b"))), call("c"), "y")
	check("call in a call", e)
	f := three(min("x", call("a"), join(two("b"))), call("c"), "y")
	check("min in a call", f)
	g := three(call("z"), min("x", call("a"), join(two("b"))), call("c"))
	check("min between calls", g)
	h := []any{len(call("a") + join(two("b"))), call("c")}
	check("len", h)
	i := []any{append([]any{}, call("a")), append([]string{}, call("b"), join(two("c"))), call("d"), join(two("e"))}
	check("twice", i)
	j := []any{[]byte(call("a") + join(two("b"))), call("c")}
	check("conversion", j)
	k := []any{(call("a") + join(two("b")))[1:], call("c")}
	check("slice", k)
	l := []any{append([]string{}, call("a"), join(two("b"))), join(two("c"))}
	check("spread after", l)
	m := []any{append([]string{}, call("a"), join(two("b"))), log, call("c")}
	check("a read", m)
}
