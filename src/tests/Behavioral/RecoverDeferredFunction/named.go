package main

// More of them: functions that call a func they are given, methods that call a literal, and types and functions whose
// names are the same.

import (
	"errors"
	"fmt"
	"reflect"
)

func recErr(p *any) { *p = recover() }

// C recovering function with a func argument, deferred through a thunk.
func run(f func(), name string) {
	inner = fmt.Sprint(name, recover())
	f()
}

func runs(f func(), names ...string) {
	inner = fmt.Sprint(names, recover())
	f()
}

func runAny(f func(), v any) {
	inner = fmt.Sprint(v, recover())
	f()
}

func nothing() {}

func staticConst()    { defer run(nothing, "const "); panic("static const") }
func staticVariadic() { defer runs(nothing, "a", "b"); panic("static variadic") }
func staticAny()      { n := 3; defer runAny(nothing, n); panic("static any") }
func staticLit()      { defer run(func() { rec() }, "lit "); panic("static literal") }
func staticHelper() {
	f := func() { inner = recover() }
	defer calls(f, "x")
	panic("static helper")
}
func calls(f func(), name string) { f() }

// C literal that calls a helper that recovers, then recovers itself.
func literalAfterHelper() {
	f := func() {
		rec()
		a := inner
		b := recover()
		inner = fmt.Sprint(a, " ", b)
	}
	defer f()
	panic("literal after helper")
}

func literalAfterHelperDefined() {
	var h hook = func() {
		rec()
		a := inner
		b := recover()
		inner = fmt.Sprint(a, " ", b)
	}
	defer h()
	panic("literal after helper defined")
}

var lit = func() { inner = recover() }

type U struct{ n int }

func (t U) viaLit()       { lit() }
func (t *U) viaLitP()     { lit() }
func (t U) ExportedLit()  { lit() }
func (t U) withArg(n int) { lit() }

func methodLit() {
	t := U{1}
	f := t.viaLit
	defer f()
	panic("method literal")
}

func methodLitP() {
	t := &U{1}
	f := t.viaLitP
	defer f()
	panic("method literal pointer")
}

func methodLitDirect() {
	t := U{1}
	defer t.viaLit()
	panic("method literal direct")
}

func methodLitArg() {
	t := U{1}
	f := t.withArg
	defer f(1)
	panic("method literal arg")
}

func methodExprLit() {
	f := U.viaLit
	defer f(U{2})
	panic("method expression literal")
}

func reflectMethodLit() {
	f := reflect.ValueOf(U{6}).MethodByName("ExportedLit").Interface().(func())
	defer f()
	panic("reflect method literal")
}

// C func type with methods: the receiver itself is a func.
func (h hook) clean()            { inner = recover(); h() }
func (h hook) other()            { rec(); h() }
func (h hook) cleanArg(s string) { inner = fmt.Sprint(s, recover()) }
func hookClean()                 { h := hook(nothing); defer h.clean(); panic("hook clean") }
func hookOther()                 { h := hook(nothing); defer h.other(); panic("hook other") }
func hookArg()                   { h := hook(nothing); defer h.cleanArg("a "); panic("hook arg") }
func hookValue()                 { h := hook(nothing); f := h.clean; defer f(); panic("hook value") }
func hookConv()                  { defer hook(nothing).clean(); panic("hook conv") }
func hookSlot()                  { h := hook(rec); defer h.clean(); panic("hook slot") }

type handler interface{ handle() }
type C struct{ b D }
type D struct{ n int }

func (a C) handle() { a.b.handle() }
func (b D) handle() { inner = recover() }

func ifaceSame() {
	var h handler = C{}
	defer h.handle()
	panic("interface same name")
}

func ifaceItself() {
	var h handler = D{}
	defer h.handle()
	panic("interface itself")
}

func ifaceValueSame() {
	var h handler = C{}
	f := h.handle
	defer f()
	panic("interface value same name")
}

func ifaceValueItself() {
	var h handler = &D{}
	f := h.handle
	defer f()
	panic("interface value itself")
}

func methodExprSame() {
	f := C.handle
	defer f(C{})
	panic("method expression same name")
}

func methodExprItself() {
	f := (*D).handle
	defer f(&D{})
	panic("method expression itself")
}

func handle() { D{}.handle() }

func funcSame() {
	f := handle
	defer f()
	panic("func same name")
}

func funcFieldArg() {
	s := struct{ f func(func(), string) }{run}
	defer s.f(nothing, "field ")
	panic("func field arg")
}

func funcValueArg() {
	f := run
	defer f(nothing, "value ")
	panic("func value arg")
}

func funcValueVariadic() {
	f := runs
	defer f(nothing, "v", "w")
	panic("func value variadic")
}

func funcValueSpread() {
	f := runs
	xs := []string{"s", "t"}
	defer f(nothing, xs...)
	panic("func value spread")
}

func multi() (func(), string) { return nothing, "multi " }

func funcMulti() {
	f := run
	defer f(multi())
	panic("func multi")
}

func funcMultiStatic() {
	defer run(multi())
	panic("func multi static")
}

