package main

import "fmt"

// The func value or address that becomes an interface value holds what its receiver was before the calls after it, also where
// another operand moves those calls ahead of the statement.
type item struct{ n int }

func (p *item) m(x int) int { return p.n*10 + x }
func (p item) v(x int) int  { return p.n*100 + x }

type source interface{ m(int) int }
type holder struct {
	n    int
	part item
	p    *item
	i    source
}

func (b *holder) inc() int { b.n++; b.part.n++; return b.n }

// swap is not inlined: gc orders an inlined call in a map literal in another way.
//
//go:noinline
func (b *holder) swap() int    { b.p = &item{7}; b.i = &item{8}; b.n = 50; b.part = item{9}; return 1 }
func note(s string) string     { fmt.Print(s, " "); return s }
func mkb(b *holder) *holder    { fmt.Print("mk "); return b }
func use2(a, b any)            { show(a, b) }
func use3(a any, b any, c any) { show(a, b, c) }

func show(args ...any) {
	for _, a := range args {
		switch x := a.(type) {
		case func(int) int:
			fmt.Print("func ", x(1), " ")
		case *item:
			fmt.Print("part ", x.n, " ")
		default:
			fmt.Print(x, " ")
		}
	}
}
func showTyped(g func(int) int, n any)            { show(g, n) }
func showTyped3(g func(int) int, h any, n any)    { show(g, h, n) }
func mixed(g any, h func(int) int, n any)         { show(g, h, n) }
func mixed4(n any, g any, h func(int) int, k any) { show(n, g, h, k) }

type twoAny struct{ a, b any }

func fresh() *holder { return &holder{n: 1, part: item{2}, p: &item{3}, i: &item{4}} }

func with(name string, run func(b *holder)) {
	defer func() { fmt.Println("|", name, recover()) }()
	run(fresh())
}

var shared = fresh()

