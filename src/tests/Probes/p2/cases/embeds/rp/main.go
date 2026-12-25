package main

import (
	"fmt"

	"example.com/probe/lib"
	"example.com/probe/lib2"
)

type T2 struct{ lib.Over2 }

func (T2) m() string { return "main" }

type TW struct{ lib.OverW }

func (TW) m() string { return "main" }

type TB struct{ lib.Both }

func (TB) m() string { return "main" }

type TO struct{ lib.Own }

func (TO) m() string { return "main" }

type TT struct{ lib.Two }

func (TT) m() string { return "main" }

type TD struct{ lib.Defined }

func (TD) m() string { return "main" }

type DT lib.Outer

func (DT) m() string { return "main" }

type A = lib.Outer
type TA struct{ A }

func (TA) m() string { return "main" }

type mid struct{ lib.Outer }
type TM struct{ mid }

func (TM) m() string { return "main" }

type named struct{ lib.V }
type TX struct {
	lib.Outer
	x named
}

func (TX) m() string { return "main" }

type mine interface{ m() string }

func show(n string, vs ...any) {
	fmt.Print(n)
	for _, v := range vs {
		mm := "-"
		if x, ok := v.(mine); ok {
			mm = x.m()
		}
		fmt.Print(" | ", lib.Is(v), ", ", lib2.Is(v), ", ", lib.Wide(v), ", ", mm)
	}
	fmt.Println()
}

func main() {
	o := lib.NewOuter()
	show("T2", T2{lib.NewOver2()}, &T2{lib.NewOver2()})
	show("TW", TW{lib.NewOverW()}, &TW{lib.NewOverW()})
	show("TO", TO{lib.NewOwn()}, &TO{lib.NewOwn()})
	show("TT", TT{lib.NewTwo()}, &TT{lib.NewTwo()})
	show("TD", TD{lib.NewDefined()}, &TD{lib.NewDefined()})
	show("DT", DT(o))
	show("TA", TA{o}, &TA{o})
	show("TM", TM{mid{o}}, &TM{mid{o}})
	show("TX", TX{Outer: o}, &TX{Outer: o})
	show("TB", TB{lib.NewBoth()}, &TB{lib.NewBoth()})
	fmt.Println(lib.Call(TW{lib.NewOverW()}), lib.Call(TT{lib.NewTwo()}), lib.Call(&TT{lib.NewTwo()}), lib.Call(TA{o}), lib.Call(TM{mid{o}}), lib.Call(TX{Outer: o}))
}
