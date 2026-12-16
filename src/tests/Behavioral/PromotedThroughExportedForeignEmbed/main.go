// An EXPORTED struct of another package whose methods are promoted from fields that package does not export
// (P3's SF1 close-check NOTE1). `type Outer struct{ lib.Handle }` with `Handle struct{ holder }` and
// `holder struct{ decoderI }`: Go promotes Decode and N to Outer through the hidden fields. The converter named
// lib's unexported decoderI in Outer's [GoImplement] record (CS0122), and a call walked into the hidden holder.
// Every reach now stops at Handle, whose own members go2cs-gen writes in lib.
package main

import (
	"fmt"
	"net/netip"

	"PromotedThroughExportedForeignEmbed/lib"
)

type Outer struct{ lib.Handle }

type PtrOuter struct{ *lib.Handle }

type BoxOuter struct{ lib.Box }

type H struct{ lib.Hidden }

type PtrH struct{ *lib.Hidden }

// Wrap reaches Handle one local level deeper; Both embeds two foreign structs, each over hidden fields.
type Wrap struct{ Outer }

type Both struct {
	lib.Handle
	lib.Hidden
}

// X's Decode sits at depth 2 in Shallow; Handle's, behind lib's hidden fields, at 3, so Go calls X's. A local method
// two or more levels below Handle cannot be ranked against the hidden depth and is refused (GenTests
// ForeignHiddenDepthRankTests). W2 reaches Handle through PtrOuter's pointer embed.
type X struct{}

func (X) Decode() string { return "X.Decode" }

type L struct{ X }

type Shallow struct {
	lib.Handle
	L
}

type W2 struct{ PtrOuter }

// X reached through a generic embed (A3) and an alias embed (A6), one level below Handle, and through a generic
// embed beside a local struct that holds Handle one level down (A9): Go calls X's each time. The walk read embeds
// by name, so it never saw these and forwarded to Handle's member. Deeper, they are refused (GenTests). NA keeps
// a foreign method beside a generic embed: the forwards that assume one value embed no longer apply to it.
type Gn[T any] struct{ X }

type A3 struct {
	lib.Handle
	Gn[int]
}

type XA = X

type L6 struct{ XA }

type A6 struct {
	lib.Handle
	L6
}

type Mid9 struct{ lib.Handle }

type NA struct {
	netip.Addr
	Gn[int]
}

type A9 struct {
	Mid9
	Gn[int]
}

// B4 embeds D, a defined type over the generic instantiation Gn[int]: Go gives D the Decode that Gn promotes from X,
// so B4 calls X's. The converter wrote no method set entry for D, so B4's adapters forwarded to Handle's and a
// direct call bound nothing (CS1929). B5 is the non-generic twin, AX embeds the alias XA directly, and NB keeps the
// alias beside a foreign method: the forwards that assume one value embed do not apply to it.
type D Gn[int]

type B4 struct {
	lib.Handle
	D
}

type D5 L

type B5 struct {
	lib.Handle
	D5
}

type AX struct {
	lib.Handle
	XA
}

type NB struct {
	netip.Addr
	XA
}

// BG embeds DG, defined over another package's instantiation lib.Gen[int]: Go calls the Decode that Gen promotes
// through its hidden embed (depth 2), not Handle's (depth 3). DG's entry calls Gen's own member.
type DG lib.Gen[int]

type BG struct {
	lib.Handle
	DG
}

