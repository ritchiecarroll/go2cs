// ForeignGenericEmbedField guards field promotion through a struct that embeds a
// GENERIC struct instantiation declared in ANOTHER package (FOUND 4).
//
// go2cs-gen reads a cross-package embed's fields from metadata. A generic
// instantiation has no metadata name of its source spelling (`Box<nint>`; the
// definition is "Box`1"), so the lookup missed and the embed promoted nothing:
//
//  1. alone: no other N anywhere, so `a.N` was CS1061 (loud).
//  2. outer / outerP: a same-package `mid` holds N one level deeper. Go selects the
//     SHALLOWER Box.N; the generator, blind to Box's fields, promoted `mid.N` instead,
//     which compiles and reads and writes the wrong field (silent).
//
// V checks the type-parameter rewrite: Box's field is written over `T` and must
// arrive in the embedding struct as the instantiation's argument.
package main

import (
	"fmt"

	"ForeignGenericEmbedField/boxlib"
)

type deep struct{ N int }

type mid struct{ deep }

// outer embeds the foreign generic struct by value beside a deeper local field N.
type outer struct {
	boxlib.Box[int]
	mid
}

// outerP embeds the same foreign generic struct by pointer.
type outerP struct {
	*boxlib.Box[string]
	mid
}

// alone has no deeper N: a.N must still promote from the generic embed.
type alone struct {
	boxlib.Box[float64]
}

func main() {
	o := outer{Box: boxlib.Box[int]{V: 7, N: 1}}
	o.N = 5
	o.V += 2
	fmt.Println("value:", o.N, o.Box.N, o.mid.deep.N, o.V)

	p := outerP{Box: &boxlib.Box[string]{V: "go", N: 2}}
	p.N++
	p.V += "2cs"
	fmt.Println("pointer:", p.N, p.Box.N, p.mid.deep.N, p.V)

	a := alone{}
	a.N = 9
	a.V = 1.5
	fmt.Println("alone:", a.N, a.Box.N, a.V)
}
