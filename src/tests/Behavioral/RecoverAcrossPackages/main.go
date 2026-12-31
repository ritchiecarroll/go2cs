// Go's recover works only in the deferred function itself, whichever package the function, or the defer, is in. An exported
// function that recovers is deferred by packages that go2cs converts on their own, and a package defers functions that
// it knows by their type alone. A method value, a func that reflect makes and a func value of a variadic function
// hide which function they call.
//
// Each case runs 40 times in each of 4 rounds, and every answer is counted, since the JIT compiles the code again, optimized, in
// between (see RecoverThroughFuncValue).
package main

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"RecoverAcrossPackages/lib"
)

func rec()               { lib.Read = recover() }
func recAs(name string)  { lib.Read = with(name, recover()) }
func recRet() error      { lib.Read = recover(); return nil }
func recAll(ns ...int)   { lib.Read = with(fmt.Sprint(ns), recover()) }
func recOf[T any](v T)   { lib.Read = with(fmt.Sprint(v), recover()) }
func recLater()          { defer recover() }
func help()              { rec() }
func helpAs(name string) { recAs(name) }
func helpRet() error     { return recRet() }
func helpAll(ns ...int)  { recAll(ns...) }
func around()            { lib.Catch() }

func with(name string, r any) any {
	if r == nil {
		return nil
	}
	return fmt.Sprint(name, ":", r)
}

func closeAll(fs ...func()) {
	for _, f := range fs {
		f()
	}
}

type variadic func(...int)

type res struct{ n int }

func (r res) Close()              { rec() }
func (r res) CloseAs(n int) int   { rec(); return n }
func (r *res) ClosePtr()          { rec() }
func (r res) Catch()              { lib.Read = with(fmt.Sprint(r.n), recover()) }
func (r *res) CatchAs(n int) bool { lib.Read = with(fmt.Sprint(r.n, n), recover()); return true }
func (r *res) Do()                { lib.Read = with(fmt.Sprint(r.n), recover()) }
func (r res) clean()              { lib.Read = with(fmt.Sprint(r.n), recover()) }
func (r res) calls()              { r.clean() }

type outer struct{ *res }
type wrap struct{ *lib.Guard }

type doFunc func()

func (f doFunc) Do() { f() }

func answer(f func()) (text string) {
	lib.Read = "not run"
	defer func() { text = fmt.Sprint(lib.Read, ", then ", recover()) }()
	f()
	return
}