func main() {
	o := &Outer{lib.NewHandle("p")}
	ov := Outer{lib.NewHandle("v")}
	fmt.Println(o.Decode(), ov.Decode(), o.N(), ov.N())

	f, g, fv := o.Decode, ov.N, ov.Decode
	o.Handle = lib.NewHandle("later")
	fmt.Println(f(), g(), fv(), o.Decode())

	h := lib.NewHandle("ptr")
	po := PtrOuter{&h}
	fmt.Println(po.Decode(), po.N())

	b := BoxOuter{lib.NewBox("box")}
	fmt.Println(b.Name(), (&b).Name())

	var d lib.Decoder = ov
	var dp lib.Decoder = o
	fmt.Println(d.Decode(), dp.Decode())

	var n lib.Namer = b
	fmt.Println(n.Name())

	// A pointer-receiver method of the hidden struct, called and bound, and the method expressions of each.
	q := &Outer{lib.NewHandle("q")}
	bump := q.Bump
	fmt.Println(q.Bump(), bump(), q.Decode())
	fmt.Println(Outer.N(ov), (*Outer).N(o), Outer.Decode(ov), (*Outer).Decode(o), (*Outer).Bump(q), BoxOuter.Name(b))

	// An exported struct of another package over an unexported interface embed: call, method value, method
	// expression of each receiver form, and the conversion to the exported interface with the same method.
	hv := H{lib.NewHidden("hidden")}
	hp := &H{lib.NewHidden("hptr")}
	name := hv.Name
	var hn lib.Namer = hv
	var hpn lib.Namer = hp
	fmt.Println(hv.Name(), hp.Name(), name(), H.Name(hv), (*H).Name(hp), hn.Name(), hpn.Name())

	// The pointer-embed forms, as values and pointers of the interface, and a method value of each.
	var pd lib.Decoder = po
	var ppd lib.Decoder = &po
	pf := po.Decode
	hh := lib.NewHidden("ph")
	ph := PtrH{&hh}
	var phn lib.Namer = ph
	var phpn lib.Namer = &ph
	pn := ph.Name
	fmt.Println(pd.Decode(), ppd.Decode(), pf(), ph.Name(), phn.Name(), phpn.Name(), pn())

	w := Wrap{Outer{lib.NewHandle("w")}}
	var wd lib.Decoder = w
	var wpd lib.Decoder = &w
	wf := w.Decode
	fmt.Println(w.Decode(), w.N(), wd.Decode(), wpd.Decode(), wf())

	bo := Both{lib.NewHandle("both"), lib.NewHidden("both")}
	var bn lib.Namer = bo
	var bpn lib.Namer = &bo
	var bd lib.Decoder = bo
	var bpd lib.Decoder = &bo
	fmt.Println(bo.Name(), bo.Decode(), bn.Name(), bpn.Name(), bd.Decode(), bpd.Decode())

	sh := Shallow{lib.NewHandle("shallow"), L{}}
	var shd lib.Decoder = sh
	var shpd lib.Decoder = &sh
	shf := sh.Decode
	fmt.Println(sh.Decode(), shd.Decode(), shpd.Decode(), shf())

	h2 := lib.NewHandle("w2")
	w2 := W2{PtrOuter{&h2}}
	var w2d lib.Decoder = w2
	var w2pd lib.Decoder = &w2
	w2f := w2.Decode
	fmt.Println(w2.Decode(), w2d.Decode(), w2pd.Decode(), w2f())

	a3 := A3{lib.NewHandle("a3"), Gn[int]{}}
	a6 := A6{lib.NewHandle("a6"), L6{}}
	a9 := A9{Mid9{lib.NewHandle("a9")}, Gn[int]{}}
	var a3d, a3pd lib.Decoder = a3, &a3
	var a6d, a6pd lib.Decoder = a6, &a6
	var a9d, a9pd lib.Decoder = a9, &a9
	a3f, a6f, a9f := a3.Decode, a6.Decode, a9.Decode
	fmt.Println(a3.Decode(), a3d.Decode(), a3pd.Decode(), a3f())
	fmt.Println(a6.Decode(), a6d.Decode(), a6pd.Decode(), a6f())
	fmt.Println(a9.Decode(), a9d.Decode(), a9pd.Decode(), a9f())

	na := NA{netip.AddrFrom4([4]byte{192, 0, 2, 1}), Gn[int]{}}
	var nas, nap fmt.Stringer = na, &na
	fmt.Println(na.String(), nas.String(), nap.String(), na.Decode())
	b4 := B4{lib.NewHandle("b4"), D{}}
	b5 := B5{lib.NewHandle("b5"), D5{}}
	ax := AX{lib.NewHandle("ax"), XA{}}
	var b4d, b4pd lib.Decoder = b4, &b4
	var b5d, b5pd lib.Decoder = b5, &b5
	var axd, axpd lib.Decoder = ax, &ax
	b4f, b5f, axf := b4.Decode, b5.Decode, ax.Decode
	fmt.Println(b4.Decode(), b4d.Decode(), b4pd.Decode(), b4f())
	fmt.Println(b5.Decode(), b5d.Decode(), b5pd.Decode(), b5f())
	fmt.Println(ax.Decode(), axd.Decode(), axpd.Decode(), axf())
	nb := NB{netip.AddrFrom4([4]byte{198, 51, 100, 7}), XA{}}
	var nbs, nbp fmt.Stringer = nb, &nb
	fmt.Println(nb.String(), nbs.String(), nbp.String(), nb.Decode())
	bg := BG{lib.NewHandle("bg"), DG(lib.NewGen[int]("dg"))}
	var bgd, bgpd lib.Decoder = bg, &bg
	bgf := bg.Decode
	fmt.Println(bg.Decode(), bgd.Decode(), bgpd.Decode(), bgf(), bg.DG.Decode())
}
