package main

import (
	"fmt"

	"example.com/probe/lib"
	"example.com/probe/lib2"
)

type Sealed struct{ lib.Sealed }
type Doc struct{ Sealed }
type Via struct {
	lib.SealBox
	Sealed bool
}
type ViaPtr struct {
	*lib.PtrBox
	Sealed bool
}
type ViaHid struct {
	lib.HidBox
	Sealed bool
}
type Gen struct{ lib.Gen[int] }
type GDoc struct{ Gen }
type Ext struct{ lib.Ext }
type EDoc struct{ Ext }
type Third struct{ lib2.Third }
type TDoc struct{ Third }
type Local interface {
	lib.Sealed
	Loc() int
}
type local struct {
	lib.Seal
}

func (local) Loc() int { return 1 }

type LBox struct{ Local }
type LDoc struct {
	LBox
	Local int
}
type RBox struct{ lib.Sealed }
type Rival struct {
	RBox
	Sealed int
}

func (Rival) sealed() string { return "mine" }

type Rival2 struct {
	RBox
	Sealed int
	mine
}
type mine struct{}

func (mine) sealed() string { return "mine2" }

type Two struct {
	Sealed
	RBox2
}
type RBox2 struct{ lib.Ext }
type Shadow struct {
	Sealed
	lib.Seal
}
type Rec struct {
	*Rec2
	Sealed int
}
type Rec2 struct {
	*Rec
	lib.Sealed
}
type Alias = lib.Sealed
type ABox struct{ Alias }
type ADoc struct {
	ABox
	Alias int
}

func main() {
	seal := lib.Seal{S: "abc"}
	s := Sealed{seal}
	b := lib.SealBox{Sealed: seal}
	pb := lib.PtrBox{SealBox: &b}
	e := lib.E{Seal: seal}
	r := RBox{seal}
	type fl struct {
		RBox
		Sealed int
	}
	vs := []any{Doc{s}, &Doc{s}, Via{b, true}, &Via{b, true}, ViaPtr{&pb, true}, &ViaPtr{&pb, true}, ViaHid{lib.NewHid(seal), true},
		GDoc{Gen{lib.G{V: 3}}}, EDoc{Ext{e}}, &EDoc{Ext{e}}, TDoc{Third{lib2.T{Seal: seal}}}, LDoc{LBox{local{seal}}, 1}, &LDoc{LBox{local{seal}}, 1},
		Rival{r, 1}, &Rival{r, 1}, Rival2{r, 1, mine{}}, Two{s, RBox2{e}}, Shadow{s, seal}, Rec{&Rec2{nil, seal}, 1}, ADoc{ABox{seal}, 1}, fl{r, 1}, &fl{r, 2},
		struct {
			RBox
			Sealed int
		}{r, 3}}
	for i, v := range vs {
		_, l := v.(Local)
		m, ok := v.(interface{ sealed() string })
		n := ""
		if ok {
			n = m.sealed()
		}
		fmt.Println(i, lib.Is(v), "|", lib2.Is(v), "|", l, ok, n)
	}
}
