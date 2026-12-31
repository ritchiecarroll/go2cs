// A struct that embeds a type defined over a struct with an embedded interface: go2cs-gen wrote the method's pointer form twice,
// for the method that the defined type has and for the interface (CS0121).
package main

import (
	"fmt"

	"PromotedInterfaceDepth/lib"
)

type F lib.Wrap
type G struct{ F }
type H struct{ G }
type P struct{ *F }
type HP struct{ *G }
type FF F
type GF struct{ FF }
type L struct{ lib.Def }
type LO struct{ lib.OverDef }
type T struct{ lib.DefTwo }
type FT lib.HasTwo
type GT struct {
	FT
	n int
}
type over struct{ F }

func (o over) Speak() string { return "over " + o.F.Speak() }

type OO struct{ over }
type Gen[X any] struct {
	F
	x X
}

func both[T lib.Two](x T) (string, int) { return x.Speak(), x.More() }

func definedOver() {
	w := lib.Say{S: "w"}
	f := F{w}
	g := G{f}
	h, p, hp := H{g}, P{&f}, HP{&g}
	gf, l, lo, t := GF{FF{w}}, L{lib.Def{Speaker: w}}, LO{lib.OverDef{Def: lib.Def{Speaker: w}}}, T{lib.DefTwo{Two: w}}
	gt, oo, gen := GT{FT: FT{w}}, OO{over{f}}, Gen[int]{F: f}
	fmt.Println(show(&g), show(&h), show(&p), show(&hp), show(&gf), show(&l), show(&lo), show(&t), show(&gt), show(&oo), show(&gen), show(&f))
	fmt.Println(show(g), show(h), show(p), show(hp), show(gf), show(l), show(lo), show(t), show(gt), show(oo), show(gen), show(f))
	fmt.Println(both(&t))
	fmt.Println(both(gt))
	fmt.Println(all(g), all(h), all(p), all(hp), all(gf), all(l), all(lo), all(t), all(gt), all(oo), all(gen), all(f))
	pg, ph, pl := &g, &h, &lo
	fmt.Println(pg.Speak(), ph.Speak(), pl.Speak(), (*G).Speak(pg), G.Speak(g), (&gt).More())
	var s lib.Speaker = &gen
	fmt.Println(s.Speak(), (&gen).Speak())
}
