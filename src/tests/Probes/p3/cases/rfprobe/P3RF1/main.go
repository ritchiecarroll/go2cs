package main

import "fmt"

type hook func()
type T struct{ n int }

var got []string

func note(tag string, r any) { got = append(got, fmt.Sprintf("%s=%v", tag, r)) }

func (t *T) rec() { r := recover(); note("rec", r) }
func (t T) recV() { r := recover(); note("recV", r) }
func (t *T) lit() func() {
	return func() { r := recover(); note("lit", r) }
}
func (t *T) viaLit() {
	f := func() { r := recover(); note("viaLit", r) }
	f()
}

type recer interface{ rec() }

var pkgF = func() { r := recover(); note("pkgF", r) }
var pkgH hook = func() { r := recover(); note("pkgH", r) }

func twoOnALine() {
	a, b := func() { r := recover(); note("a", r) }, func() { r := recover(); note("b", r) }
	defer a()
	defer b()
	panic("two on a line")
}

func twoOnALineHelper() {
	a := func() { r := recover(); note("a", r) }
	b, c := func() { a() }, func() { r := recover(); note("c", r) }
	defer c()
	defer b()
	panic("two on a line, helper")
}

func loopDeferred() {
	for i := 0; i < 3; i++ {
		f := func() { r := recover(); note(fmt.Sprint("l", i), r) }
		defer f()
	}
	panic("loop")
}

func manyTimes() {
	f := func() { r := recover(); note("m", r) }
	for i := 0; i < 3; i++ {
		defer f()
	}
	panic("many")
}

func inLiteralCalled() {
	outerF := func() {
		in := func() { r := recover(); note("in", r) }
		in()
	}
	defer outerF()
	panic("in literal called")
}

func inLiteralDeferred() {
	outerF := func() {
		in := func() { r := recover(); note("in", r) }
		defer in()
		panic("inner panic")
	}
	defer outerF()
	panic("outer panic")
}

func pkgVarDeferred()  { defer pkgF(); panic("pkg var deferred") }
func pkgVarCalled()    { defer func() { pkgF() }(); panic("pkg var called") }
func pkgHookDeferred() { defer pkgH(); panic("pkg hook deferred") }

func methodDeferred()      { t := &T{}; defer t.rec(); panic("method deferred") }
func methodValueDeferred() { t := &T{}; mv := t.rec; defer mv(); panic("method value deferred") }
func methodExprDeferred()  { t := &T{}; me := (*T).rec; defer me(t); panic("method expr deferred") }
func valueMethodValue()    { mv := T{}.recV; defer mv(); panic("value method value") }
func ifaceMethodDeferred() { var r recer = &T{}; defer r.rec(); panic("iface method deferred") }
func ifaceMethodValue()    { var r recer = &T{}; mv := r.rec; defer mv(); panic("iface method value") }
func methodValueCalled()   { t := &T{}; mv := t.rec; defer func() { mv() }(); panic("method value called") }
func methodLit()           { t := &T{}; defer t.lit()(); panic("method lit") }
func methodViaLit()        { t := &T{}; defer t.viaLit(); panic("method via lit") }
func methodValueAsHook()   { t := &T{}; var h hook = t.rec; defer h(); panic("method value as hook") }

func sliceElem() {
	fs := []func(){func() { r := recover(); note("s", r) }}
	defer fs[0]()
	panic("slice elem")
}

func mapElem() {
	m := map[string]func(){"k": func() { r := recover(); note("k", r) }}
	defer m["k"]()
	panic("map elem")
}

func returned() {
	mk := func() func() { return func() { r := recover(); note("ret", r) } }
	defer mk()()
	panic("returned")
}

func deferIt(f func()) { defer f(); panic("param") }
func param()           { deferIt(func() { r := recover(); note("p", r) }) }

