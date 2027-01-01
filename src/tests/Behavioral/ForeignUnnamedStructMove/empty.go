package main

import (
	"fmt"

	"ForeignUnnamedStructMove/lib"
	pos "ForeignUnnamedStructMove/v2"
)

// The empty struct has no fields to move, and Go converts it as any other: `take(struct{}{})` where the parameter is
// another package's `type None struct{}`. In C# the two are lib's None and golib's EmptyStruct, and none of the forms
// below built (CS0029, CS1503, CS0030). An operand that is a call runs once.

type own struct{}

type holder struct {
	n lib.None
	s struct{}
}

type maker interface{ make() lib.None }

func (h holder) make() lib.None { return h.s }

func plain() struct{} { calls++; return struct{}{} }

func named() lib.None { calls++; return struct{}{} }

func swapped() (struct{}, lib.None) { return named(), plain() }

func back() (s struct{}) { s = named(); return }

func countNamed(ns ...lib.None) int { return len(ns) }

func countPlain(ss ...struct{}) int { return len(ss) }

func typeOf[T any](v T) string { return fmt.Sprintf("%T", v) }

func empty() {
	calls = 0

	var n lib.None = plain()
	var s struct{} = named()
	fmt.Println(n, s, n == struct{}{}, struct{}{} == n, n == s, s != n)

	h := holder{struct{}{}, n}
	fmt.Println(h == holder{n: s, s: lib.None{}}, h.make(), lib.Take(s), lib.Take(struct{}{}), lib.Take(plain()))
	h.s, h.n = h.n, h.s

	a, b := swapped()
	a, b = b, a
	fmt.Println(a, b, back(), countNamed(s, struct{}{}, n, plain()), countPlain(n, named(), s))

	set := map[string]struct{}{"a": n}
	set["b"] = named()
	keys := map[lib.None]int{s: 1}
	keys[plain()]++
	fmt.Println(len(set), keys[s], len(keys))

	f := func(n lib.None) struct{} { return n }
	fmt.Println(f(struct{}{}), f(s))

	done := make(chan struct{}, 2)
	done <- n
	done <- named()
	n = <-done
	fmt.Println(lib.None(<-done), struct{}(named()), lib.None(plain()), own(n), lib.None(own{}), struct{}(n))

	unit := lib.Unit(n)
	n = lib.None(unit)
	s = unit
	var x any = struct{}(unit)
	_, isNamed := x.(lib.None)
	_, isPlain := x.(struct{})
	fmt.Println(isNamed, isPlain, typeOf(struct{}(n)), typeOf(lib.None(s)))

	p := &n
	*p = struct{}{}
	cells := [2]lib.None{1: s}
	cells[0] = plain()

	switch n {
	case struct{}{}:
		fmt.Println("same")
	}

	for _, n = range [3]struct{}{} {
		calls++
	}

	defer func(n lib.None) { fmt.Println("deferred", n, calls) }(plain())

	select {
	case done <- n:
	default:
	}

	var m maker = h
	s = m.make()
	lib.Done = n
	n = lib.Done
	n = lib.Give()
	fmt.Println(cells, *p, lib.Done == n, len(done))
}

type taker func(n lib.None, p pos.Pos) string

func bothPlain() (struct{}, struct{ Line, Column int }) { calls++; return struct{}{}, lib.Origin() }

func bothNamed() (lib.None, pos.Pos) { calls++; return lib.None{}, next() }

func forwarded() (lib.None, pos.Pos) { return bothPlain() }

func takeBoth(n lib.None, p pos.Pos) string { return fmt.Sprint(n, p) }

// several has the places where the value has no expression of its own, or stands beside a tag or a key: a call of several
// results, the two-value forms, a range clause that assigns, a map's key, a case, and an argument of a defined func type.
func several() {
	calls = 0

	var n lib.None
	var p pos.Pos
	n, p = bothPlain()
	fmt.Println(n, p)

	s, start := lib.Done, lib.Last
	s, start = bothNamed()
	fmt.Println(s, start)
	fmt.Println(forwarded())
	fmt.Println(takeBoth(bothPlain()))

	for _, n = range []struct{}{{}, {}} {
		fmt.Print(n, " ")
	}

	ends := []struct{ Line, Column int }{{5, 6}, start}

	for _, p = range ends {
		fmt.Print(p, " ")
	}

	p.Line = 1
	fmt.Println(start.Line != 1)

	byName := map[string]struct{ Line, Column int }{"a": {9, 9}}
	var ok bool
	p, ok = byName["a"]
	fmt.Println(p, ok)

	waiting := make(chan struct{}, 1)
	waiting <- n
	n, ok = <-waiting
	fmt.Println(n, ok)

	var x any = start
	p, ok = x.(struct{ Line, Column int })
	fmt.Println(p, ok)

	names := map[pos.Pos]string{{9, 9}: "nine", {7, 8}: "origin"}
	start.Line, start.Column = 9, 9
	fmt.Println(names[start], names[lib.Origin()], names[struct{ Line, Column int }{9, 9}])

	if name, found := names[start]; found {
		names[start] = name + "!"
	}

	delete(names, lib.Origin())
	fmt.Println(names)

	switch (pos.Pos{Line: 9, Column: 9}) {
	case lib.Origin():
		fmt.Println("origin")
	case start:
		fmt.Println("start")
	}

	switch start {
	case pos.Pos{Line: 1}, pos.Pos{Line: 9, Column: 9}:
		fmt.Println("pos")
	}

	var take taker = takeBoth
	fmt.Println(take(s, start), take(struct{}{}, lib.Origin()), calls)
}