func main() {
	g := &lib.Guard{Name: "g"}
	w := wrap{g}
	r := &res{7}
	var closer lib.Closer = w
	var resetter lib.Resetter = g
	hook := lib.Hook(rec)
	box := &lib.Box[string]{}
	byName := func(v any, name string) any { return reflect.ValueOf(v).MethodByName(name).Interface() }

	cases := []struct {
		name string
		f    func()
	}{
		// An exported function that recovers, deferred: it stops the panic.
		{"exported", func() { defer lib.Catch(); panic(1) }},
		{"exported, argument", func() { defer lib.CatchAs("a"); panic(1) }},
		{"exported, variadic", func() { defer lib.CatchAll("a", "b"); panic(1) }},
		{"exported, result", func() { defer lib.CatchRet(); panic(1) }},
		{"exported, generic", func() { defer lib.CatchOf(3); panic(1) }},
		{"exported, error", func() { var err error; defer lib.CatchErr(&err); panic(1) }},
		{"exported, defer recover", func() { defer lib.CatchLater(); panic(1) }},
		{"exported, twice", func() { defer lib.CatchTwice(); panic(1) }},
		{"exported, func value", func() { f := lib.CatchOf[string]; defer f("v"); panic(1) }},
		{"exported, handler", func() { defer lib.Handler()(); panic(1) }},
		{"method", func() { defer g.Close(); panic(1) }},
		{"method, pointer", func() { defer g.ClosePtr(); panic(1) }},
		{"method, arguments", func() { defer g.CloseAs(2); panic(1) }},
		{"method, promoted", func() { defer w.ClosePtr(); panic(1) }},
		{"method, interface", func() { defer closer.Close(); panic(1) }},
		{"method, name of a type", func() { defer resetter.Reset(); panic(1) }},
		{"method, name of a type, value", func() { f := resetter.Reset; defer f(); panic(1) }},
		{"method, value", func() { f := g.CloseAs; defer f(4); panic(1) }},
		{"method, interface's value", func() { f := closer.Close; defer f(); panic(1) }},
		{"method, generic", func() { f := box.Put; defer f("p"); panic(1) }},
		{"method, expression", func() { f := lib.Guard.CloseAs; defer f(*g, 5); panic(1) }},

		// The same functions called by the deferred one: they read nil, and the panic goes on.
		{"exported, called", func() { defer func() { lib.Catch() }(); panic(1) }},
		{"exported, called with an argument", func() { defer func() { lib.CatchAs("a") }(); panic(1) }},
		{"exported, called variadic", func() { defer func() { lib.CatchAll("a") }(); panic(1) }},
		{"exported, called generic", func() { defer func() { lib.CatchOf("x") }(); panic(1) }},
		{"exported, called error", func() { var err error; defer func() { lib.CatchErr(&err) }(); panic(1) }},
		{"exported, called defer recover", func() { defer func() { lib.CatchLater() }(); panic(1) }},
		{"exported, called by a function", func() { defer around(); panic(1) }},
		{"exported, called by its package", func() { defer lib.Around(); panic(1) }},
		{"exported, called by its package with an argument", func() { defer lib.AroundAs("s"); panic(1) }},
		{"exported, called by a literal of its package", func() { defer lib.AroundLit(); panic(1) }},
		{"exported, called by a runner", func() { defer lib.Run(lib.Catch); panic(1) }},
		{"method, called", func() { defer func() { g.Close() }(); panic(1) }},
		{"method, called with arguments", func() { defer func() { g.CloseAs(2) }(); panic(1) }},
		{"method, called on an interface", func() { defer func() { closer.Close() }(); panic(1) }},

		// A method value of another package's type.
		{"hook", func() { f := hook.Fire; defer f(); panic(1) }},
		{"hook, pointer", func() { f := hook.FirePtr; defer f(); panic(1) }},
		{"hook, argument", func() { f := hook.With; defer f("x"); panic(1) }},
		{"hook, interface", func() { var i lib.Firer = hook; f := i.Fire; defer f(); panic(1) }},
		{"hook, by name", func() { defer hook.Fire(); panic(1) }},

		// A method that reflect hands out.
		{"reflect, called", func() { f := byName(*r, "Close").(func()); defer f(); panic(1) }},
		{"reflect, called with a result", func() { f := byName(*r, "CloseAs").(func(int) int); defer f(3); panic(1) }},
		{"reflect, called on a pointer", func() { f := byName(r, "ClosePtr").(func()); defer f(); panic(1) }},
		{"reflect, recovers", func() { f := byName(*r, "Catch").(func()); defer f(); panic(1) }},
		{"reflect, recovers with a result", func() { f := byName(r, "CatchAs").(func(int) bool); defer f(3); panic(1) }},
		{"reflect, recovers, another package's", func() { f := byName(g, "CloseAs").(func(int) error); defer f(3); panic(1) }},
		{"reflect, Call", func() { defer reflect.ValueOf(r).MethodByName("Catch").Call(nil); panic(1) }},

		// A variadic function in a func value.
		{"variadic, called", func() { f := closeAll; defer f(rec); panic(1) }},
		{"variadic, helper", func() { f := helpAll; defer f(1); panic(1) }},
		{"variadic, recovers", func() { f := recAll; defer f(1, 2); panic(1) }},
		{"variadic, of a defined type", func() { var f variadic = recAll; defer f(1); panic(1) }},
		{"variadic, helper of a defined type", func() { var f variadic = helpAll; defer f(1); panic(1) }},

		// A function of this package that another package defers.
		{"handed", func() { lib.Defer(rec) }},
		{"handed, argument", func() { lib.DeferArg(recAs, "a") }},
		{"handed, result", func() { lib.DeferRet(recRet) }},
		{"handed, variadic", func() { lib.DeferAll(recAll) }},
		{"handed, generic", func() { lib.DeferOf(recOf[int], 4) }},
		{"handed, defer recover", func() { lib.Defer(recLater) }},
		{"handed, field", func() { lib.Hooks{Done: rec}.Run() }},
		{"handed, method value", func() { lib.Defer(r.clean) }},
		{"handed, method expression", func() { lib.DeferOf(res.clean, *r) }},
		{"handed, interface", func() { lib.DeferDo(r) }},
		{"handed, promoted", func() { lib.DeferDo(outer{r}) }},
		{"handed, interface's method value", func() { lib.DeferDoValue(r) }},
		{"handed, helper", func() { lib.Defer(help) }},
		{"handed, helper with an argument", func() { lib.DeferArg(helpAs, "b") }},
		{"handed, helper with a result", func() { lib.DeferRet(helpRet) }},
		{"handed, variadic helper", func() { lib.DeferAll(helpAll) }},
		{"handed, method value that calls", func() { lib.Defer(r.calls) }},
		{"handed, interface that calls", func() { lib.DeferDo(doFunc(rec)) }},
		{"handed, called", func() { lib.DeferLit(rec) }},
		{"handed, called by a helper", func() { lib.DeferHelp(r) }},
		{"handed, sync.OnceFunc", func() { lib.Defer(sync.OnceFunc(rec)) }},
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
