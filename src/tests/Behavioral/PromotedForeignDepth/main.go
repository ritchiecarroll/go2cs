// Go selects the shallowest occurrence of a promoted method, whichever package's struct holds it and however it is
// reached. Two structs of other packages can both promote it, one of them through a struct of this package: go2cs-gen
// ranked another package's methods only where the struct embeds that package's struct directly, so it called the
// deeper one, with no error.
//
//   - ByValue {lib.Far; WNear} called Far's Decode, five levels down, where Go calls lib.Near's, four down. So did
//     the pointer to it, the other field order, *lib.Far, *WNear, an assertion, a struct of a second package, a
//     generic instantiation, a defined type, a function-local type and an anonymous struct.
//   - DeepLocal {LX; WDirect} called this package's X, three levels down, where Go calls lib.Direct's, two down.
//   - Pointer methods: the direct call was wrong too. One whose body takes the address of a field is forwarded by its
//     pointer form alone, which did not say how deep it is, and any deeper method took the name (BoxOverLocal,
//     BoxOverValue).
//   - A method lib2 promotes from lib was not ranked at all (MidOverLocal).
//   - Two embeds of another package's struct tie for the method, so Go promotes it to that struct from neither; the
//     tie still hides a deeper one. Where one or both of those embeds are unexported, nothing showed it here, and the
//     deeper method was promoted (Tied, TiedOverLocal).
//   - The pointer to another package's struct whose embeds are a third package's, converted here: the adapter took the
//     first embed that has the method, not the one the struct promotes it from (Third).
//
// Each line prints the interface call beside the direct one.
package main

import (
	"fmt"

	"PromotedForeignDepth/lib"
	"PromotedForeignDepth/lib2"
)

type WNear struct{ lib.Near }

type ByValue struct {
	lib.Far
	WNear
}

type OtherOrder struct {
	WNear
	lib.Far
}

type PointerFar struct {
	*lib.Far
	WNear
}

type PointerNear struct {
	lib.Far
	*WNear
}

type SecondPackage struct {
	lib2.Z
	WNear
}

// One embed holds both.
type Outer struct{ ByValue }

type Defined ByValue

type DNear WNear

type OverDefined struct {
	lib.Far
	DNear
}

type GNear[T any] struct {
	lib.Near
	v T
}

type OverGeneric struct {
	lib.Far
	GNear[int]
}

type OverPointerGeneric struct {
	lib.Far
	*GNear[string]
}

type OnlyGeneric struct{ GNear[int] }

type X struct{ s string }

func (X) Decode() string { return "x" }

type L2 struct{ X }
type LX struct{ L2 }
type L4 struct{ LX }
type L5 struct{ L4 }

type WDirect struct{ lib.Direct }

type DeepLocal struct {
	LX
	WDirect
}

// The control: X is the shallower one.
type NearLocal struct {
	lib.Far
	LX
}

type impl struct{}

func (impl) Decode() string { return "iface" }

type WIface struct{ lib.Decoder }
type WWIface struct{ WIface }

// The interface two structs down is the shallower one.
type DeepIface struct {
	lib.Far
	WWIface
}

type WPNear struct{ lib.PNear }

type Pointers struct {
	lib.PFar
	WPNear
}

type PointersThroughPointer struct {
	lib.PFar
	*WPNear
}

type WBNear struct{ lib.BNear }

type Boxes struct {
	lib.BFar
	WBNear
}

type BoxOverLocal struct {
	lib.BNear
	L5
}

type BoxOverValue struct {
	lib.BNear
	lib.Far
}

// The control: X is the shallower one.
type LocalOverBox struct {
	lib.BFar
	LX
}

type MidOverLocal struct {
	lib2.Mid
	LX
}

type WMid struct{ lib2.Mid }

type MidOverFar struct {
	lib.Far
	WMid
}

type MidPOverLocal struct {
	lib2.MidP
	L5
}

// The controls: lib2's is the deeper one.
type LocalOverMid struct {
	lib2.MidFar
	LX
}

type NearOverMid struct {
	lib2.MidFar
	lib.Near
}

// Go promotes Decode to none of these: a tie of another package hides it.
type Tied struct {
	lib.Tie
	WDirect
}
type TiedPointer struct {
	*lib.HiddenTie
	WDirect
}
type WWDirect struct{ WDirect }
type TiedShallower struct {
	lib.Tie
	WWDirect
}
type WTie struct{ lib.HiddenTie }
type TiedBelow struct {
	WTie
	WWDirect
}
type TiedOverLocal struct {
	lib.HiddenTie
	LX
}
type TiedInterfaces struct {
	WDirect
	lib.IfaceTie
}
type TiedDeep struct {
	lib.DeepTie
	WWWDirect
}
type WWWDirect struct{ WWDirect }
type TiedFurther struct {
	lib2.Over
	WWDirect
}
type TiedMixed struct {
	lib2.Mixed
	LX
}

// The controls: the tie is the deeper one, or the struct that has it declares the method.
type OverTie struct {
	lib.DeepTie
	WDirect
}
type DirectOverTie struct {
	lib.Tie
	X
}
type TieDeclared struct {
	lib.TieOver
	WDirect
}

func has(name string, v any) {
	d, ok := v.(lib.Decoder)

	if !ok {
		fmt.Println(name, "is no Decoder")
		return
	}

	fmt.Println(name, d.Decode())
}

