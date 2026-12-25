// Review probe: pointers to generic structs with a seal of their own beside another package's, and no conversion to the interface in this package.
package main

import (
	"fmt"

	"go2cs/P3U7/hub"
	"go2cs/P3U7/lib"
)

type own struct{ lib.Sealed }

func (own) seal() string { return "own" }

type genOver[T any] struct{ own }

type genPtr[T any] struct {
	*own
	item T
}

type genDual[T any] struct {
	lib.Sealed
	hub.Sealer
	item T
}

type genTwo[K comparable, T any] struct {
	own
	items map[K]T
}

type outer[T any] struct{ genOver[T] }

type pair[A, B any] struct {
	a A
	b B
}

func mk[T any](o own) any { return &genOver[T]{o} }

func mkTwo[K comparable, T any](o own) any { return &genTwo[K, T]{own: o} }

func main() {
	v := lib.V{Name: "v"}
	t := hub.Thing{Name: "t"}
	o := own{v}
	fmt.Println("01 genOver pointer:", lib.Ask(&genOver[int]{o}), lib.Ask(&genOver[int]{o}), lib.Ask(&genOver[string]{o}))
	fmt.Println("02 genOver value:", lib.Ask(genOver[int]{o}), lib.Ask(genOver[own]{o}))
	fmt.Println("03 genPtr pointer:", lib.Ask(&genPtr[int]{&o, 2}), lib.Ask(&genPtr[[]string]{&o, nil}))
	fmt.Println("04 genDual pointer:", lib.Ask(&genDual[int]{v, t, 3}), hub.Ask(&genDual[int]{v, t, 3}))
	fmt.Println("05 genTwo pointer:", lib.Ask(&genTwo[string, int]{own: o}), lib.Ask(&genTwo[int, pair[int, string]]{own: o}))
	fmt.Println("06 outer pointer:", lib.Ask(&outer[int]{genOver[int]{o}}), lib.Ask(outer[int]{genOver[int]{o}}))
	fmt.Println("07 made in a generic function:", lib.Ask(mk[float64](o)), lib.Ask(mk[pair[own, *own]](o)), lib.Ask(mkTwo[uint8, []own](o)))
	fmt.Println("08 genOver of genOver:", lib.Ask(&genOver[genOver[int]]{o}), lib.Ask(&genOver[*genOver[int]]{o}))
	p := &genOver[int]{o}
	var a any = p
	s, ok := a.(lib.Sealed)
	fmt.Println("09 asserted here:", ok, ok && lib.Seal(s) == "lib v/dec v", ok && s.(*genOver[int]) == p)
	c := &lib.Counter{}
	q := &genOver[bool]{own{c}}
	fmt.Println("10 counter behind:", lib.Ask(q), lib.Ask(q), c.N)
}