func boxedValues() {
	with("i.m", func(b *holder) { show(b.i.m, b.swap()) })
	with("p.m", func(b *holder) { show(b.p.m, b.swap()) })
	with("part.m", func(b *holder) { show(b.part.m, b.swap()) })
	with("part.v", func(b *holder) { show(b.part.v, b.swap()) })
	with("p.v", func(b *holder) { show(b.p.v, b.swap()) })
	with("typed i.m", func(b *holder) { showTyped(b.i.m, b.swap()) })
	with("typed p.m", func(b *holder) { showTyped(b.p.m, b.swap()) })
	with("typed part.v", func(b *holder) { showTyped(b.part.v, b.swap()) })
	with("typed p.v", func(b *holder) { showTyped(b.p.v, b.swap()) })
	with("i.m n", func(b *holder) { show(b.i.m, b.n, b.swap()) })
	with("p.m n", func(b *holder) { show(b.p.m, b.n, b.swap()) })
	with("part.m n", func(b *holder) { show(b.part.m, b.n, b.swap()) })
	with("part.v n", func(b *holder) { show(b.part.v, b.n, b.swap()) })
	with("p.v n", func(b *holder) { show(b.p.v, b.n, b.swap()) })
	with("n i.m", func(b *holder) { show(b.n, b.i.m, b.swap()) })
	with("n p.v", func(b *holder) { show(b.n, b.p.v, b.swap()) })
	with("i.m two", func(b *holder) { show(b.i.m, b.swap(), b.p.v, b.inc()) })
	with("part.v two", func(b *holder) { show(b.part.v, b.inc(), b.part.v, b.inc()) })
	with("part.v two n", func(b *holder) { show(b.part.v, b.inc(), b.n, b.part.v, b.inc()) })
	with("fixed", func(b *holder) { use3(b.i.m, b.n, b.swap()) })
	with("fixed2", func(b *holder) { use2(b.p.m, b.swap()) })
	with("lit", func(b *holder) { show([]any{b.i.m, b.n, b.swap()}...) })
	with("twoAny", func(b *holder) { x := twoAny{b.i.m, b.swap()}; show(x.a, x.b) })
	with("mixed", func(b *holder) { mixed(b.i.m, b.i.m, b.swap()) })
	with("mixed v", func(b *holder) { mixed(b.p.v, b.p.v, b.swap()) })
	with("mixed part.v", func(b *holder) { mixed(b.part.v, b.part.v, b.swap()) })
	with("typed3", func(b *holder) { showTyped3(b.i.m, b.i.m, b.swap()) })
	with("typed3 v", func(b *holder) { showTyped3(b.part.v, b.part.v, b.swap()) })
	with("mixed4", func(b *holder) { mixed4(b.inc(), b.part.v, b.part.v, b.swap()) })
	with("mk", func(b *holder) { show(mkb(b).i.m, b.swap()) })
	with("mk v", func(b *holder) { show(mkb(b).part.v, b.swap()) })
	with("mk n", func(b *holder) { show(mkb(b).i.m, b.n, b.swap()) })
	with("mk v n", func(b *holder) { show(mkb(b).p.v, b.n, b.swap()) })
	with("after", func(b *holder) { show(b.swap(), b.i.m, b.p.v) })
	with("addr n", func(b *holder) { show(&b.part, b.n, b.swap()) })
	with("addr p", func(b *holder) {
		q := b
		h := func() int { q = fresh(); q.part.n = 77; return 1 }
		show(&q.part, h())
		show(q.part.m, h())
	})
	with("local i", func(b *holder) {
		i := b.i
		h := func() int { i = &item{66}; return 1 }
		show(i.m, h())
		showTyped(i.m, h())
		show(i.m, b.n, h())
	})
	with("local i again", func(b *holder) { i := b.i; h := func() int { i = &item{66}; return 1 }; showTyped(i.m, h()) })
	with("local p", func(b *holder) { p := b.p; h := func() int { p = &item{66}; return 1 }; show(p.m, h()); show(p.v, h()) })
	with("local p v", func(b *holder) { p := b.p; h := func() int { p = &item{66}; return 1 }; show(p.v, h()) })
	with("local p v typed", func(b *holder) { p := b.p; h := func() int { p = &item{66}; return 1 }; showTyped(p.v, h()) })
	with("local part", func(b *holder) {
		p := b.part
		h := func() int { p = item{66}; return 1 }
		show(p.v, h())
		show(p.m, h())
	})
	with("conv", func(b *holder) { show(any(b.i.m), b.swap()) })
	with("conv func", func(b *holder) { show((func(int) int)(b.i.m), b.swap()) })
	with("assign", func(b *holder) { var x, y any; x, y = b.i.m, b.swap(); show(x, y) })
	with("assign v", func(b *holder) { var x, y any; x, y = b.part.v, b.swap(); show(x, y) })
	with("assign p v", func(b *holder) { var x, y any; x, y = b.p.v, b.swap(); show(x, y) })
	with("decl", func(b *holder) { var x, y any = b.p.v, b.swap(); show(x, y) })
	with("decl i", func(b *holder) { var x, y any = b.i.m, b.swap(); show(x, y) })
	with("define", func(b *holder) { x, y := b.part.v, b.swap(); show(x, y) })
	with("return", func(b *holder) { show(func() (any, any) { return b.i.m, b.swap() }()) })
	with("return v", func(b *holder) { show(func() (any, any) { return b.part.v, b.swap() }()) })
	with("return v typed", func(b *holder) { show(func() (func(int) int, any) { return b.part.v, b.swap() }()) })
	with("and", func(b *holder) { fmt.Print(fmt.Sprint(b.n) == "1" && len([]any{b.i.m, b.swap()}) == 2, b.n) })
	with("global", func(b *holder) { show(shared.i.m, shared.swap()) })
	with("global v", func(b *holder) { shared = fresh(); show(shared.part.v, shared.n, shared.swap()) })
	with("defer", func(b *holder) { defer show(b.i.m, b.swap()); note("after") })
	with("defer v", func(b *holder) { defer show(b.part.v, b.n, b.swap()); note("after") })
	with("map", func(b *holder) {
		m := map[string]any{"a": b.i.m, "b": b.swap()}
		show(m["a"], m["b"])
	})
	with("map v", func(b *holder) {
		m := map[string]any{"a": b.part.v, "b": b.swap(), "c": b.part.v}
		show(m["a"], m["b"], m["c"])
	})
	with("map i key", func(b *holder) {
		m := map[string]any{note("a"): b.i.m, note("b"): b.swap(), note("c"): b.i.m}
		show(m["a"], m["b"], m["c"])
	})
	with("append", func(b *holder) { show(append([]any{}, b.i.m, b.swap())...) })
	with("append n", func(b *holder) { show(append([]any{}, b.part.v, b.n, b.swap())...) })
	with("chan", func(b *holder) {
		c := make(chan int, 2)
		c <- 5
		show(b.i.m, b.n, <-c, b.swap())
	})
	with("nested", func(b *holder) { show(b.i.m, fmt.Sprint(b.n, b.swap())) })
}