func show(name string, d lib.Decoder, direct string) {
	fmt.Println(name, d.Decode(), direct)
}

func main() {
	var v ByValue
	show("ByValue", v, v.Decode())
	show("&ByValue", &v, (&v).Decode())
	fmt.Println("assert", any(v).(lib.Decoder).Decode(), any(&v).(lib.Decoder).Decode())
	f, g := v.Decode, ByValue.Decode
	fmt.Println("method value", f(), "method expression", g(v))

	show("OtherOrder", OtherOrder{}, OtherOrder{}.Decode())
	pf := PointerFar{Far: &lib.Far{}}
	show("PointerFar", pf, pf.Decode())
	show("&PointerFar", &pf, pf.Decode())
	pn := PointerNear{WNear: &WNear{}}
	show("PointerNear", pn, pn.Decode())
	show("&PointerNear", &pn, pn.Decode())
	show("SecondPackage", SecondPackage{}, SecondPackage{}.Decode())
	show("Outer", Outer{}, Outer{}.Decode())
	show("Defined", Defined{}, Defined{}.Decode())
	show("OverDefined", OverDefined{}, OverDefined{}.Decode())
	show("OverGeneric", OverGeneric{}, OverGeneric{}.Decode())
	pg := OverPointerGeneric{GNear: &GNear[string]{}}
	show("OverPointerGeneric", pg, pg.Decode())
	show("OnlyGeneric", OnlyGeneric{}, OnlyGeneric{}.Decode())

	type local struct {
		lib.Far
		WNear
	}
	show("local", local{}, local{}.Decode())
	anon := struct {
		lib.Far
		WNear
	}{}
	show("anonymous", anon, anon.Decode())

	show("DeepLocal", DeepLocal{}, DeepLocal{}.Decode())
	show("NearLocal", NearLocal{}, NearLocal{}.Decode())
	di := DeepIface{WWIface: WWIface{WIface{impl{}}}}
	show("DeepIface", di, di.Decode())
	show("&DeepIface", &di, di.Decode())

	var ps Pointers
	show("&Pointers", &ps, ps.Decode())
	_, isDecoder := any(ps).(lib.Decoder)
	fmt.Println("Pointers by value is a Decoder:", isDecoder)
	pp := PointersThroughPointer{WPNear: &WPNear{}}
	show("PointersThroughPointer", pp, pp.Decode())
	show("&PointersThroughPointer", &pp, pp.Decode())
	var bx Boxes
	show("&Boxes", &bx, bx.Decode())
	var bl BoxOverLocal
	show("&BoxOverLocal", &bl, bl.Decode())
	var bv BoxOverValue
	show("&BoxOverValue", &bv, bv.Decode())
	var lb LocalOverBox
	show("&LocalOverBox", &lb, lb.Decode())

	show("MidOverLocal", MidOverLocal{}, MidOverLocal{}.Decode())
	show("MidOverFar", MidOverFar{}, MidOverFar{}.Decode())
	var mp MidPOverLocal
	show("&MidPOverLocal", &mp, mp.Decode())
	show("LocalOverMid", LocalOverMid{}, LocalOverMid{}.Decode())
	show("NearOverMid", NearOverMid{}, NearOverMid{}.Decode())

	has("Tied", Tied{})
	has("&Tied", &Tied{})
	has("TiedPointer", TiedPointer{})
	has("&TiedPointer", &TiedPointer{})
	has("TiedShallower", TiedShallower{})
	has("&TiedBelow", &TiedBelow{})
	has("TiedOverLocal", TiedOverLocal{})
	has("TiedInterfaces", TiedInterfaces{})
	has("TiedDeep", TiedDeep{})
	has("TiedFurther", TiedFurther{})
	has("&TiedMixed", &TiedMixed{})
	show("OverTie", OverTie{}, OverTie{}.Decode())
	show("DirectOverTie", DirectOverTie{}, DirectOverTie{}.Decode())
	show("TieDeclared", TieDeclared{}, TieDeclared{}.Decode())

	var t lib2.Third
	show("Third", t, t.Decode())
	show("&Third", &t, t.Decode())
	tp := lib2.ThirdPointer{Direct: &lib.Direct{}}
	show("&ThirdPointer", &tp, tp.Decode())
	tf := lib2.ThirdFarPointer{Far: &lib.Far{}}
	show("&ThirdFarPointer", &tf, tf.Decode())
	var tm lib2.ThirdMethod
	show("&ThirdMethod", &tm, tm.Decode())
	var tb lib2.ThirdBox
	show("&ThirdBox", &tb, tb.Decode())
	ti := lib2.ThirdInterface{Decoder: impl{}}
	show("&ThirdInterface", &ti, ti.Decode())
	var th lib2.ThirdHidden
	show("&ThirdHidden", &th, th.Decode())
	var tu lib2.ThirdFurther
	show("&ThirdFurther", &tu, tu.Decode())
	var td lib2.ThirdDefined
	show("&ThirdDefined", &td, td.Decode())
	var tg lib2.ThirdGeneric[int]
	show("&ThirdGeneric", &tg, tg.Decode())

	generics()
	interfaceTies()
	definedTies()
	twoNames()
	recorded()
	twoPointers()
}
