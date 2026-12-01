package main

import "fmt"

type NF func() int

func (f NF) Peek() int { return f() + 100 }

type counter struct{ n int }

func (c counter) Get() int { return c.n }

type holder struct {
	f  NF
	fs []NF
}

func ret(c counter) NF {
	tg := c.Get
	return tg
}

func variadic(fs ...NF) int {
	t := 0
	for _, f := range fs {
		t += f.Peek()
	}
	return t
}

// a: the structural local stored where an NF is wanted
func stores() {
	c := counter{4}
	tg := c.Get
	h := holder{f: tg, fs: []NF{tg}}
	h.f = tg
	h.fs = append(h.fs, tg)
	m := map[string]NF{"a": tg}
	m["b"] = tg
	ch := make(chan NF, 1)
	ch <- tg
	var named NF = tg
	arr := [1]NF{tg}
	fmt.Println(h.f.Peek(), len(h.fs), m["b"].Peek(), (<-ch).Peek(), named.Peek(), arr[0].Peek(), ret(c).Peek(), variadic(tg, tg))
}

// b: two locals of one define, a var with no type, a closure that captures the local, defer and go
func forms() {
	c, d := counter{1}, counter{2}
	a, b := c.Get, d.Get
	var v = c.Get
	g := func() int { return NF(a).Peek() + b() }
	done := make(chan int)
	go func() { done <- variadic(v) }()
	defer fmt.Println("deferred", NF(v).Peek())
	fmt.Println(g(), <-done, a() == v())
}

// c: a signature that names another func type and is not self-referential
type Handler func(int) string

func (h Handler) Twice(n int) string { return h(n) + h(n) }

type Middleware func(Handler) Handler

func (m Middleware) Name() string { return "mw" }

func show(n int) string { return fmt.Sprint("<", n, ">") }

func loud(h Handler) Handler { return func(n int) string { return h(n) + "!" } }

func chain() {
	mw := loud
	fmt.Printf("%T\n", mw)
	switch any(mw).(type) {
	case Middleware:
		fmt.Println("Middleware")
	case func(Handler) Handler:
		fmt.Println("unnamed")
	}
	var f func(Handler) Handler = mw
	ms := []func(Handler) Handler{mw}
	fmt.Println(f(show)(1), ms[0](show).Twice(2), Middleware(mw).Name())
}

func main() {
	stores()
	forms()
	chain()
}
