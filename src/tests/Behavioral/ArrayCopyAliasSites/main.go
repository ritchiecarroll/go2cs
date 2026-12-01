package main

import "fmt"

// Go copies an array, or a struct holding one, at every value transfer. Each section below
// takes such a copy, writes to the source (or the copy) afterwards, and prints both sides:
// the copy must not see the write.

type A struct {
	Arr [2]int
}

func (a A) First() int { return a.Arr[0] }

func (a A) Show(label string) { fmt.Println(label, a.Arr) }

func (a *A) PtrFirst() int { return a.Arr[0] }

type B struct {
	A
	n int
}

type F interface{ First() int }

type Plain struct{ x int }

func (p Plain) First() int { return p.x }

var kept F
var keptAny any

func take(f F) { kept = f }

func takeAny(x any) { keptAny = x }

type Holder struct{ f F }

type H struct{ a A }

// A named array type with a value method.
type NA [2]int

func (a NA) First() int { return a[0] }

func vm(xs ...[2]int) { xs[0][0] = -1 }

func vs(xs ...A) {
	for i := range xs {
		xs[i].Arr[0] = -1
	}
}

func (h *H) get() F { return h.a }

func assertions() {
	var j any = [2]int{1, 2}
	k := j.([2]int)
	k[1] = 7
	fmt.Println("assert:", j, k)

	k2, ok := j.([2]int)
	k2[0] = 8
	fmt.Println("comma-ok:", j, k2, ok)

	switch v := j.(type) {
	case [2]int:
		v[0] = 9
		fmt.Println("type-switch:", j, v)
	}

	var s any = A{[2]int{1, 2}}
	sa := s.(A)
	sa.Arr[0] = 5
	fmt.Println("assert struct:", s, sa)

	xs := []any{[2]int{1, 2}, A{[2]int{3, 4}}}
	for _, x := range xs {
		switch v := x.(type) {
		case [2]int:
			v[0] = 6
		case A:
			v.Arr[0] = 6
		}
	}
	for _, x := range xs {
		if a, ok := x.([2]int); ok {
			a[1] = 6
		}
	}
	fmt.Println("range []any:", xs)

	m := map[string]any{"a": [2]int{1, 2}}
	ma := m["a"].([2]int)
	ma[0] = 4
	fmt.Println("map value:", m, ma)

	// Near miss: the assertion result is a fresh value nobody else holds.
	fresh := any([2]int{1, 2}).([2]int)
	fresh[0] = 3
	fmt.Println("assert fresh:", fresh)
}

func methodValues() {
	a := A{[2]int{1, 2}}
	f := a.First
	a.Arr[0] = 10
	fmt.Println("method value:", f(), a.First())

	b := B{A{[2]int{1, 2}}, 0}
	g := b.First
	b.Arr[0] = 10
	fmt.Println("promoted method value:", g(), b.First())

	pa := &A{[2]int{1, 2}}
	h := pa.First
	pa.Arr[0] = 10
	fmt.Println("method value through pointer:", h(), pa.First())

	na := NA{1, 2}
	fa := na.First
	na[0] = 9
	fmt.Println("named-array method value:", fa(), na.First())

	// Near miss: a pointer receiver shares the struct, as in Go.
	q := &A{[2]int{1, 2}}
	pf := q.PtrFirst
	q.Arr[0] = 10
	fmt.Println("pointer-receiver method value:", pf())
}

func interfaceConversions() {
	a := A{[2]int{1, 2}}
	var f F = a
	a.Arr[0] = 10
	fmt.Println("iface assign:", f.First(), a.First())

	var f2 F
	f2 = a
	a.Arr[0] = 11
	fmt.Println("iface reassign:", f2.First())

	take(a)
	a.Arr[0] = 12
	fmt.Println("iface argument:", kept.First())

	fs := []F{a}
	a.Arr[0] = 13
	fmt.Println("iface element:", fs[0].First())

	hh := &H{A{[2]int{1, 2}}}
	r := hh.get()
	hh.a.Arr[0] = 14
	fmt.Println("iface return:", r.First())

	ch := make(chan F, 1)
	ch <- a
	a.Arr[0] = 15
	fmt.Println("iface send:", (<-ch).First())

	kept = a
	a.Arr[0] = 17
	fmt.Println("iface package var:", kept.First())

	mf := map[string]F{"k": a}
	a.Arr[0] = 18
	fmt.Println("iface map element:", mf["k"].First())

	hf := Holder{f: a}
	a.Arr[0] = 19
	fmt.Println("iface field:", hf.f.First())

	af := [1]F{a}
	a.Arr[0] = 20
	fmt.Println("iface array element:", af[0].First())

	// Near misses: conversion to any copies, and a struct without an array has nothing to share.
	var x any = a
	a.Arr[0] = 16
	fmt.Println("any assign:", x)

	takeAny(a)
	a.Arr[0] = 21
	fmt.Println("any argument:", keptAny)

	xa := []any{a}
	a.Arr[0] = 22
	fmt.Println("any element:", xa[0])

	// An explicit conversion copies as the implicit one does.
	xe := any(a)
	af2 := F(a)
	a.Arr[0] = 23
	fmt.Println("explicit any:", xe, af2.First())

	na := NA{1, 2}
	nf := F(na)
	ne := any(na)
	na[0] = 7
	fmt.Println("explicit named array:", nf.First(), ne.(NA)[0])

	takeAny(any(a))
	a.Arr[0] = 24
	fmt.Println("explicit any argument:", keptAny)

	p := Plain{1}
	var pf F = p
	p.x = 2
	fmt.Println("iface plain:", pf.First())
}

