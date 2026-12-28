// Go's recover stops a panic only when the deferred function itself calls it. In each case a function is deferred in a
// form that hides which function it is: with arguments, as a method value, as a func value of a defined type or with a
// result, or made by reflect.MakeFunc. "inner" is what the case's recover read, "outer" what was left for the caller: one
// of the two is the panic, and which one says who the deferred function was.
//
// Each case runs 40 times in each of 4 rounds, and every answer is counted. Do not reduce that: optimized code leaves no
// frame for a function whose last act is a call, and the JIT optimizes a method only after 30 calls and a pause
// (see RecoverThroughFuncValue).
package main

import (
	"fmt"
	"reflect"
	"time"
)

type hook func()

var inner any

func rec() { inner = recover() }

func passed() {
	f := func() { inner = recover() }
	defer func(g func()) { g() }(f)
	panic("passed")
}

func argsLiteral() {
	f := func() { inner = recover() }
	g := func(n int) { f() }
	defer g(1)
	panic("args literal")
}

func argsLiteralTwo() {
	f := func(s string) { inner = recover() }
	defer func(a, b string) { f(a) }("x", "y")
	panic("args two")
}

func passedDeferred() {
	f := func(g func()) { inner = recover() }
	defer f(nil)
	panic("passed deferred")
}

func funcArgDeferred() {
	f := func(g func()) { inner = recover(); g() }
	defer f(func() {})
	panic("func arg deferred")
}

func definedPassed() {
	var f hook = func() { inner = recover() }
	defer func(h hook) { h() }(f)
	panic("defined passed")
}

func definedOfOther() {
	f := func() { inner = recover() }
	var h hook = func() { f() }
	defer h()
	panic("defined of other")
}

func resultOfOther() {
	f := func() { inner = recover() }
	h := func() int { f(); return 1 }
	defer h()
	panic("result of other")
}

func resultTail() {
	f := func() int { inner = recover(); return 1 }
	h := func() int { return f() }
	defer h()
	panic("result tail")
}

type T struct{ n int }

func (t T) clean()         { rec() }
func (t *T) cleanp()       { rec() }
func (t T) cleanr() int    { rec(); return t.n }
func (t T) direct()        { inner = fmt.Sprint(t.n, recover()) }
func (t *T) directp(n int) { inner = fmt.Sprint(t.n, n, recover()) }
func (t T) directr() int   { inner = recover(); return 1 }
func viaRec()              { rec() }
func viaRecInt() int       { rec(); return 1 }
func recInt() int          { inner = recover(); return 2 }

func methodValue() {
	t := T{1}
	f := t.clean
	defer f()
	panic("method value")
}

func methodValueP() {
	t := &T{1}
	f := t.cleanp
	defer f()
	panic("method value pointer")
}

func methodValueR() {
	t := T{1}
	f := t.cleanr
	defer f()
	panic("method value result")
}

func methodValueDirect() {
	t := T{3}
	f := t.direct
	defer f()
	panic("method value direct")
}

func methodValueDirectP() {
	t := &T{4}
	f := t.directp
	defer f(5)
	panic("method value direct pointer")
}

func methodValueDirectR() {
	t := T{4}
	f := t.directr
	defer f()
	panic("method value direct result")
}

func definedNamed() {
	var h hook = viaRec
	defer h()
	panic("defined named")
}

func definedNamedDirect() {
	var h hook = rec
	defer h()
	panic("defined named direct")
}

func resultNamed() {
	f := viaRecInt
	defer f()
	panic("result named")
}

func resultNamedDirect() {
	f := recInt
	defer f()
	panic("result named direct")
}

type A struct{ b B }
type B struct{ n int }

func (a A) handle() { a.b.handle() }
func (b B) handle() { inner = recover() }

func sameName() {
	a := A{}
	f := a.handle
	defer f()
	panic("same name")
}

func sameNameDirect() {
	a := A{}
	defer a.handle()
	panic("same name direct")
}

func sameNameItself() {
	b := B{}
	f := b.handle
	defer f()
	panic("same name itself")
}

func made(fn func()) func() {
	return reflect.MakeFunc(reflect.TypeOf(fn), func([]reflect.Value) []reflect.Value { fn(); return nil }).Interface().(func())
}

func makeFuncOther() {
	f := made(rec)
	defer f()
	panic("make func other")
}

func makeFuncOtherLit() {
	f := made(func() { inner = recover() })
	defer f()
	panic("make func other literal")
}

func makeFuncLiteral() {
	t := reflect.TypeOf(func() {})
	f := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { inner = recover(); return nil }).Interface().(func())
	defer f()
	panic("make func literal")
}

func body([]reflect.Value) []reflect.Value { inner = recover(); return nil }

