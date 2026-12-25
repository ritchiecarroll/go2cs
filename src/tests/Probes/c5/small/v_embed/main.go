package main

import "fmt"

type Logger interface{ Log(format string, args ...any) }

type out struct{}

func (out) Log(f string, a ...any) { fmt.Println("log", f, len(a), a) }

type base struct {
	Logger
	id int
}

type checking struct {
	base
	n int
}

type ptr struct{ *base }

type deep struct{ checking }

type logF struct{}

func (logF) Add(xs ...int) int { return len(xs) }

type h1 struct{ logF }
type h2 struct{ h1 }

func (c *checking) run() { c.Log("run %s", "a"); c.Log("none") }

func main() {
	b := base{out{}, 1}
	b.Log("b %d", 1, 2)
	c := checking{b, 2}
	c.Log("c %s", "x")
	c.run()
	p := ptr{&b}
	p.Log("p", 1)
	d := &deep{c}
	d.Log("d", []any{1, 2}...)
	fmt.Println(h2{}.Add(1, 2, 3), h2{}.Add())
	f := c.Log
	f("mv", 3)
	var l Logger = c
	l.Log("iface", 4)
}
