package main

import (
	"fmt"
	"t1/lib"
	"t1/lib2"
)

type X struct{ s string }

func (X) Decode() string { return "X" }

type XP struct{ s string }

func (*XP) Decode() string { return "XP" }

type W struct{ lib.One }
type WW struct{ W }
type LX struct{ X }
type LLX struct{ LX }

type Same struct {
	lib.Tie
	W
}
type Deeper struct {
	lib.Tie
	WW
}
type Same2 struct {
	W
	lib.Tie2
}
type Same3 struct {
	*lib.Tie3
	W
}
type Same4 struct {
	lib.Tie4
	W
}
type Same4D struct {
	lib.Tie4
	D3
}
type D3 struct{ WW }
type D4 struct{ D3 }
type Same4E struct {
	lib.Tie4
	D4
}
type SameI struct {
	lib.TieI
	W
}
type SameF struct {
	lib.TieF
	W
}
type Local struct {
	lib.Tie
	LX
}
type LocalD struct {
	lib.Tie
	LLX
}
type Shallow struct {
	lib.Tie
	X
}
type ShallowF struct {
	lib.Tie
	lib.One
}
type WT struct{ lib.Tie }
type Under struct {
	WT
	W
}
type Under3 struct {
	WT
	D3
}
type HidSame struct {
	lib.Hid
	W
}
type HidDeep struct {
	lib.Hid
	WW
}
type HidLocal struct {
	lib.Hid
	LLX
}
type WS struct{ lib.StrOne }
type Str struct {
	lib.TieS
	WS
}

type NDTie struct {
	lib.DTie
	W
}
type NOwn struct {
	lib.Own
	W
}
type NII struct {
	lib.II
	W
}
type NIIOwn struct {
	lib.IIOwn
	W
}
type NG struct {
	lib.GTie[int]
	W
}
type NOver struct {
	lib2.Over
	WW
}
type NMix struct {
	lib2.Mix
	W
}
type NMixL struct {
	lib2.Mix
	LX
}
type NMixP struct {
	*lib2.Mix
	WW
}
type NFarHid struct {
	lib.Far
	WHid
}
type WHid struct{ W2Hid }
type W2Hid struct{ lib.Hid }
type NOneHid struct {
	lib.One
	lib.Hid
}

func has(n string, v any) {
	d, ok := v.(lib.Decoder)
	s := ""
	if ok {
		func() {
			defer func() {
				if recover() != nil {
					s = "nil"
				}
			}()
			s = d.Decode()
		}()
	}
	fmt.Println(n, ok, s)
}

func main() {
	has("Tie", lib.Tie{})
	has("Same", Same{})
	has("&Same", &Same{})
	has("Deeper", Deeper{})
	has("&Deeper", &Deeper{})
	has("Same2", Same2{})
	has("Same3", Same3{})
	has("&Same3", &Same3{})
	has("Same4", Same4{})
	has("Same4D", Same4D{})
	has("&Same4E", &Same4E{})
	has("SameI", SameI{})
	has("SameF", SameF{})
	has("Local", Local{})
	has("LocalD", LocalD{})
	has("Shallow", Shallow{})
	has("ShallowF", ShallowF{})
	has("Under", Under{})
	has("Under3", Under3{})
	has("HidSame", HidSame{Hid: lib.NewHid()})
	has("HidDeep", HidDeep{Hid: lib.NewHid()})
	has("HidLocal", HidLocal{Hid: lib.NewHid()})
	has("NDTie", NDTie{})
	has("NOwn", NOwn{})
	has("NII", NII{})
	has("&NII", &NII{})
	has("NIIOwn", NIIOwn{})
	has("NG", NG{})
	has("NOver", NOver{})
	has("NMix", NMix{})
	has("NMixL", NMixL{})
	has("&NMixP", &NMixP{Mix: &lib2.Mix{}})
	has("NFarHid", NFarHid{})
	has("NOneHid", NOneHid{Hid: lib.NewHid()})
	fmt.Println(Str{})
	fmt.Printf("%v %+v\n", &Str{}, Str{})
}