func genDefer[V any](v V, f func(V)) { defer f(v); panic(fmt.Sprint("gen ", v)) }
func genericParam() {
	func() {
		defer func() { r := recover(); note("left", r) }()
		genDefer(1, func(v int) { r := recover(); note(fmt.Sprint("gi", v), r) })
	}()
	genDefer("s", func(v string) { r := recover(); note("gs"+v, r) })
}

func recursionZero() {
	var f func(n int)
	f = func(n int) {
		if n > 0 {
			f(n - 1)
			return
		}
		r := recover()
		note("rec0", r)
	}
	defer f(0)
	panic("recursion zero")
}

func recursionTwo() {
	var f func(n int)
	f = func(n int) {
		if n > 0 {
			f(n - 1)
			return
		}
		r := recover()
		note("rec2", r)
	}
	defer f(2)
	panic("recursion two")
}

func helperWithArgs() {
	f := func() { r := recover(); note("h", r) }
	g := func(n int) { f() }
	defer g(1)
	panic("helper with args")
}

func panicInDeferred() {
	f := func() { r := recover(); note("f", r) }
	h := func() {
		defer f()
		panic("in h")
	}
	defer h()
	panic("first")
}

func rePanic() {
	f := func() { r := recover(); note("f", r); panic(fmt.Sprint("again ", r)) }
	g := func() { r := recover(); note("g", r) }
	defer g()
	defer f()
	panic("first")
}

func assignedTwice() {
	f := func() { r := recover(); note("f", r) }
	f2 := f
	defer f2()
	panic("assigned twice")
}

func passedToDeferred() {
	lit := func() { r := recover(); note("lit", r) }
	defer func(f func()) { f() }(lit)
	panic("passed to deferred")
}

func deferredInDeferred() {
	lit := func() { r := recover(); note("lit", r) }
	defer func(f func()) { defer f() }(lit)
	panic("deferred in deferred")
}

func noPanic() {
	f := func() { r := recover(); note("f", r) }
	defer f()
}

func answer(name string, f func()) {
	got = nil
	var outer any
	func() {
		defer func() { outer = recover() }()
		f()
	}()
	fmt.Printf("%s: %v, outer %v\n", name, got, outer)
}

func main() {
	cases := []struct {
		name string
		f    func()
	}{
		{"twoOnALine", twoOnALine}, {"twoOnALineHelper", twoOnALineHelper}, {"loopDeferred", loopDeferred},
		{"manyTimes", manyTimes}, {"inLiteralCalled", inLiteralCalled}, {"inLiteralDeferred", inLiteralDeferred},
		{"pkgVarDeferred", pkgVarDeferred}, {"pkgVarCalled", pkgVarCalled}, {"pkgHookDeferred", pkgHookDeferred},
		{"methodDeferred", methodDeferred}, {"methodValueDeferred", methodValueDeferred},
		{"methodExprDeferred", methodExprDeferred}, {"valueMethodValue", valueMethodValue},
		{"ifaceMethodDeferred", ifaceMethodDeferred}, {"ifaceMethodValue", ifaceMethodValue},
		{"methodValueCalled", methodValueCalled}, {"methodLit", methodLit}, {"methodViaLit", methodViaLit},
		{"methodValueAsHook", methodValueAsHook}, {"sliceElem", sliceElem}, {"mapElem", mapElem},
		{"returned", returned}, {"param", param}, {"genericParam", genericParam}, 
		{"recursionZero", recursionZero}, {"recursionTwo", recursionTwo}, {"helperWithArgs", helperWithArgs},
		{"panicInDeferred", panicInDeferred}, {"rePanic", rePanic}, {"assignedTwice", assignedTwice},
		{"passedToDeferred", passedToDeferred}, {"deferredInDeferred", deferredInDeferred}, {"noPanic", noPanic},
	}
	for round := 0; round < 3; round++ {
		for _, c := range cases {
			answer(fmt.Sprint(round, " ", c.name), c.f)
		}
	}
}
