// Named functions that recover, deferred through every kind of name golib may have to read.
package main

import "fmt"

var read any

func recF()                 { read = recover() }
func recG[T any](v T)       { read = recover(); _ = v }
func recTwo[K comparable, V any](k K, v V) { read = recover(); _, _ = k, v }
func helper()               { recF() }
func helperG[T any](v T)    { recG(v) }

type box[T any] struct{ v T }

func (b box[T]) rec()   { read = recover() }
func (b *box[T]) recP() { read = recover() }
func (b box[T]) call()  { b.rec() }

type T struct{ n int }

func (t T) rec()       { read = recover() }
func (t *T) recP()     { read = recover() }
func (t *T) Close() error { read = recover(); return nil }
func (t *T) string() string { read = recover(); return "" }
func (t *T) params()   { read = recover() }

type outer struct{ T }
type outerP struct{ *T }
type outerG[K any] struct{ box[K] }
type outerI struct{ recoverer }

type recoverer interface{ rec() }
type closer interface{ Close() error }

type hook func()

func (h hook) rec() { read = recover() }

type num int

func (n num) rec() { read = recover() }

func run(name string, f func()) {
	read = nil
	defer func() { fmt.Println(name+":", read, "| outer", recover()) }()
	f()
}

func main() {
	t, b := &T{1}, box[int]{1}
	bs := &box[string]{"s"}
	run("func", func() { defer recF(); panic(1) })
	run("func value", func() { f := recF; defer f(); panic(1) })
	run("helper value", func() { f := helper; defer f(); panic(1) })
	run("generic", func() { defer recG(1); panic(1) })
	run("generic string", func() { defer recG("s"); panic(1) })
	run("generic pointer", func() { defer recG(t); panic(1) })
	run("generic value", func() { f := recG[int]; defer f(1); panic(1) })
	run("generic value pointer", func() { f := recG[*T]; defer f(t); panic(1) })
	run("generic two", func() { f := recTwo[string, []int]; defer f("a", nil); panic(1) })
	run("generic helper", func() { f := helperG[int]; defer f(1); panic(1) })
	run("generic method", func() { defer b.rec(); panic(1) })
	run("generic method value", func() { f := b.rec; defer f(); panic(1) })
	run("generic pointer method", func() { defer bs.recP(); panic(1) })
	run("generic pointer method value", func() { f := bs.recP; defer f(); panic(1) })
	run("generic value method through pointer", func() { f := bs.rec; defer f(); panic(1) })
	run("generic method that calls", func() { f := b.call; defer f(); panic(1) })
	run("generic method expression", func() { f := box[int].rec; defer f(b); panic(1) })
	run("generic pointer method expression", func() { f := (*box[string]).recP; defer f(bs); panic(1) })
	run("value method through pointer", func() { defer t.rec(); panic(1) })
	run("value method value", func() { f := t.rec; defer f(); panic(1) })
	run("value method expression", func() { f := T.rec; defer f(*t); panic(1) })
	run("value method pointer expression", func() { f := (*T).rec; defer f(t); panic(1) })
	run("promoted", func() { o := outer{*t}; defer o.rec(); panic(1) })
	run("promoted value", func() { o := &outer{*t}; f := o.recP; defer f(); panic(1) })
	run("promoted pointer", func() { o := outerP{t}; f := o.recP; defer f(); panic(1) })
	run("promoted generic", func() { o := outerG[int]{b}; f := o.rec; defer f(); panic(1) })
	run("promoted generic direct", func() { o := &outerG[string]{*bs}; defer o.recP(); panic(1) })
	run("promoted interface", func() { o := outerI{*t}; defer o.rec(); panic(1) })
	run("promoted interface value", func() { o := outerI{t}; f := o.rec; defer f(); panic(1) })
	run("promoted expression", func() { f := outer.rec; defer f(outer{*t}); panic(1) })
	run("interface", func() { var r recoverer = t; defer r.rec(); panic(1) })
	run("interface value", func() { var r recoverer = *t; f := r.rec; defer f(); panic(1) })
	run("interface expression", func() { f := recoverer.rec; defer f(t); panic(1) })
	run("interface over promoted", func() { var r recoverer = outer{*t}; defer r.rec(); panic(1) })
	run("interface over generic", func() { var r recoverer = b; defer r.rec(); panic(1) })
	run("interface over generic value", func() { var r recoverer = bs; f := r.rec; defer f(); panic(1) })
	run("asserted", func() { defer any(t).(recoverer).rec(); panic(1) })
	run("asserted value", func() { f := any(*t).(interface{ rec() }).rec; defer f(); panic(1) })
	run("closer", func() { var c closer = t; defer c.Close(); panic(1) })
	run("closer value", func() { f := t.Close; defer f(); panic(1) })
	run("named string", func() { f := t.string; defer f(); panic(1) })
	run("named params", func() { f := t.params; defer f(); panic(1) })
	run("func type method", func() { h := hook(func() {}); defer h.rec(); panic(1) })
	run("func type method value", func() { h := hook(func() {}); f := h.rec; defer f(); panic(1) })
	run("number method value", func() { f := num(1).rec; defer f(); panic(1) })
	run("map", func() { m := map[string]func(){"a": recF}; defer m["a"](); panic(1) })
	run("slice helper", func() { s := []func(){helper}; defer s[0](); panic(1) })
	run("returned", func() { g := func() func() { return t.recP }; defer g()(); panic(1) })
	run("parameter", func() { func(f func()) { defer f(); panic(1) }(b.rec) })
	run("hook of func", func() { h := hook(recF); defer h(); panic(1) })
	run("hook of method", func() { var h hook = t.recP; defer h(); panic(1) })
	run("goroutine", func() { d := make(chan bool); go func() { defer close(d); f := t.recP; defer f(); panic(1) }(); <-d })
}
