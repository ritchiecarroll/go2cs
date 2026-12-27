package main

import (
	"fmt"

	"go2cs/ConstraintStructEmbeddedInterface/lib"
)

// A slice of T that is returned, and a generic type over T, keep T as the Go type, so these calls take a witness
// declared for the pair.
func gather[T lib.Namer](xs []T, x T) []T {
	fmt.Print(x.Name(), " ")
	return append(xs, x)
}

type shelf[T lib.Logger] struct{ xs []T }

func (s *shelf[T]) print() {
	for i, x := range s.xs {
		var into []int
		n, err := x.Move(i, 1, &into)
		fmt.Println(x.Name(), x.Logf("%d;", n), n, err)
		x.Reset()
	}
}

type keyed[A any, T lib.Pair[A]] struct{ xs []T }

func (k *keyed[A, T]) swap(a A) (r []A) {
	for _, x := range k.xs {
		r = append(r, x.Put(a), x.Key())
	}
	return
}

// Namer has the name of the interface it embeds.
type Namer struct{ lib.Namer }

type alias = lib.Logger

type viaAlias struct {
	alias
	n int
}

// Embeds named with a C# keyword.
type (
	in     struct{ lib.Logged }
	out    struct{ lib.Logger }
	is     struct{ in }
	params struct {
		*out
		hid
	}
	hid  struct{ x int }
	lock interface{ Name() string }
)

func held[T lock](x T) string { return x.Name() }

func pairs() {
	it := func(s string) *lib.Log { return &lib.Log{N: s} }
	attempt("gather", func() {
		fmt.Println(len(gather([]*a1{}, &a1{it("a")})), len(gather(nil, &a2{a1{it("b")}, 1})), len(gather(nil, &a3{&a2{a1{it("c")}, 1}, "y"})))
		fmt.Println(len(gather(nil, &a4{lib.Logged{Logger: it("d")}})), len(gather(nil, &a5{&lib.Logged{Logger: it("e")}})), len(gather(nil, &a6{lib.NewHid(it("f"))})))
		fmt.Println(len(gather(nil, &a8{a1{it("g")}, lib.Low{N: 3}})), len(gather(nil, &g2[int]{g1[int]{it("h"), 1}, 2})), len(gather(nil, &nested{own{it("i")}})))
		fmt.Println(len(gather(nil, a1{it("j")})), len(gather(nil, a6{lib.NewHid(it("k"))})), len(gather(nil, g2[int]{g1[int]{it("l"), 1}, 2})))
		fmt.Println(len(gather(nil, &Namer{it("m")})), len(gather(nil, Namer{it("n")})), len(gather(nil, &viaAlias{it("o"), 1})))
	})
	attempt("keywords", func() {
		fmt.Println(len(gather(nil, &is{in{lib.Logged{Logger: it("s")}}})), len(gather(nil, is{in{lib.Logged{Logger: it("t")}}})))
		fmt.Println(len(gather(nil, &params{out: &out{it("u")}})), show(&is{in{lib.Logged{Logger: it("v")}}}), show(&params{out: &out{it("w")}}))
		fmt.Println(held(&is{in{lib.Logged{Logger: it("v")}}}), held(&out{it("w")}), held(it("x")))
		(&shelf[*is]{[]*is{{in{lib.Logged{Logger: it("x")}}}}}).print()
		(&shelf[*params]{[]*params{{out: &out{it("y")}}}}).print()
		logs([]*is{{in{lib.Logged{Logger: it("z")}}}})
		logs([]*params{{out: &out{it("0")}}})
	})
	attempt("lib gather", func() {
		fmt.Println(len(gather(nil, &lib.Logged{Logger: it("p")})), len(gather(nil, lib.Logged{Logger: it("q")})))
		h := lib.NewHid(it("r"))
		fmt.Println(len(gather(nil, &h)), len(gather(nil, h)))
	})
	attempt("shelf", func() {
		(&shelf[*a1]{[]*a1{{it("a")}}}).print()
		(&shelf[*a3]{[]*a3{{&a2{a1{it("c")}, 1}, "y"}}}).print()
		(&shelf[*a5]{[]*a5{{&lib.Logged{Logger: it("e")}}}}).print()
		(&shelf[*g2[string]]{[]*g2[string]{{g1[string]{it("h"), "1"}, "2"}}}).print()
		(&shelf[a2]{[]a2{{a1{it("b")}, 1}}}).print()
		(&shelf[*viaAlias]{[]*viaAlias{{it("o"), 1}}}).print()
		(&shelf[*lib.Logged]{[]*lib.Logged{{Logger: it("p")}}}).print()
	})
	attempt("keyed", func() {
		fmt.Println((&keyed[int, *p1]{[]*p1{{&kv{3}}}}).swap(9), (&keyed[int, *p2[int]]{[]*p2[int]{{&kv{5}}}}).swap(7))
	})
	attempt("nil", func() { gather([]*a1{}, nil) })
	attempt("empty", func() { gather([]*a1{}, &a1{}) })
	attempt("nil hop", func() { gather([]*a3{}, &a3{}) })
}
