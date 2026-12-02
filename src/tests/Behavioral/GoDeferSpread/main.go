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

	// The goroutine waits for start, so its line follows the main goroutine's on every scheduler.
	done := make(chan bool)
	start := make(chan bool)
	go func(label string) func(...string) {
		fmt.Println("callee call evaluated:", label)
		return func(ss ...string) { <-start; fmt.Println("go zero-argument callee call:", len(ss)); done <- true }
	}("go")()
	fmt.Println("after go zero-argument callee call")
	close(start)
	<-done
}

// A callee that is a local variable is evaluated at the statement too when something can change it before the call
// runs: a parameter or named result, a local a func literal reads or writes, and an outer local deferred inside a literal.

type cancel func()

func paramCallee(f func(string, ...string), c cancel, r func() int, v func(...string)) (g func(string, ...string)) {
	g = shown("result before")
	defer g("x", "1")
	defer f("x", "1")
	defer c()
	defer r()
	defer v()
	f = shown("param after")
	c = func() { fmt.Println("named zero-argument param after") }
	r = func() int { fmt.Println("result zero-argument param after"); return 0 }
	v = func(...string) { fmt.Println("variadic zero-argument param after") }
	return shown("result after")
}

func deferredLocalCallees() {
	ss := []string{"p", "q"}
	paramCallee(shown("param before"),
		func() { fmt.Println("named zero-argument param before") },
		func() int { fmt.Println("result zero-argument param before"); return 0 },
		func(...string) { fmt.Println("variadic zero-argument param before") })

	f := shown("literal reads before")
	show := func() { f("r") }
	show()
	defer f("x", "1")
	f = shown("literal reads after")

	o := shown("outer before")
	func() {
		defer o("x", ss...)
		o = shown("outer after")
	}()

	w := shown("literal writes before")
	defer w("x", "1")
	func() { w = shown("literal writes after") }()
	fmt.Println("deferred local callees body done")
}

func goLocalCallees() {
	c := make(chan string)
	ss := []string{"p", "q"}
	w := func(c chan string, ss ...string) { c <- fmt.Sprint("go literal-read local before ", len(ss)) }
	peek := func() { _ = w }
	peek()
	go w(c, ss...)
	w = func(c chan string, ss ...string) { c <- "go literal-read local after" }
	fmt.Println(<-c)
}

// A go or defer call whose only argument is a call of several results passes a func result to a parameter of a
// named func type: the result converts where it lands, as it does in a plain call.
type stopper func(error)

var stopc = make(chan string)

func useStop(n int, s stopper) {
	if s != nil {
		s(nil)
	}
	fmt.Println("named", n, s == nil)
}

func sendStop(n int, s stopper) { stopc <- fmt.Sprint("go named ", n, " ", s == nil) }

func twoStop() (int, func(error)) { return 4, func(error) { fmt.Println("stop called") } }

func twoStopNil() (int, func(error)) { return 5, nil }

type user struct{ tag string }

func (u user) use(n int, s stopper) { fmt.Println(u.tag, n, s == nil) }

func spreadConversions() {
	defer useStop(twoStop())
	u := user{"method"}
	defer u.use(twoStopNil())
	go sendStop(twoStop())
	fmt.Println(<-stopc)
	go sendStop(twoStopNil())
	fmt.Println(<-stopc)
	fmt.Println("spread conversions body done")
}

// Sixteen arguments is the widest group form, and a callee a later literal writes still reads its box at the
// statement. A receiver Go reaches by its address (`v[0].shut3`) reads the box of v the same way, at any arity.
type wide func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int)

type conn struct{ n int }

func (c *conn) shut16(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	fmt.Println("receiver sixteen", c.n, a1+a16)
}

func (c *conn) shut3(a1, a2, a3 int) { fmt.Println("receiver three", c.n, a1+a3) }

func wide1(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	fmt.Println("wide before", a1+a16)
}

func wide2(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	fmt.Println("wide after", a1+a16)
}

func boxedCallees() {
	w := wide(wide1)
	defer w(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	func() { w = wide2 }()

	p := wide1
	defer p(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	func() { p = wide2 }()

	v := []conn{{7}}
	defer v[0].shut16(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	defer v[0].shut3(1, 2, 3)
	func() { v = []conn{{9}} }()

	done := make(chan bool)
	g := func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
		fmt.Println("go wide before", a1+a16)
		done <- true
	}
	go g(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	<-done
	func() { g = nil }()
	fmt.Println("boxed callees body done")
}

// A deferred or spawned method whose receiver a later func literal replaces runs on the receiver the
// statement evaluated: a pointer method and a value method on a pointer variable, a value method on a slice
// element, a value method on a value field, a pointer method on a pointer field, a pointer method on a map
// element, and a spawned pointer method.
func (c *conn) shut0()          { fmt.Println("late shut0", c.n) }
func (c conn) val0()            { fmt.Println("late val0", c.n) }
func (c conn) val3(a, b, d int) { fmt.Println("late val3", c.n, a+b+d) }
func (c *conn) shutGo(done chan bool) {
	fmt.Println("late go", c.n)
	done <- true
}

type hold struct {
	c conn
	p *conn
}

func lateReceivers() {
	p := &conn{8}
	defer p.shut0()
	defer p.val0()
	func() { p = &conn{80} }()

	v := []conn{{6}}
	defer v[0].val3(1, 2, 3)
	func() { v = []conn{{60}} }()

	h := hold{c: conn{5}, p: &conn{4}}
	defer h.c.val0()
	defer h.p.shut0()
	func() { h = hold{c: conn{50}, p: &conn{40}} }()

	m := map[string]*conn{"a": {3}}
	defer m["a"].shut0()
	func() { m = map[string]*conn{"a": {30}} }()

	done := make(chan bool)
	g := &conn{2}
	go g.shutGo(done)
	func() { g = &conn{20} }()
	<-done
	fmt.Println("late receivers body done", p.n, v[0].n, h.c.n, m["a"].n, g.n)
}

func main() {
	goroutines()
	deferred()
	deferredOperands()
	goOperands()
	deferredCallees()
	goCallees()
	deferredLocalCallees()
	goLocalCallees()
	spreadConversions()
	boxedCallees()
	lateReceivers()
}
