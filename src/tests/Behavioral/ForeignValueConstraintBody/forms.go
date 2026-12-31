package main

import (
	"fmt"
	"net/netip"
	"time"

	"ForeignValueConstraintBody/lib"
)

type ref struct{ s string }

func (r *ref) String() string { return r.s }

// The types below have the method from an interface that a struct embeds.

type holds struct{ fmt.Stringer }

type inner struct{ holds }

type behind struct{ *holds }

type far struct{ lib.Named }

func through[T lib.Keyed](a T) string { return lib.Expr(a) + fmt.Sprint(lib.Has([]T{a}, a)) }

func forms() {
	fmt.Println(lib.Each(func(d time.Duration) { fmt.Println(d + 1) }, time.Second))
	fmt.Println(lib.Has([]time.Duration{1, 2}, 2), lib.At([]time.Duration{1, 2}, 2), lib.Has([]netip.Addr{{}}, netip.Addr{}))
	fmt.Println(lib.Expr(time.Second), lib.Is(time.Second, time.Duration(3)), lib.Is(time.Second, 3))
	fmt.Println(lib.Blank(time.Second), lib.Blank(time.Duration(0)), lib.Blank(time.Time{}))
	fmt.Println(lib.Outer(time.Minute), lib.Outer(own(4)), lib.Outer(&ref{"q"}), lib.Outer(label(func() string { return "g" })))
	fmt.Println(lib.Each(func(r *ref) { r.s += "!" }, &ref{"p"}), lib.Has([]*ref{{"a"}}, &ref{"a"}))
	fmt.Println(lib.Names(func(i int) time.Duration { return time.Duration(i) * time.Minute }, 3))
	fmt.Println(lib.Apply(time.Second, func(d *time.Duration) string { *d *= 2; return "/" }))
	fmt.Println(through(time.Second), through(own(2)), through(&ref{"z"}))

	// The type argument is an interface.
	var a, b, none fmt.Stringer = time.Second, own(1), nil
	f := fmt.Stringer(label(func() string { return "f" }))
	fmt.Println(lib.Same(a, a), lib.Same(a, b), lib.Same(f, f), lib.Same(none, a), lib.Same(a, none), lib.Same(none, none))
	fmt.Println(lib.Has([]fmt.Stringer{own(1), time.Second}, a), lib.Expr(a), lib.Is(a, own(1)), lib.Blank(a), lib.Box[fmt.Stringer]{V: a}.Is(b))
	fmt.Println(lib.Same[interface{ String() string }](a, b), lib.Names(func(int) fmt.Stringer { return a }, 2))
	fmt.Println(lib.Apply(b, func(s *fmt.Stringer) string { *s = a; return "|" }))

	h := holds{a}
	fmt.Println(lib.Same(h, h), lib.Same(h, holds{b}), lib.Outer(h), lib.Outer(&h), lib.Has([]holds{{b}, h}, h))
	fmt.Println(lib.Outer(inner{h}), lib.Outer(behind{&h}), lib.Outer(far{lib.Named{Stringer: b}}), lib.Outer(&lib.Named{Stringer: a}))
}
