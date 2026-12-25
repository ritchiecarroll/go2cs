// recover in a function literal that reaches its deferred call through a func value: every way there, and the cost.
package main

import (
	"fmt"
	"os"
	"time"
)

type handler struct{ name string }

func (h handler) rescue() any   { return recover() }
func (h *handler) rescueP() any { return recover() }

// inner is where each case says what its recover read.
var inner any

func plainThroughLiteral() {
	f := func() { inner = recover() }
	defer func() { f() }()
	panic("plain")
}

func plainDeferredValue() {
	f := func() { inner = recover() }
	defer f()
	panic("deferred value")
}

func twoLevels() {
	f := func() { inner = recover() }
	g := func() { f() }
	defer g()
	panic("two levels")
}

func resultLiteral() {
	f := func() any { return recover() }
	defer func() { inner = f() }()
	panic("result literal")
}

func argsLiteral() {
	f := func(a int, s string) { inner = recover(); _, _ = a, s }
	defer f(1, "x")
	panic("args literal deferred")
}

func argsLiteralCalled() {
	f := func(a int, s string) { inner = recover(); _, _ = a, s }
	defer func() { f(1, "x") }()
	panic("args literal called")
}

func methodValueDeferred() {
	h := handler{"h"}
	f := h.rescue
	defer f()
	panic("method value deferred")
}

func methodValueCalled() {
	h := handler{"h"}
	f := h.rescue
	defer func() { inner = f() }()
	panic("method value called")
}

func methodValuePointerCalled() {
	h := &handler{"h"}
	f := h.rescueP
	defer func() { inner = f() }()
	panic("pointer method value called")
}

func fieldLiteral() {
	s := struct{ f func() }{func() { inner = recover() }}
	defer func() { s.f() }()
	panic("field")
}

func fieldLiteralDeferred() {
	s := struct{ f func() }{func() { inner = recover() }}
	defer s.f()
	panic("field deferred")
}

func genericCalled[T any](v T) {
	f := func() { inner = recover(); _ = v }
	defer func() { f() }()
	panic(fmt.Sprintf("generic called %v", v))
}

func genericDeferred[T any](v T) {
	f := func() { inner = recover(); _ = v }
	defer f()
	panic(fmt.Sprintf("generic deferred %v", v))
}

type box[T any] struct{ v T }

func (b box[T]) called() {
	f := func() { inner = recover(); _ = b.v }
	defer func() { f() }()
	panic("generic method called")
}

func deferRecoverCalled() {
	f := func() { defer recover() }
	defer func() { f() }()
	panic("defer recover called")
}

func deferRecoverDeferred() {
	f := func() { defer recover() }
	defer f()
	panic("defer recover deferred")
}

type hook func()

func namedTypeDeferred() {
	var f hook = func() { inner = recover() }
	defer f()
	panic("named type deferred")
}

func namedTypeCalled() {
	var f hook = func() { inner = recover() }
	defer func() { f() }()
	panic("named type called")
}

func rebound() {
	f := func() { inner = recover() }
	g := hook(f)
	defer g()
	panic("rebound")
}

func resultDeferred() {
	f := func() any { inner = recover(); return inner }
	defer f()
	panic("result deferred")
}

func resultReturnedDeferred() {
	f := func() any { return recover() }
	defer f()
	panic("result returned deferred")
}

func throughArgs() {
	f := func() { inner = recover() }
	defer func(g func()) { g() }(f)
	panic("through args")
}

func throughNamed(f func()) { f() }

func namedInBetween() {
	f := func() { inner = recover() }
	defer func() { throughNamed(f) }()
	panic("named in between")
}

func nestedPanic() {
	f := func() { inner = recover() }
	defer f()
	defer func() {
		g := func() { recover() }
		defer g()
		panic("nested")
	}()
	panic("outer of nested")
}

func again() {
	f := func() { inner = recover() }
	defer f()
	defer func() { panic("second") }()
	panic("first")
}

var stored func()

func storedDeferred() {
	stored = func() { inner = recover() }
	defer stored()
	panic("stored deferred")
}

