package main

import (
	"fmt"

	"SealedInterfaceThroughEmbed/lib"
	"SealedInterfaceThroughEmbed/mid"
)

// Each has a seal of its own, this package's, beside lib's, which comes from an interface below a struct of lib's no other
// package can name.
type ownHidden struct{ lib.HiddenBox }
type ownHiddenPointer struct{ *lib.HiddenBox }
type ownGeneric[T any] struct{ lib.GenericBox[T] }
type ownField struct{ lib.FieldBox }
type ownUnnamed struct{ lib.UnnamedBox }
type ownBelow struct{ ownHidden }

// The struct is mid's, and the interface lib's.
type ownMid struct{ mid.SealedBox }

func (ownHidden) seal() string         { return "own hidden" }
func (*ownHiddenPointer) seal() string { return "own hidden pointer" }
func (ownGeneric[T]) seal() string     { return "own generic" }
func (ownField) seal() string          { return "own field" }
func (ownUnnamed) seal() string        { return "own unnamed" }
func (ownMid) seal() string            { return "own mid" }

type sealer interface{ seal() string }

func besideHidden(v lib.V) {
	box := lib.NewHiddenBox(v)
	hidden := ownHidden{box}
	pointer := &ownHiddenPointer{&box}
	generic := ownGeneric[int]{lib.NewGenericBox(v, 1)}
	field := ownField{lib.NewFieldBox(v)}
	unnamed := ownUnnamed{lib.NewUnnamedBox(v)}
	below := ownBelow{hidden}
	third := ownMid{mid.NewSealedBox(v)}

	show("ownHidden", hidden)
	show("*ownHidden", &hidden)
	show("ownHiddenPointer", *pointer)
	show("*ownHiddenPointer", pointer)
	show("ownGeneric", generic)
	show("*ownGeneric", &generic)
	show("ownField", field)
	show("ownUnnamed", unnamed)
	show("*ownUnnamed", &unnamed)
	show("ownBelow", below)
	show("ownMid", third)
	show("*ownMid", &third)

	for _, sealed := range []lib.Sealed{hidden, &hidden, *pointer, pointer, generic, &generic, field, &field, unnamed, &unnamed, below, third, &third} {
		own, ok := sealed.(sealer)

		if !ok {
			fmt.Println(lib.IsSealed(sealed), "| none")
			continue
		}

		fmt.Println(lib.IsSealed(sealed), "|", own.seal())
	}

	fmt.Println(use(hidden), use(&hidden), use(generic), use(field), use(unnamed))
}
