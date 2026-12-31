package main

import "fmt"

// A method value or an address that becomes an interface value is found at its place: variadic(i.m, f()) with a nil i panics
// and does not run f. For a parameter of the func type it is found after the calls (receivers.go).

type getter interface{ m(int) int }

type leaf struct{ n int }

func (p *leaf) m(x int) int { return x }
func (p leaf) v(x int) int  { return x }

type branch struct {
	leaf leaf
	val  int
	arr  [3]int
	ptr  *leaf
	fn   func(int) int
}

type tree struct {
	n      int
	leaf   leaf
	branch branch
	ptr    *leaf
}

type anyPair struct{ g, n any }

func run(s string) string { fmt.Print(s, " "); return s }

func variadic(args ...any) int         { fmt.Print("used "); return len(args) }
func fixedAny(g any, n any) int        { fmt.Print("used "); return 0 }
func typed(g func(int) int, n any) int { fmt.Print("used "); return 0 }
func typedPtr(p *leaf, n any) int      { fmt.Print("used "); return 0 }
func asGetter(g getter, n any) int     { fmt.Print("used "); return 0 }
func generic[T any](a T, n any) int    { fmt.Print("used "); return 0 }

func boxed() {
	var i getter
	var w *tree
	var p *leaf
	var pa *[3]int
	var pg *getter
	s := []*leaf{}
	fs := []func(int) int{}
	k := 5

	try("boxed interface method variadic", func() { variadic(i.m, run("a")) })
	try("boxed interface method fixedAny", func() { fixedAny(i.m, run("a")) })
	try("boxed interface method lit", func() { _ = []any{i.m, run("a")} })
	try("boxed interface method sprint", func() { fmt.Sprint(i.m, run("a")) })
	try("boxed interface method typed", func() { typed(i.m, run("a")) })
	try("boxed interface method struct lit", func() { _ = anyPair{i.m, run("a")} })
	try("boxed interface method conv", func() { fixedAny(any(i.m), run("a")) })
	try("boxed interface method second", func() { fixedAny(run("a"), i.m) })
	try("boxed interface method between", func() { variadic(run("a"), i.m, run("b")) })
	try("boxed interface method assign", func() { var x, y any = i.m, run("a"); fmt.Print(x, y) })
	try("boxed interface method assign2", func() { var x, y any; x, y = i.m, run("a"); fmt.Print(x, y) })
	try("boxed interface method define", func() { x, y := i.m, run("a"); fmt.Print(x, y) })
	try("boxed interface method gen", func() { generic(i.m, run("a")) })
	try("boxed interface method gen any", func() { generic[any](i.m, run("a")) })
	try("boxed interface method return", func() { _, _ = func() (any, any) { return i.m, run("a") }() })
	try("boxed interface method return typed", func() { _, _ = func() (func(int) int, any) { return i.m, run("a") }() })
	try("boxed interface method map lit", func() { _ = map[string]any{run("k"): i.m, run("a"): run("b")} })
	try("boxed interface method defer", func() { defer variadic(i.m, run("a")) })
	try("boxed interface method nested", func() { variadic(variadic(i.m), run("a")) })
	try("boxed interface method paren", func() { variadic((i.m), run("a")) })
	try("boxed ptr any", func() { variadic(w.leaf.m, run("a")) })
	try("boxed ptr typed", func() { typed(w.leaf.m, run("a")) })
	try("boxed ptr inner any", func() { variadic(w.branch.leaf.m, run("a")) })
	try("boxed val any", func() { variadic(p.v, run("a")) })
	try("boxed val typed", func() { typed(p.v, run("a")) })
	try("boxed val field any", func() { variadic(w.leaf.v, run("a")) })
	try("boxed val field typed", func() { typed(w.leaf.v, run("a")) })
	try("boxed ptr nil ok any", func() { variadic(p.m, run("a")) })
	try("boxed index any", func() { variadic(s[k].m, run("a")) })
	try("boxed index typed", func() { typed(s[k].m, run("a")) })
	try("boxed pg any", func() { variadic((*pg).m, run("a")) })
	try("boxed pg typed", func() { typed((*pg).m, run("a")) })
	try("func index any", func() { variadic(fs[k], run("a")) })
	try("func index typed", func() { typed(fs[k], run("a")) })
	try("addr any", func() { variadic(&w.leaf, run("a")) })
	try("addr typed", func() { typedPtr(&w.leaf, run("a")) })
	try("addr face", func() { asGetter(&w.leaf, run("a")) })
	try("addr inner any", func() { fixedAny(&w.branch.leaf, run("a")) })
	try("addr lit", func() { _ = []any{&w.leaf, run("a")} })
	try("addr sprint", func() { fmt.Sprint(&w.leaf, run("a")) })
	try("addr index any", func() { variadic(&s[k], run("a")) })
	try("addr pa any", func() { variadic(&pa[1], run("a")) })
	try("addr typed lit", func() { _ = []*leaf{&w.leaf, func() *leaf { run("a"); return nil }()} })
	try("ptr.field any", func() { variadic(w.ptr, run("a")) })
	try("ptr.field face", func() { asGetter(w.ptr, run("a")) })
	try("in.ptr any", func() { variadic(w.branch.ptr, run("a")) })
	try("val any", func() { variadic(w.branch.val, run("a")) })
	try("n any", func() { variadic(w.n, run("a")) })
	try("arr any", func() { variadic(w.branch.arr, run("a")) })
	try("fn any", func() { variadic(w.branch.fn, run("a")) })
	try("deref part any", func() { variadic(*p, run("a")) })
	try("two", func() { variadic(run("a"), w.ptr, run("b"), w.branch.val, run("c")) })
	try("lit ptr", func() { _ = []any{w.ptr, run("a")} })
	try("add", func() { variadic(w.n+1, run("a")) })
}