func literalVariadicFunc() {
	f := func(g func(), n ...int) { inner = fmt.Sprint(n, recover()); g() }
	defer f(nothing, 1, 2)
	panic("literal variadic func")
}

func recPtr() {
	f := recErr
	defer f(&inner)
	panic("rec pointer")
}

type cancel func() error

func cancelled() {
	var c cancel = func() error { inner = recover(); return errors.New("x") }
	defer c()
	panic("cancel")
}

func cancelledOther() {
	var c cancel = func() error { lit(); return errors.New("x") }
	defer c()
	panic("cancel other")
}

func param(h hook, r func() int) {
	defer h()
	defer r()
	panic("param")
}

func assigned() {
	h := hook(rec)
	defer h()
	h = func() { inner = "wrong" }
	panic("assigned")
}

func assignedCaptured() {
	h := func() int { inner = recover(); return 1 }
	defer h()
	defer func() { h = nil }()
	panic("assigned captured")
}

func loop() {
	for i := range 3 {
		h := hook(func() { inner = fmt.Sprint(inner, i, recover()) })
		defer h()
	}
	panic("loop")
}

func madeDefined() {
	h := reflect.MakeFunc(reflect.TypeOf(hook(nil)), func([]reflect.Value) []reflect.Value { inner = recover(); return nil }).Interface().(hook)
	defer h()
	panic("made defined")
}

func madeVariadic() {
	f := reflect.MakeFunc(reflect.TypeOf(func(...int) {}), func(a []reflect.Value) []reflect.Value { inner = fmt.Sprint(a[0].Len(), recover()); return nil }).Interface().(func(...int))
	defer f(1, 2)
	panic("made variadic")
}

func madeResult() {
	f := reflect.MakeFunc(reflect.TypeOf(func() int { return 0 }), func([]reflect.Value) []reflect.Value {
		inner = recover()
		return []reflect.Value{reflect.ValueOf(3)}
	}).Interface().(func() int)
	defer f()
	panic("made result")
}

func madeOther() {
	f := reflect.MakeFunc(reflect.TypeOf(func() {}), func([]reflect.Value) []reflect.Value { lit(); return nil }).Interface().(func())
	defer f()
	panic("made other")
}

func madeOfMade() {
	t := reflect.TypeOf(func() {})
	g := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { inner = recover(); return nil }).Interface().(func())
	f := reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value { g(); return nil }).Interface().(func())
	defer f()
	panic("made of made")
}

func repanic() {
	defer func() { inner = fmt.Sprint(inner, " / ", recover()); panic("last") }()
	var h hook = func() { r := recover(); panic(fmt.Sprint("again ", r)) }
	defer h()
	panic("repanic")
}

func nested() {
	f := func() {
		inner = "none"
		defer func(g func()) { g() }(func() { inner = fmt.Sprint("inner ", recover()) })
		inner = recover()
		panic("second")
	}
	defer f()
	panic("nested")
}

func goexitLike() {
	g := func(n int) int { inner = fmt.Sprint(n, recover()); return n }
	defer g(9)
	panic("result with argument")
}

var namedCases = []testCase{
	{"staticConst", staticConst}, {"staticVariadic", staticVariadic}, {"staticAny", staticAny},
	{"staticLit", staticLit}, {"staticHelper", staticHelper},
	{"literalAfterHelper", literalAfterHelper}, {"literalAfterHelperDefined", literalAfterHelperDefined},
	{"methodLit", methodLit}, {"methodLitP", methodLitP}, {"methodLitDirect", methodLitDirect},
	{"methodLitArg", methodLitArg}, {"methodExprLit", methodExprLit},
	{"reflectMethodLit", reflectMethodLit},
	{"hookClean", hookClean}, {"hookOther", hookOther}, {"hookArg", hookArg}, {"hookValue", hookValue},
	{"hookConv", hookConv}, {"hookSlot", hookSlot},
	{"ifaceSame", ifaceSame}, {"ifaceItself", ifaceItself},
	{"ifaceValueSame", ifaceValueSame}, {"ifaceValueItself", ifaceValueItself},
	{"methodExprSame", methodExprSame}, {"methodExprItself", methodExprItself}, {"funcSame", funcSame},
	{"funcFieldArg", funcFieldArg}, {"funcValueArg", funcValueArg}, {"funcValueVariadic", funcValueVariadic},
	{"funcValueSpread", funcValueSpread}, {"funcMulti", funcMulti}, {"funcMultiStatic", funcMultiStatic},
	{"literalVariadicFunc", literalVariadicFunc}, {"recPtr", recPtr},
	{"cancelled", cancelled}, {"cancelledOther", cancelledOther},
	{"param", func() { param(func() { inner = recover() }, func() int { lit(); return 1 }) }},
	{"assigned", assigned}, {"assignedCaptured", assignedCaptured}, {"loop", loop},
	{"madeDefined", madeDefined}, {"madeVariadic", madeVariadic}, {"madeResult", madeResult},
	{"madeOther", madeOther}, {"madeOfMade", madeOfMade},
	{"repanic", repanic}, {"nested", nested}, {"goexitLike", goexitLike},
}
