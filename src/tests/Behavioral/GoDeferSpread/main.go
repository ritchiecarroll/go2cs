package main

import (
	"fmt"
	"strings"
)

// A go or defer statement whose call ends in a spread argument, `f(xs...)`, evaluates the slice at
// the statement and passes it to the variadic parameter when the call runs.

func sum(c chan int, label string, xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	c <- t
	c <- len(xs)
	_ = label
}

func show(prefix string, ss ...string) {
	fmt.Println(prefix, len(ss), strings.Join(ss, ","))
}

func gshow[T any](prefix string, xs ...T) {
	fmt.Println(prefix, len(xs), xs)
}

type acc struct{ name string }

func (a acc) add(xs ...int) {
	t := 0
	for _, x := range xs {
		t += x
	}
	fmt.Println("value method", a.name, t)
}

func (a *acc) addp(xs ...int) {
	fmt.Println("pointer method", a.name, len(xs))
}

func goroutines() {
	c := make(chan int)
	xs := []int{10, 20, 30}
	go sum(c, "a", xs...)
	fmt.Println("go spread:", <-c, <-c)

	go sum(c, "b", nil...)
	fmt.Println("go nil spread:", <-c, <-c)

	var empty []int
	go sum(c, "c", empty...)
	fmt.Println("go empty spread:", <-c, <-c)

	// The slice header is read at the go statement: a write to an element before the goroutine reads
	// it could race, so the goroutine is released only after the reassignment, which it must not see.
	ys := []int{1, 2}
	start := make(chan struct{})
	done := make(chan struct{})
	go func(xs ...int) {
		<-start
		fmt.Println("go literal spread:", len(xs), xs)
		close(done)
	}(ys...)
	ys = append(ys, 3)
	close(start)
	<-done
	_ = ys
}

func deferred() {
	ss := []string{"a", "b"}
	defer show("defer spread:", ss...)
	defer show("defer nil spread:", nil...)

	// The slice is the one evaluated at the defer: a later element write shows, a reassignment does not.
	tt := []string{"x", "y"}
	defer show("defer element write shows:", tt...)
	tt[0] = "X"
	tt = append(tt, "z")

	ints := []int{4, 5}
	defer gshow("defer generic spread:", ints...)

	a := acc{name: "first"}
	defer a.add(ints...)
	a.name = "second"

	p := &acc{name: "ptr"}
	defer p.addp(ints...)

	f := show
	defer f("defer func value spread:", ss...)

	args := []any{"defer", "fmt", 1}
	defer fmt.Println(args...)

	defer func(xs ...int) {
		fmt.Println("defer literal spread:", xs)
	}(ints...)

	fmt.Println("deferred body done")
}

// The receiver and the callee are evaluated at the statement too, when they are not plain identifiers: an
// element, a map value, a call result, and a callee that is itself a call.

func (a acc) report(c chan string, xs ...int) {
	c <- fmt.Sprint(a.name, " ", len(xs))
}

type holder struct {
	as []acc
	m  map[string]acc
	ps []*acc
}

func mk(label string) acc {
	fmt.Println("receiver call evaluated:", label)
	return acc{name: label}
}

func getf(label string) func(string, ...string) {
	fmt.Println("callee call evaluated:", label)
	return show
}

func getw(label string) func(chan string, ...string) {
	fmt.Println("callee call evaluated:", label)
	return func(c chan string, ss ...string) { c <- fmt.Sprint("go callee call: ", len(ss)) }
}

func deferredOperands() {
	xs := []int{1, 2}
	ss := []string{"p", "q"}
	h := holder{as: []acc{{"as1"}}, m: map[string]acc{"k": {"m1"}}, ps: []*acc{{name: "ps1"}}}
	defer h.as[0].add(xs...)
	h.as[0] = acc{"as2"}
	defer h.m["k"].add(xs...)
	h.m["k"] = acc{"m2"}
	defer h.ps[0].addp(xs...)
	h.ps[0] = &acc{name: "ps2"}
	defer mk("defer").add(xs...)
	defer getf("defer spread")("defer callee call spread:", ss...)
	defer getf("defer")("defer callee call:", "a", "b", "c")
	fmt.Println("deferred operands body done")
}

func goOperands() {
	xs := []int{1, 2, 3}
	ss := []string{"p", "q"}
	c := make(chan string)
	as := []acc{{"as1"}}
	go as[0].report(c, xs...)
	as[0] = acc{"as2"}
	fmt.Println("go element receiver:", <-c)

	m := map[string]acc{"k": {"m1"}}
	go m["k"].report(c, xs...)
	m["k"] = acc{"m2"}
	fmt.Println("go map receiver:", <-c)

	go mk("go").report(c, xs...)
	fmt.Println("after go call receiver")
	fmt.Println("go call receiver:", <-c)

	go getw("go spread")(c, ss...)
	fmt.Println("after go callee call")
	fmt.Println(<-c)
}

// A callee that is a func value other than a local variable is evaluated at the statement as well: a field through a
// pointer, an element, a map value, a dereference, a package-level variable, a field of a call result, and a call with
// no arguments.

type fns struct {
	f func(string, ...string)
	w func(chan string, ...string)
}

func shown(prefix string) func(string, ...string) {
	return func(_ string, ss ...string) { fmt.Println(prefix, len(ss), strings.Join(ss, ",")) }
}

var pkgf = shown("package var before")

func geth(label string) *fns {
	fmt.Println("callee holder evaluated:", label)
	return &fns{f: shown("holder call")}
}

func getv(label string) func(...string) {
	fmt.Println("callee call evaluated:", label)
	return func(ss ...string) { fmt.Println("zero-argument callee call:", label, len(ss)) }
}

func deferredCallees() {
	ss := []string{"p", "q"}
	h := &fns{f: shown("field before")}
	defer h.f("x", ss...)
	h.f = shown("field after")
	defer h.f("x", "a", "b", "c")
	h.f = shown("field last")
	fs := []func(string, ...string){shown("element before")}
	defer fs[0]("x", ss...)
	fs[0] = shown("element after")
	fm := map[string]func(string, ...string){"k": shown("map before")}
	defer fm["k"]("x", ss...)
	fm["k"] = shown("map after")
	f := shown("deref before")
	pf := &f
	defer (*pf)("x", ss...)
	*pf = shown("deref after")
	defer pkgf("x", ss...)
	pkgf = shown("package var after")
	defer geth("defer").f("x", ss...)
	defer getv("defer")()
	fmt.Println("deferred callees body done")
}

func goCallees() {
	c := make(chan string)
	ss := []string{"p", "q"}
	h := &fns{w: func(c chan string, ss ...string) { c <- fmt.Sprint("go field before ", len(ss)) }}
	go h.w(c, ss...)
	h.w = func(c chan string, ss ...string) { c <- "go field after" }
	fmt.Println(<-c)

	ws := []func(chan string, ...string){func(c chan string, ss ...string) { c <- "go element before" }}
	go ws[0](c, ss...)
	ws[0] = func(c chan string, ss ...string) { c <- "go element after" }
	fmt.Println(<-c)

	done := make(chan bool)
	go func(label string) func(...string) {
		fmt.Println("callee call evaluated:", label)
		return func(ss ...string) { fmt.Println("go zero-argument callee call:", len(ss)); done <- true }
	}("go")()
	fmt.Println("after go zero-argument callee call")
	<-done
}

func main() {
	goroutines()
	deferred()
	deferredOperands()
	goOperands()
	deferredCallees()
	goCallees()
}
