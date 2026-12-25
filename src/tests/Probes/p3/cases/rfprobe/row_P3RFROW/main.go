// Go's recover works only in the deferred function itself. Here the recover is in a function literal that reaches the
// deferred call through a func value: deferred itself it recovers, called by the deferred function it reads nil and the
// panic goes on.
//
// Each case runs 40 times in each of 4 rounds, and every answer is counted. Do not reduce that: a case that runs once
// runs only the code the JIT makes first. The JIT compiles a method again, optimized, after 30 calls and a pause of
// 100 ms without new methods, which the wait after each round gives it, and optimized code leaves no frame for a
// function whose last act is the call. A check of the caller alone was right in the first round and wrong in the last.
package main

import (
	"fmt"
	"time"
)

type hook func()

type holder struct {
	f func()
	h hook
}

type box[T any] struct{ v T }

// inner is what the case's recover read.
var inner any

var stored func()

func called() {
	f := func() { inner = recover() }
	defer func() { f() }()
	panic("called")
}

func deferred() {
	f := func() { inner = recover() }
	defer f()
	panic("deferred")
}

func twoLevels() {
	f := func() { inner = recover() }
	g := func() { f() }
	defer g()
	panic("two levels")
}

func fieldCalled() {
	s := holder{f: func() { inner = recover() }}
	defer func() { s.f() }()
	panic("field called")
}

func fieldDeferred() {
	s := holder{f: func() { inner = recover() }}
	defer s.f()
	panic("field deferred")
}

func definedCalled() {
	var f hook = func() { inner = recover() }
	defer func() { f() }()
	panic("defined type called")
}

func definedDeferred() {
	var f hook = func() { inner = recover() }
	defer f()
	panic("defined type deferred")
}

func definedFieldDeferred() {
	s := holder{h: func() { inner = recover() }}
	defer s.h()
	panic("defined type field deferred")
}

func convertedDeferred() {
	f := func() { inner = recover() }
	defer hook(f)()
	panic("converted deferred")
}

func resultCalled() {
	f := func() any { return recover() }
	defer func() { inner = f() }()
	panic("result called")
}

func resultDeferred() {
	f := func() any { inner = recover(); return inner }
	defer f()
	panic("result deferred")
}

func resultReturned() {
	f := func() any { return recover() }
	defer f()
	panic("result returned")
}

func argumentsCalled() {
	f := func(n int, s string) { inner = fmt.Sprint(n, s, recover()) }
	defer func() { f(1, "x") }()
	panic("arguments called")
}

func argumentsDeferred() {
	f := func(n int, s string) { inner = fmt.Sprint(n, s, recover()) }
	defer f(1, "x")
	panic("arguments deferred")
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

func (b box[T]) called() {
	f := func() { inner = recover(); _ = b.v }
	defer func() { f() }()
	panic("generic method called")
}

func pass(f func()) { f() }

func throughNamed() {
	f := func() { inner = recover() }
	defer func() { pass(f) }()
	panic("through a named function")
}

func storedCalled() {
	stored = func() { inner = recover() }
	defer func() { stored() }()
	panic("stored called")
}

func storedDeferred() {
	stored = func() { inner = recover() }
	defer stored()
	panic("stored deferred")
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

func nested() {
	f := func() { inner = recover() }
	defer f()
	defer func() {
		g := func() { recover() }
		defer g()
		panic("nested")
	}()
	panic("outer of nested")
}

func second() {
	f := func() { inner = recover() }
	defer f()
	defer func() { panic("second") }()
	panic("first")
}

func answer(f func()) (s string) {
	inner = nil
	defer func() { s = fmt.Sprintf("inner %v, outer %v", inner, recover()) }()
	f()
	return
}

func main() {
	cases := []struct {
		name string
		f    func()
	}{
		{"called", called}, {"deferred", deferred}, {"twoLevels", twoLevels},
		{"fieldCalled", fieldCalled}, {"fieldDeferred", fieldDeferred},
		{"definedCalled", definedCalled}, {"definedDeferred", definedDeferred},
		{"definedFieldDeferred", definedFieldDeferred}, {"convertedDeferred", convertedDeferred},
		{"resultCalled", resultCalled}, {"resultDeferred", resultDeferred}, {"resultReturned", resultReturned},
		{"argumentsCalled", argumentsCalled}, {"argumentsDeferred", argumentsDeferred},
		{"genericCalled int", func() { genericCalled(1) }}, {"genericCalled string", func() { genericCalled("s") }},
		{"genericCalled pointer", func() { genericCalled((*int)(nil)) }},
		{"genericDeferred int", func() { genericDeferred(1) }}, {"genericDeferred pointer", func() { genericDeferred((*int)(nil)) }},
		{"box int called", box[int]{1}.called}, {"box pointer called", box[*int]{}.called},
		{"throughNamed", throughNamed}, {"storedCalled", storedCalled}, {"storedDeferred", storedDeferred},
		{"deferRecoverCalled", deferRecoverCalled}, {"deferRecoverDeferred", deferRecoverDeferred},
		{"nested", nested}, {"second", second},
	}
	const rounds, each = 4, 40
	answers := make([]map[string]int, len(cases))
	for i := range answers {
		answers[i] = map[string]int{}
	}
	for range rounds {
		for i, c := range cases {
			for range each {
				answers[i][answer(c.f)]++
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	for i, c := range cases {
		fmt.Println(c.name+":", answers[i])
	}
}
