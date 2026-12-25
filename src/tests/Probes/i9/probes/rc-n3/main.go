package main

import "fmt"

type hook func()

type T struct{ n int }

func (t *T) rec() { note("method", recover()) }

var seen string

func note(who string, r any) { seen = fmt.Sprint(who, " read ", r) }

func argsShape() {
	f := func() { note("f", recover()) }
	g := func(n int) { f() }
	defer g(1)
	panic("g(1)")
}

func passed() {
	f := func() { note("f", recover()) }
	defer func(g func()) { g() }(f)
	panic("passed")
}

func passedDeferredItself() {
	defer func(n int) { note("itself", recover()) }(1)
	panic("itself")
}

func definedParks(ch chan int) {
	var h hook = func() { <-ch; r := recover(); note("h", r) }
	defer h()
	<-ch
	panic("defined parks")
}

func plainParks(ch chan int) {
	h := func() { <-ch; r := recover(); note("h", r) }
	defer h()
	<-ch
	panic("plain parks")
}

func literalParks(ch chan int) {
	defer func() { <-ch; r := recover(); note("literal", r) }()
	<-ch
	panic("literal parks")
}

func methodExpression(t *T) {
	me := (*T).rec
	defer me(t)
	panic("method expression")
}

func methodExpressionDirect(t *T) {
	defer (*T).rec(t)
	panic("method expression direct")
}

func method(t *T) {
	defer t.rec()
	panic("method")
}

func methodValue(t *T) {
	mv := t.rec
	defer mv()
	panic("method value")
}

func direct(ch chan int) {
	seen = "-"
	defer func() { fmt.Println("direct defined:", seen, recover()) }()
	func() {
		var h hook = func() { <-ch; r := recover(); note("h", r) }
		defer h()
		<-ch
		panic("hook parks")
	}()
}

func directPlain(ch chan int) {
	seen = "-"
	defer func() { fmt.Println("direct plain:", seen, recover()) }()
	func() {
		h := func() { <-ch; r := recover(); note("h", r) }
		defer h()
		<-ch
		panic("func parks")
	}()
}

func named(ch chan int) {
	seen = "-"
	defer func() { fmt.Println("named defined:", seen, recover()) }()
	definedParks(ch)
}

func namedPlain(ch chan int) {
	seen = "-"
	defer func() { fmt.Println("named plain:", seen, recover()) }()
	plainParks(ch)
}

func feed(ch chan int) { ch <- 1; ch <- 2 }

func run(name string, f func()) {
	seen = "-"
	defer func() { fmt.Printf("%s: %s, outer %v\n", name, seen, recover()) }()
	f()
}

func main() {
	run("g(1)", argsShape)
	run("passed", passed)
	run("itself", passedDeferredItself)
	run("methodExpression", func() { methodExpression(&T{}) })
	run("methodExpressionDirect", func() { methodExpressionDirect(&T{}) })
	run("method", func() { method(&T{}) })
	run("methodValue", func() { methodValue(&T{}) })
	for _, c := range []struct {
		name string
		f    func(chan int)
	}{{"definedParks", definedParks}, {"plainParks", plainParks}, {"literalParks", literalParks}} {
		ch, done := make(chan int), make(chan bool)
		go func() { run(c.name, func() { c.f(ch) }); done <- true }()
		ch <- 1
		ch <- 2
		<-done
	}
	ch := make(chan int)
	go feed(ch)
	direct(ch)
	go feed(ch)
	directPlain(ch)
	go feed(ch)
	named(ch)
	go feed(ch)
	namedPlain(ch)
}
