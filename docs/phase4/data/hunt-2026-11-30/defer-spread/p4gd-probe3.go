package main

import "fmt"

var log []string

func note(s string) { log = append(log, s) }

func trace(name string) func() {
	note("enter " + name)
	return func() { note("leave " + name) }
}

func tracen(name string) func(int) {
	note("enter " + name)
	return func(n int) { note(fmt.Sprint("leave ", name, n)) }
}

type T struct{ fs []func(int) }

func (t *T) handler() func(int) { note("handler"); return func(n int) { note(fmt.Sprint("handled ", n)) } }

func a(n int) { note(fmt.Sprint("a", n)) }
func b(n int) { note(fmt.Sprint("b", n)) }

func defers() {
	defer trace("zero")()
	defer tracen("one")(1)
	fs := []func(int){a}
	defer fs[0](2)
	fs[0] = b
	m := map[string]func(int){"k": a}
	defer m["k"](3)
	m["k"] = b
	t := &T{fs: []func(int){a}}
	defer t.fs[0](4)
	t.fs[0] = b
	defer t.handler()(5)
	defer (func(n int) { note(fmt.Sprint("lit", n)) })(6)
	var fp *func(int)
	f := a
	fp = &f
	defer (*fp)(7)
	f = b
	note("body done")
}

func gos() {
	done := make(chan bool)
	mkf := func(name string) func(int) {
		note("mkf " + name)
		return func(n int) { note(fmt.Sprint("ran ", name, n)); done <- true }
	}
	go mkf("x")(1)
	note("after go")
	<-done
}

func main() {
	defers()
	gos()
	for _, l := range log {
		fmt.Println(l)
	}
}