func storedCalled() {
	stored = func() { inner = recover() }
	defer func() { stored() }()
	panic("stored called")
}

func run(name string, f func()) {
	inner = nil
	defer func() { fmt.Println(name+":", "outer", recover(), "inner", inner) }()
	f()
}

// waits makes a goroutine's chain park, so a twinned build runs the case in a twin.
func waits(f func(), ch chan int) {
	<-ch
	f()
}

func direct() {
	defer func() { recover() }()
}

func value() {
	f := func() { recover() }
	defer f()
}

func directPanic() {
	defer func() { recover() }()
	panic(1)
}

func valuePanic() {
	f := func() { recover() }
	defer f()
	panic(1)
}

func bench(name string, n int, f func()) {
	for round := 0; round < 3; round++ {
		start := time.Now()
		for i := 0; i < n; i++ {
			f()
		}
		fmt.Printf("%s %d: %.1f ns\n", name, n, float64(time.Since(start).Nanoseconds())/float64(n))
	}
}

// answer is what a case prints, without printing it.
func answer(f func()) (s string) {
	inner = nil
	defer func() { s = fmt.Sprint("outer ", recover(), " inner ", inner) }()
	f()
	return
}

func main() {
	if len(os.Args) > 1 && os.Args[1] != "hot" {
		bench("deferred literal, no panic", 1000000, direct)
		bench("deferred func value, no panic", 1000000, value)
		bench("deferred literal, panic", 20000, directPanic)
		bench("deferred func value, panic", 20000, valuePanic)
		return
	}
	cases := []struct {
		name string
		f    func()
	}{
		{"plainThroughLiteral", plainThroughLiteral}, {"plainDeferredValue", plainDeferredValue}, {"twoLevels", twoLevels},
		{"resultLiteral", resultLiteral}, {"argsLiteral", argsLiteral}, {"argsLiteralCalled", argsLiteralCalled},
		{"methodValueDeferred", methodValueDeferred}, {"methodValueCalled", methodValueCalled},
		{"methodValuePointerCalled", methodValuePointerCalled}, {"fieldLiteral", fieldLiteral}, {"fieldLiteralDeferred", fieldLiteralDeferred},
		{"genericCalled int", func() { genericCalled(1) }}, {"genericCalled string", func() { genericCalled("s") }},
		{"genericCalled pointer", func() { genericCalled((*int)(nil)) }},
		{"genericDeferred int", func() { genericDeferred(1) }}, {"genericDeferred pointer", func() { genericDeferred((*int)(nil)) }},
		{"generic method int", box[int]{1}.called}, {"generic method pointer", box[*int]{}.called},
		{"deferRecoverCalled", deferRecoverCalled}, {"deferRecoverDeferred", deferRecoverDeferred},
		{"namedTypeDeferred", namedTypeDeferred}, {"namedTypeCalled", namedTypeCalled}, {"rebound", rebound},
		{"resultDeferred", resultDeferred}, {"resultReturnedDeferred", resultReturnedDeferred}, {"throughArgs", throughArgs},
		{"namedInBetween", namedInBetween}, {"nestedPanic", nestedPanic}, {"again", again},
		{"storedDeferred", storedDeferred}, {"storedCalled", storedCalled},
	}
	if len(os.Args) > 1 {
		// Each case until the JIT has optimized it: every answer it gave, in order.
		for _, c := range cases {
			answers := []string{}
			for i := 0; i < 3000; i++ {
				if a := answer(c.f); len(answers) == 0 || answers[len(answers)-1] != a {
					answers = append(answers, a)
				}
				if i%300 == 299 {
					time.Sleep(20 * time.Millisecond)
				}
			}
			fmt.Println(c.name, answers)
		}
		return
	}
	for _, c := range cases {
		run(c.name, c.f)
	}
	ch, done := make(chan int), make(chan bool)
	for _, c := range cases {
		go func() {
			run("goroutine "+c.name, func() { waits(c.f, ch) })
			done <- true
		}()
		ch <- 1
		<-done
	}
}
