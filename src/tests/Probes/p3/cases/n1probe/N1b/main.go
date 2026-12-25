package main

import (
	"fmt"

	"go2cs/P3N1b/lib"
)

// Each shape names its own unexported type, so no shape is served by another's walk.
type ta struct{ n string } // nested instantiation
type tb struct{ n string } // slice argument
type tc struct{ n string } // map argument
type td struct{ n string } // func argument
type te int                // func result
type tf struct{ n string } // channel argument
type tg int                // array argument
type th struct{ n string } // own exported generic
type ti int                // second argument of another package's generic
type tj struct{ n string } // defined slice of an instantiation
type tk int                // defined map of an instantiation
type tl struct{ n string } // defined type over an instantiation
type tm struct{ n string } // defined func type
type tn struct{ n string } // exported var, map of instantiations
type to struct{ n string } // pointer embed
type tp struct{ n string } // field of a generic exported struct
type tq struct{ n string } // alias of an instantiation
type tr struct{ n string } // exported field of an unexported struct that an exported field names
type ts struct{ n string } // exported interface method
type tu struct{ n string } // pointer to an instantiation
type tv struct{ n string } // key of a map field

// meta is reached only through an exported field of a type the walk makes public.
type meta struct{ m string }
type tw struct{ Meta meta }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type Fields struct {
	A lib.Box[lib.Box[*ta]]
	B lib.Box[[]tb]
	C lib.Box[map[string]*tc]
	D lib.Box[func(td) te]
	F lib.Box[chan tf]
	G lib.Box[[2]tg]
	H Pair[string, *th]
	I lib.Two[string, ti]
	U *lib.Box[tu]
	V map[tv]lib.Box[int]
	W lib.Box[tw]
}

type Slice []lib.Box[*tj]

type Map map[string]lib.Box[tk]

type Defined lib.Box[*tl]

type Func func(lib.Box[*tm]) int

var Table = map[string]lib.Box[*tn]{}

type PtrEmbed struct{ *lib.Box[*to] }

type Gen[T any] struct {
	Own lib.Box[T]
	Fix lib.Box[*tp]
}

type QBox = lib.Box[*tq]

type Aliased struct{ Q QBox }

type inner struct{ R lib.Box[*tr] }

type Holds struct{ In inner }

type Source interface{ Next() lib.Box[*ts] }

type src struct{}

func (src) Next() lib.Box[*ts] { return lib.Box[*ts]{Tag: "src"} }

func main() {
	var f Fields
	var in lib.Box[*ta]
	in.Put(&ta{"a"})
	f.A.Put(in)
	f.B.Put([]tb{{"b"}})
	f.C.Put(map[string]*tc{"c": {"c"}})
	f.D.Put(func(d td) te { return te(len(d.n)) })
	ch := make(chan tf, 1)
	ch <- tf{"f"}
	f.F.Put(ch)
	f.G.Put([2]tg{1, 2})
	fmt.Println(f.A.At(0).At(0).n, f.B.At(0)[0].n, f.C.At(0)["c"].n, f.D.At(0)(td{"dd"}), (<-f.F.At(0)).n, f.G.At(0)[1])

	f.H = Pair[string, *th]{Key: "h", Val: &th{"h"}}
	f.I = lib.Two[string, ti]{Key: "i", Val: 9}
	f.U = &lib.Box[tu]{}
	f.U.Put(tu{"u"})
	f.V = map[tv]lib.Box[int]{{"v"}: {Tag: "v"}}
	f.W.Put(tw{Meta: meta{"w"}})
	fmt.Println(f.H.Val.n, f.I.Val, f.U.At(0).n, f.V[tv{"v"}].Tag, f.W.At(0).Meta.m)

	s := Slice{{Tag: "j"}}
	s[0].Put(&tj{"j"})
	m := Map{"k": {Tag: "k"}}
	var d Defined
	d = Defined(lib.Box[*tl]{Tag: "l"})
	var fn Func = func(b lib.Box[*tm]) int { return b.Len() }
	Table["n"] = lib.Box[*tn]{Tag: "n"}
	fmt.Println(s[0].At(0).n, m["k"].Tag, lib.Box[*tl](d).Tag, fn(lib.Box[*tm]{}), Table["n"].Tag)

	pe := PtrEmbed{&lib.Box[*to]{}}
	pe.Put(&to{"o"})
	g := Gen[int]{}
	g.Own.Put(1)
	g.Fix.Put(&tp{"p"})
	var al Aliased
	al.Q.Put(&tq{"q"})
	var h Holds
	h.In.R.Put(&tr{"r"})
	var so Source = src{}
	fmt.Println(pe.Len(), pe.At(0).n, g.Own.Len(), g.Fix.At(0).n, al.Q.At(0).n, h.In.R.At(0).n, so.Next().Tag)
}