func makeFuncNamed() {
	t := reflect.TypeOf(func() {})
	f := reflect.MakeFunc(t, body).Interface().(func())
	defer f()
	panic("make func named")
}

func makeFuncArg() {
	t := reflect.TypeOf(func(int) {})
	f := reflect.MakeFunc(t, func(a []reflect.Value) []reflect.Value { inner = fmt.Sprint(a[0].Int(), recover()); return nil }).Interface().(func(int))
	defer f(7)
	panic("make func arg")
}

func makeFuncCalled() {
	t := reflect.TypeOf(func() {})
	f := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { inner = recover(); return nil }).Interface().(func())
	defer func() { f() }()
	panic("make func called")
}

func reflectCall() {
	f := func() { inner = recover() }
	defer reflect.ValueOf(f).Call(nil)
	panic("reflect call")
}

func reflectCallNamed() {
	defer reflect.ValueOf(rec).Call(nil)
	panic("reflect call named")
}

func reflectInterface() {
	f := reflect.ValueOf(func() { inner = recover() }).Interface().(func())
	defer f()
	panic("reflect interface")
}

func reflectMethod() {
	f := reflect.ValueOf(T{6}).MethodByName("Exported").Interface().(func())
	defer f()
	panic("reflect method")
}

func (t T) Exported() { inner = recover() }

func genericPassed[V any](v V) {
	f := func(x V) { inner = recover() }
	defer func(g func(V), x V) { g(x) }(f, v)
	panic("generic passed")
}

func genericArgs[V any](v V) {
	f := func(x V) { inner = recover() }
	defer f(v)
	panic("generic args")
}

func goroutine() {
	done := make(chan bool)
	go func() {
		defer func() { recover(); done <- true }()
		f := func() { inner = recover() }
		defer func(g func()) { g() }(f)
		panic("goroutine")
	}()
	<-done
}

func variadic() {
	f := func(n ...int) { inner = fmt.Sprint(n, recover()) }
	defer f(1, 2, 3)
	panic("variadic")
}

func variadicOther() {
	f := func(n ...int) { inner = fmt.Sprint(n, recover()) }
	g := func(n ...int) { f(n...) }
	defer g(1, 2, 3)
	panic("variadic other")
}

func nilDefined() {
	var h hook
	defer func() { inner = recover() }()
	defer h()
	inner = "ran"
}

func nilResult() {
	var h func() int
	defer func() { inner = recover() }()
	defer h()
	inner = "ran"
}

type testCase struct {
	name string
	f    func()
}

func answer(f func()) (s string) {
	inner = nil
	defer func() { s = fmt.Sprintf("inner %v, outer %v", inner, recover()) }()
	f()
	return
}

func main() {
	cases := []testCase{
		{"passed", passed}, {"argsLiteral", argsLiteral}, {"argsLiteralTwo", argsLiteralTwo},
		{"passedDeferred", passedDeferred}, {"funcArgDeferred", funcArgDeferred},
		{"definedPassed", definedPassed}, {"definedOfOther", definedOfOther},
		{"resultOfOther", resultOfOther}, {"resultTail", resultTail},
		{"methodValue", methodValue}, {"methodValueP", methodValueP}, {"methodValueR", methodValueR},
		{"methodValueDirect", methodValueDirect}, {"methodValueDirectP", methodValueDirectP},
		{"methodValueDirectR", methodValueDirectR},
		{"definedNamed", definedNamed}, {"definedNamedDirect", definedNamedDirect},
		{"resultNamed", resultNamed}, {"resultNamedDirect", resultNamedDirect},
		{"sameName", sameName}, {"sameNameDirect", sameNameDirect}, {"sameNameItself", sameNameItself},
		{"makeFuncOther", makeFuncOther}, {"makeFuncOtherLit", makeFuncOtherLit},
		{"makeFuncLiteral", makeFuncLiteral}, {"makeFuncNamed", makeFuncNamed},
		{"makeFuncArg", makeFuncArg}, {"makeFuncCalled", makeFuncCalled},
		{"reflectCall", reflectCall}, {"reflectCallNamed", reflectCallNamed},
		{"reflectInterface", reflectInterface}, {"reflectMethod", reflectMethod},
		{"genericPassed int", func() { genericPassed(1) }}, {"genericPassed string", func() { genericPassed("s") }},
		{"genericArgs int", func() { genericArgs(1) }}, {"genericArgs string", func() { genericArgs("s") }},
		{"goroutine", goroutine}, {"variadic", variadic}, {"variadicOther", variadicOther},
		{"nilDefined", nilDefined}, {"nilResult", nilResult},
	}
	const rounds, each = 4, 40
	cases = append(cases, namedCases...)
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
