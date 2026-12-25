// Order of deferred interface calls, and recover called through an interface method.
package main

import (
	"fmt"
	"runtime"
)

type guard interface {
	Recover()
	RecoverR() any
	Deep()
	Note(s string)
	Tag() string
	Boom()
}

type g struct{ name string }

func helper() any { return recover() }

func (x *g) Recover() {
	if e := recover(); e != nil {
		fmt.Println("  ", x.name, "recovered:", e)
	} else {
		fmt.Println("  ", x.name, "nothing to recover")
	}
}
func (x *g) RecoverR() any { e := recover(); fmt.Println("  ", x.name, "recoverR:", e); return e }
func (x *g) Deep()         { fmt.Println("  ", x.name, "deep:", helper()) }
func (x *g) Note(s string) { fmt.Println("  ", x.name, s) }
func (x *g) Tag() string   { fmt.Println("  ", x.name, "tag"); return x.name }
func (x *g) Boom()         { panic("boom from " + x.name) }

type gv struct{ name string }

func (x gv) Recover() {
	if e := recover(); e != nil {
		fmt.Println("  ", x.name, "recovered:", e)
	}
}
func (x gv) RecoverR() any { e := recover(); fmt.Println("  ", x.name, "recoverR:", e); return e }
func (x gv) Deep()         { fmt.Println("  ", x.name, "deep:", helper()) }
func (x gv) Note(s string) { fmt.Println("  ", x.name, s) }
func (x gv) Tag() string   { fmt.Println("  ", x.name, "tag"); return x.name }
func (x gv) Boom()         { panic("boom from " + x.name) }

type wrap struct{ guard }

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			_, isRuntime := r.(runtime.Error)
			fmt.Println(name, "panicked:", r, isRuntime)
		} else {
			fmt.Println(name, "returned")
		}
	}()
	f()
}

func named(h guard) (n int) {
	defer h.Recover()
	n = 1
	panic("in named")
}

func namedR(h guard) (n int, err error) {
	defer h.RecoverR()
	n = 2
	panic("in namedR")
}

func main() {
	var a guard = &g{"a"}
	var b guard = &g{"b"}
	var v guard = gv{"v"}
	var none guard

	run("recover", func() { defer a.Recover(); panic("p1") })
	run("recover with result", func() { defer a.RecoverR(); panic("p2") })
	run("recover two levels down", func() { defer a.Deep(); panic("p3") })
	run("recover, value in interface", func() { defer v.Recover(); panic("p4") })
	run("recover with result, value in interface", func() { defer v.RecoverR(); panic("p5") })
	run("recover, promoted", func() { w := wrap{a}; defer w.Recover(); panic("p6") })
	run("recover with result, promoted", func() { w := &wrap{a}; defer w.RecoverR(); panic("p7") })
	run("recover, no panic", func() { defer a.Recover(); defer a.RecoverR() })
	run("named result", func() { fmt.Println("  n", named(a)) })
	run("named results", func() { n, err := namedR(a); fmt.Println("  n", n, err) })
	run("order", func() {
		defer a.Note("first")
		defer b.Tag()
		defer func() { fmt.Println("   literal") }()
		defer v.Note("fourth")
		defer a.Tag()
	})
	run("loop", func() {
		hs := []guard{a, b, v}
		for i, h := range hs {
			defer h.Note(fmt.Sprint("loop ", i))
			defer h.Tag()
		}
		for i := 0; i < 2; i++ {
			defer hs[i].Tag()
			hs[i] = v
		}
	})
	run("closure", func() {
		c := a
		func() {
			defer c.Tag()
			defer c.Note("inner")
			c = b
		}()
		fmt.Println("   after inner")
		c.Note("outer now")
	})
	run("panic between", func() {
		defer a.Tag()
		if a != nil {
			panic("between")
		}
		defer b.Tag()
	})
	run("nil between", func() {
		defer a.Tag()
		defer none.Tag()
		defer b.Tag()
	})
	run("nil between, no result", func() {
		defer a.Note("x")
		defer none.Note("y")
		defer b.Note("z")
	})
	run("deferred call panics, next recovers", func() {
		defer a.Recover()
		defer b.Boom()
		panic("first")
	})
	run("deferred call panics, none recovers", func() {
		defer a.Tag()
		defer b.Boom()
	})
	run("recover then later defer runs", func() {
		defer a.Note("last")
		defer a.Recover()
		defer b.Tag()
		panic("p8")
	})
	run("argument order", func() {
		i := 0
		next := func() string { i++; return fmt.Sprint("arg ", i) }
		defer a.Note(next())
		defer b.Note(next())
		i = 10
	})
}
