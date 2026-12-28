package main

import "fmt"

// A package var set from a call of a func literal whose RESULT is an unnamed struct or interface: the declaration
// and the literal name one type. Each named its own before (CS0029).

var table = func() struct {
	name string
	n    int
} {
	return struct {
		name string
		n    int
	}{"a", 1}
}()

var list = func() []struct{ k, v string } { return []struct{ k, v string }{{"k", "v"}} }()

var ptr = func() *struct{ m int } { return &struct{ m int }{3} }()

var byName = (func(n int) map[string]struct{ a, b int } { return map[string]struct{ a, b int }{"k": {n, 2}} })(5)

var face = func() interface{ String() string } { return stringer(7) }()

type stringer int

func (s stringer) String() string { return fmt.Sprint("s", int(s)) }

var maker = func() func() struct{ z int } { return func() struct{ z int } { return struct{ z int }{9} } }()

var named = func() (r struct{ q int }) { r.q = 8; return }()

var first, second = func() struct{ f int } { return struct{ f int }{1} }(), func() []struct{ s string } { return []struct{ s string }{{"two"}} }()

var pointed = &addressed

var addressed = func() struct{ v [2]int } { return struct{ v [2]int }{[2]int{table.n, 6}} }()

// The literal stands deeper in the initializer.
var derefed = *func() *struct{ h int } { return &struct{ h int }{6} }()

var passed = same(func() struct{ s int } { return struct{ s int }{14} }())

var chosen = map[string]*struct{ w int }{"a": func() *struct{ w int } { return &struct{ w int }{18} }()}["a"]

var twice = []struct{ q2 int }{func() struct{ q2 int } { return struct{ q2 int }{1} }(), func() struct{ q2 int } { return struct{ q2 int }{2} }()}

func same[T any](v T) T { return v }

// The literal is the value itself.
var uncalled = func() struct{ u int } { return struct{ u int }{11} }

// Controls: several results, an empty struct, and an unnamed struct parameter.
var pair, size = func() (struct{ x, y int }, int) { return struct{ x, y int }{1, 2}, 2 }()

var set = func() map[string]struct{} { return map[string]struct{}{"a": {}} }()

var taking = func(p struct{ t int }) int { return p.t }

func showResults() {
	pointed.v[0]++
	fmt.Println(table, list[0].v, ptr.m, byName["k"].a, face.String(), maker().z, named, first.f, second[0].s, addressed)
	fmt.Println(derefed, passed.s, chosen.w, twice, pair.y, size, len(set), uncalled().u, taking(struct{ t int }{12}))

	table = struct {
		name string
		n    int
	}{"b", 2}
	other := table
	other.n++
	fmt.Println(table == other, table, other)
}
