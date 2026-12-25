package main

import (
	"fmt"
	"io"
	"strings"
)

// 1: a field with its struct's name, and types defined over that struct.
type expr struct {
	pos  int
	expr any
}
type andExpr expr
type deep andExpr

type both struct {
	twin any
	both int
}
type twin both

type chain struct{ chain, link, last int }
type link chain
type last link

type pair[T any] struct {
	pair T
	n    int
}
type ints pair[int]

type holder struct{ andExpr }

func (e *andExpr) set(v any) { e.expr = v }
func (e andExpr) get() any   { return e.expr }

// 2: func types whose names C# reserves or uses.
type Equals func(a, b int) bool
type ToString func() string
type event func(int) int
type lock func() string
type Finalize[T any] func(T) T

// 3: types defined over an interface, inside alias targets.
type T any
type R io.Reader
type E error
type table[K comparable, V any] struct{ m map[K]V }
type HashMap = table[T, T]
type Readers = []R
type Fails = map[string]E
type Make = func(T) E
type Ptr = *T

func (t *table[K, V]) put(k K, v V) {
	if t.m == nil {
		t.m = map[K]V{}
	}
	t.m[k] = v
}

func main() {
	a := andExpr{pos: 1, expr: "x"}
	a.set("y")
	p := &a
	p.expr = fmt.Sprint(p.expr, "z")
	d := deep{expr: 2}
	d.expr = d.expr.(int) + 1
	h := holder{andExpr{expr: "held"}}
	e := expr(a)
	fmt.Println(1, a.expr, a.get(), d.expr, h.expr, h.get(), e.expr, expr{expr: 4}.expr, *(&a.expr), andExpr(e) == a)
	tw := twin{twin: "t", both: 2}
	c := last{chain: 1, link: 2, last: 3}
	l := link(c)
	l.link++
	i := ints{pair: 5, n: 1}
	i.pair++
	fmt.Println(1, tw.twin, tw.both, both(tw).both, c.chain, c.link, c.last, l.link, chain(l).link, i.pair, pair[int](i).pair)
	var eq Equals = func(a, b int) bool { return a == b }
	var ts ToString = func() string { return "ts" }
	var ev event = func(i int) int { return i + 1 }
	var lk lock = func() string { return "locked" }
	var fin Finalize[string] = strings.ToUpper
	fmt.Println(2, eq(1, 1), ts(), ev(1), lk(), fin("f"), fmt.Sprintf("%T %T %T", eq, ev, fin))
	var m HashMap
	m.put("k", 1)
	m.put(2, "v")
	rs := Readers{strings.NewReader("abc")}
	buf := make([]byte, 2)
	k, _ := rs[0].Read(buf)
	fs := Fails{"e": io.EOF}
	var mk Make = func(t T) E { return fmt.Errorf("made %v", t) }
	var t T = 7
	var pt Ptr = &t
	fmt.Println(3, len(m.m), m.m["k"], m.m[2], k, string(buf), fs["e"], mk(1), *pt, fmt.Sprintf("%T %T", m, fs))
}
