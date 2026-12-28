package main

import (
	"fmt"

	"UnexportedNameIdentity/lib"
	"UnexportedNameIdentity/mid"
)

// Interfaces with two methods named seal, each from an interface it embeds: lib's and one of this package's. The converted
// interface declared both (CS0111).

type sealedHere interface {
	lib.Sealed
	sealer
}
type sealerToo interface {
	seal() string
	other() int
}
type severalTimes interface {
	sealer
	sealerToo
	lib.Sealed
	lib.Only
}
type threeSeals interface {
	mid.Sealing
	sealer
}
type oneMore interface {
	sealedHere
	extra() int
}
type genericSealed[T any] interface {
	lib.Sealed
	sealer
	get() T
}

type all struct{ lib.V }

func (all) seal() string { return "here" }
func (all) other() int   { return 1 }
func (all) extra() int   { return 2 }
func (all) get() float64 { return 3.5 }

type byPointer struct {
	*lib.Counter
	calls int
}

func (b *byPointer) seal() string { b.calls++; return "here by pointer" }

type overThree struct{ mid.Own }

func (overThree) seal() string { return "here over mid" }

type holdsBoth struct{ sealedHere }

func callBoth(b sealedHere) string              { return b.seal() + ", " + lib.Seal(b) }
func callGeneric[T sealedHere](b T) string      { return b.seal() + ", " + b.Dec() }
func callFunc(f func() string) string           { return f() }
func callExpr(f func(sealedHere) string) string { return f(all{lib.V{Name: "expr"}}) }

func twoMethods() {
	a := all{lib.V{Name: "a"}}
	var both sealedHere = a
	fmt.Println(both.seal(), lib.Seal(both), callBoth(&a), callGeneric(both), callGeneric(a), callFunc(both.seal), callExpr(sealedHere.seal))

	var several severalTimes = a
	fmt.Println(several.seal(), several.other(), lib.Seal(several), lib.SealOnly(several))

	p := &byPointer{Counter: &lib.Counter{}}
	both = p
	fmt.Println(callBoth(both), p.calls, p.N)

	var three threeSeals = overThree{mid.Own{Sealed: a}}
	fmt.Println(three.seal(), lib.Seal(three), mid.Seal(three), sealer(three).seal())

	var more oneMore = a
	fmt.Println(more.seal(), more.extra(), lib.Seal(more))
	both = holdsBoth{more}
	fmt.Println(callBoth(both))

	var generic genericSealed[float64] = a
	fmt.Println(generic.seal(), generic.get(), lib.Seal(generic))

	// Asserted: a type with one of the two does not have the interface.
	for _, value := range []any{a, &a, p, *p, three, holdsBoth{a}, lib.V{}, plain{a}, value{}, own{a}, beside{Sealed: a}} {
		b, isBoth := value.(sealedHere)
		_, isThree := value.(threeSeals)
		fmt.Print(isBoth, isThree)
		if isBoth {
			fmt.Print(" ", callBoth(b))
		}
		fmt.Printf(" %T\n", value)
	}
}
