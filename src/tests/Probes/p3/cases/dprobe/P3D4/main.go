// Review probe: variadic methods a type gets from an embedded interface, in the forms the row leaves out.
package main

import (
	"errors"
	"fmt"
	"testing"

	"go2cs/P3D4/lib"
)

type ints []int

type Mut interface {
	Zero(xs ...int)
	Tail(sep string, n int, xs ...ints) (string, int)
}

type mut struct{}

func (mut) Zero(xs ...int) {
	if len(xs) > 0 {
		xs[0] = 0
	}
}
func (mut) Tail(sep string, n int, xs ...ints) (string, int) { return fmt.Sprint(sep, n, xs), len(xs) }

type holder struct {
	Mut
	lib.Wide
}

type own struct{ holder }

func (own) Zero(xs ...int) { fmt.Println("  own Zero", len(xs)) }

type deepP struct{ *own }

type store[T any] struct{ items []T }

func (s *store[T]) Put(items ...T) []T { s.items = append(s.items, items...); return s.items }
func (s *store[T]) Zero(items ...*T) {
	var zero T
	for _, item := range items {
		*item = zero
	}
}

type wrap[T any] struct {
	lib.Gen[T]
	note string
}

type twoGen struct {
	lib.Gen[string]
	Mut
}

type helper struct {
	testing.TB
	name string
}

func (h helper) note(n int) {
	h.Helper()
	h.Logf("note %d of %s", n, h.name)
	h.Log()
	h.Log("a", n)
	h.Errorf("plain")
	h.Fatal([]any{"x", 1}...)
}

type wider struct {
	lib.Wider
	extra int
}

func main() {
	h := holder{mut{}, lib.Impl{Prefix: "p"}}
	s := []int{5, 6}
	h.Zero(s...)
	h.Zero(7, 8)
	h.Zero()
	h.Zero(nil...)
	h.Zero(ints{9}...)
	fmt.Println("01", s)
	fmt.Println(h.Tail("-", 1))
	fmt.Println(h.Tail("-", 2, ints{1}, nil, ints{2, 3}))
	fmt.Println(h.Tail("-", 3, []ints{{4}}...))
	e1, e2 := errors.New("e1"), errors.New("e2")
	fmt.Println("02", h.Errs(e1), h.Errs(e1, e2, nil), h.Errs(nil, []error{e2}...))
	fmt.Println("03", h.Funcs(), h.Funcs(func() int { return 2 }, func() int { return 3 }), h.Lists(s, nil, []int{1}), h.Lists([][]int{s, s}...))
	n, in := h.Emit("in")
	n2, _ := h.Emit("in", "a", "b")
	fmt.Println("04", n, in, n2, lib.Hidden(h), lib.Hidden(&h))

	o := own{h}
	o.Zero(1, 2)
	o.holder.Zero(s...)
	d := deepP{&o}
	d.Zero()
	fmt.Println("05", d.Funcs(func() int { return 4 }), len(d.Errs(e1, e2)))
	fmt.Println(d.Tail("+", 4, ints{7}))

	// method values and method expressions
	zero, tail, errs := h.Zero, d.Tail, (&h).Errs
	zero(s[1:]...)
	fmt.Println("06", s, len(errs(e1, e2)))
	fmt.Println(tail("=", 5))
	fmt.Println(holder.Tail(h, "x", 6, ints{1}))
	fmt.Println("07", (*holder).Lists(&h, s), Mut.Tail != nil, len(lib.Wide.Errs(h, e1)))
	defer h.Zero(s...)
	defer func() { fmt.Println("08 deferred", s) }()

	// a generic interface
	w := wrap[string]{&store[string]{}, "w"}
	fmt.Println("09", w.Put("a"), w.Put(), w.Put([]string{"b", "c"}...))
	a, b := "x", "y"
	w.Zero(&a)
	w.Zero()
	w.Zero([]*string{&b}...)
	wi := &wrap[int]{Gen: &store[int]{}}
	fmt.Println("10", a == "", b == "", wi.Put(1, 2), wi.Put([]int{3}...))
	t := twoGen{&store[string]{}, mut{}}
	t.Mut.Zero(1)
	fmt.Println("11", t.Put("t"), t.Gen.Put("u"))

	// two levels in another package, and the interface values
	x := wider{lib.Wider{Wide: lib.Impl{Prefix: "w"}}, 1}
	x.Logf("%d %d", 1, 2)
	x.Logf("none")
	px := &x
	fmt.Println("12", len(px.Errs(e1, e2)), px.Funcs(), px.Lists(s))
	var logger lib.Logger = x
	var wide lib.Wide = px
	var m Mut = d
	logger.Logf("%v", []any{1}...)
	m.Zero(1, 2, 3)
	fmt.Println("13", len(wide.Errs(nil)), lib.Hidden(wide), lib.Hidden(x))
	fmt.Println("14", helper{name: "h"}.name, helper{}.TB == nil)
}
