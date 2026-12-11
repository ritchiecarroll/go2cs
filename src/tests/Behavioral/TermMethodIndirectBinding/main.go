package main

import (
	"TermMethodIndirectBinding/lib"
	"fmt"
	"strings"
)

// A constraint with a type term AND a method lifts to a generic C# interface over its implementer
// (`numStringer<ΔT>`), so every type argument needs a GoImplement record for go2cs-gen to implement it.
// The record used to be written only where T was bound from a direct T argument (one(kInt(10))); each
// route below binds T another way, one named type per route, so a missing record names its route. mInt and
// qInt are each bound directly and indirectly, and take one record; rInt meets a library's constraint, and
// lib.Mark is the library's own type bound to it only here (lib.Tally the same, to an unexported constraint).
type numStringer interface {
	~int
	String() string
}

func sumAndJoin[T numStringer](xs []T) string {
	parts := []string{}
	var sum T
	for _, x := range xs {
		parts = append(parts, x.String())
		sum += x
	}
	return strings.Join(parts, ",") + "=" + sum.String()
}

func one[T numStringer](x T) string { return x.String() }

func arr[T numStringer](xs [2]T) string       { return xs[0].String() + xs[1].String() }
func mp[T numStringer](m map[string]T) string { return m["k"].String() }
func ptr[T numStringer](p *T) string          { return (*p).String() }
func ch[T numStringer](c chan T) string       { return (<-c).String() }
func fn[T numStringer](f func() T) string     { return f().String() }
func ret[T numStringer]() T                   { var z T; return z + 7 }

func sink[T numStringer](f func(T) string) string { return f(5) }

// The inline spelling lifts to its own generic interface and takes the implementer the same way.
func inlineSum[T interface {
	~int
	String() string
}](xs []T) string {
	var sum T
	for _, x := range xs {
		sum += x
	}
	return sum.String()
}

// A generic caller forwards its own T: the inner instance's argument is a type parameter, and the
// record comes from the outer instance.
func outer[T numStringer](xs []T) string { return "<" + sumAndJoin(xs) + ">" }

type holder[T numStringer] struct{ v T }

func fld[T numStringer](h holder[T]) string { return h.v.String() }

type Box[T numStringer] struct{ v T }

func (b Box[T]) Show() string { return b.v.String() }

type aInt int

func (g aInt) String() string { return fmt.Sprintf("a%d", int(g)) }

type bInt int

func (g bInt) String() string { return fmt.Sprintf("b%d", int(g)) }

type cInt int

func (g cInt) String() string { return fmt.Sprintf("c%d", int(g)) }

type dInt int

func (g dInt) String() string { return fmt.Sprintf("d%d", int(g)) }

type eInt int

func (g eInt) String() string { return fmt.Sprintf("e%d", int(g)) }

type fInt int

func (g fInt) String() string { return fmt.Sprintf("f%d", int(g)) }

type gInt int

func (g gInt) String() string { return fmt.Sprintf("g%d", int(g)) }

type hInt int

func (g hInt) String() string { return fmt.Sprintf("h%d", int(g)) }

type iInt int

func (g iInt) String() string { return fmt.Sprintf("i%d", int(g)) }

type jInt int

func (g jInt) String() string { return fmt.Sprintf("j%d", int(g)) }

type kInt int

func (g kInt) String() string { return fmt.Sprintf("k%d", int(g)) }

type lInt int

func (g lInt) String() string { return fmt.Sprintf("l%d", int(g)) }

type mInt int

func (g mInt) String() string { return fmt.Sprintf("m%d", int(g)) }

type nInt int

func (g nInt) String() string { return fmt.Sprintf("n%d", int(g)) }

type oInt int

func (g oInt) String() string { return fmt.Sprintf("o%d", int(g)) }

type pInt int

func (g pInt) String() string { return fmt.Sprintf("p%d", int(g)) }

type qInt int

func (g qInt) String() string { return fmt.Sprintf("q%d", int(g)) }

type rInt int

func (g rInt) String() string { return fmt.Sprintf("r%d", int(g)) }

func main() {
	fmt.Println("slice", sumAndJoin([]aInt{1, 2}))
	fmt.Println("array", arr([2]bInt{1, 2}))
	fmt.Println("map", mp(map[string]cInt{"k": 3}))
	d := dInt(4)
	fmt.Println("ptr", ptr(&d))
	c := make(chan eInt, 1)
	c <- 5
	fmt.Println("chan", ch(c))
	fmt.Println("func", fn(func() fInt { return 6 }))
	fmt.Println("ret", ret[gInt]().String())
	fmt.Println("field", fld(holder[hInt]{v: 8}))
	fmt.Println("explicit", sumAndJoin[iInt]([]iInt{1, 2}))
	fmt.Println("type", Box[jInt]{v: 9}.Show())
	fmt.Println("direct", one(kInt(10)))
	calls := []func() string{func() string { return sumAndJoin([]lInt{1, 3}) }}
	fmt.Println("funclit", calls[0]())
	fmt.Println("both", one(mInt(1)), sumAndJoin([]mInt{2, 3}))
	fmt.Println("param", sink(func(x nInt) string { return x.String() + "!" }))
	fmt.Println("inline", inlineSum([]oInt{2, 4}))
	fmt.Println("forward", outer([]pInt{1, 1}))
	fmt.Println("forward2", outer([]qInt{3}), one(qInt(4)))
	fmt.Println("import", lib.Join([]rInt{1, 2}))
	fmt.Println("lib type", lib.Join([]lib.Mark{3, 4}))
	fmt.Println("lib unexported", lib.Total([]lib.Tally{5, 6}))
}