func variadicArgs() {
	a := [2]int{1, 2}
	vm(a)
	fmt.Println("variadic element:", a)

	s := A{[2]int{1, 2}}
	vs(s, s)
	fmt.Println("variadic struct elements:", s)

	// Near miss: a spread slice is passed as is, so the callee writes reach it, as in Go.
	xs := [][2]int{{1, 2}}
	vm(xs...)
	fmt.Println("variadic spread:", xs)
}

func deferArgs() {
	a := [2]int{1, 2}
	defer fmt.Println("defer array arg:", a)
	s := A{[2]int{1, 2}}
	defer fmt.Println("defer struct arg:", s)
	defer s.Show("defer value receiver:")
	a[0] = 9
	s.Arr[0] = 9
}

// Value methods deferred or spawned on a receiver Go copies at the statement: an identifier under the lambda form
// (a result, a variadic, every go) and a method promoted through a pointer.
type AE struct{ A }

func (a A) Report() int { fmt.Println("defer result receiver:", a.Arr); return 0 }

func (a A) ShowAll(labels ...string) { fmt.Println(labels, a.Arr) }

func (a A) Send(ch chan [2]int) { ch <- a.Arr }

func (a A) SendAll(ch chan [2]int, _ ...int) { ch <- a.Arr }

func deferGoReceivers() {
	s := A{[2]int{1, 2}}
	pv := &AE{A{[2]int{3, 4}}}
	defer s.Report()
	defer s.ShowAll("defer variadic receiver:")
	defer pv.Show("defer promoted through a pointer:")
	ch := make(chan [2]int, 3)
	go s.Send(ch)
	go s.SendAll(ch)
	go pv.Send(ch)
	s.Arr[0] = 9
	pv.Arr[0] = 9
	got := map[[2]int]bool{}
	for range 3 {
		got[<-ch] = true
	}
	fmt.Println("go receivers:", got[[2]int{1, 2}], got[[2]int{3, 4}], len(got))
}

func goArgs() {
	a := [2]int{1, 2}
	done := make(chan [2]int)
	start := make(chan bool)
	go func(v [2]int) {
		<-start
		done <- v
	}(a)
	a[0] = 9
	close(start)
	fmt.Println("go arg:", <-done)
}

// A Tick's String method writes ticks, so fmt runs code that can write the array it formats.
type Tick [1]int

var ticks [2]Tick

func (t Tick) String() string {
	ticks[1][0]++
	return fmt.Sprint("t", t[0])
}

var bumped [2]int

func bump() int {
	bumped[0] = 7
	return 1
}

// A Counter's String method writes its own hits, and a bumpErr's Error method writes errArr: fmt calls
// them before it reads the array formatted after them.
type Counter struct{ hits [2]int }

func (c *Counter) String() string {
	c.hits[0]++
	return "counter"
}

type bumpErr struct{}

var errArr [2]int

func (bumpErr) Error() string {
	errArr[0]++
	return "bump"
}

func fmtArgs() {
	// fmt keeps no argument and nothing writes between: the array goes to fmt as it is.
	a := [2]int{1, 2}
	fmt.Println("fmt exempt:", a)
	s := A{[2]int{1, 2}}
	fmt.Printf("fmt exempt %v %d\n", s, len(a))

	// Refused: a String method fmt calls can write the array, so the argument is a copy.
	ticks = [2]Tick{{1}, {5}}
	fmt.Println("fmt refused method:", ticks)

	// Refused: another operand's method runs first and writes the array.
	c := &Counter{}
	fmt.Println("fmt refused other operand:", c, c.hits)
	var e error = bumpErr{}
	fmt.Println("fmt refused error operand:", e, errArr)

	// Refused: another argument holds a call.
	fmt.Println("fmt refused call:", bumped, bump())
}

// A copy of an instance of a generic struct that holds an array (P6's g27c and g27e): the instance takes the
// generic struct's clone, by a map store and read and as a field of another struct.
type Cell[T any] struct{ V T }

type A2 [2]int

type CellPair struct {
	C Cell[A2]
	D Cell[[2]int]
}

func genericInstances() {
	m := map[string]Cell[[2]int]{}
	x := Cell[[2]int]{[2]int{1, 2}}
	m["k"] = x
	y := m["k"]
	y.V[0] = 9
	fmt.Println("generic instance, map:", x, m["k"], y)

	n := map[string]Cell[A2]{}
	xn := Cell[A2]{A2{3, 4}}
	n["k"] = xn
	yn := n["k"]
	yn.V[1] = 9
	fmt.Println("generic instance, named array:", xn, n["k"], yn)

	p := CellPair{Cell[A2]{A2{5, 6}}, Cell[[2]int]{[2]int{7, 8}}}
	q := p
	q.C.V[0], q.D.V[0] = 0, 0
	fmt.Println("generic instance in a field:", p, q)
}

// A for-clause variable that is an array is a new variable on every iteration (Go 1.22): each closure keeps its
// own, and a write in the body reaches only that iteration's copy and the next one's start.
func forClauseArrays() {
	var fs []func() [2]int
	for a := [2]int{0, 0}; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		a[1] = a[0] * 10
	}
	fmt.Print("for clause, closures:")
	for _, f := range fs {
		fmt.Print(" ", f())
	}
	fmt.Println()
}

func main() {
	assertions()
	methodValues()
	interfaceConversions()
	variadicArgs()
	deferArgs()
	deferGoReceivers()
	goArgs()
	fmtArgs()
	genericInstances()
	forClauseArrays()
}
