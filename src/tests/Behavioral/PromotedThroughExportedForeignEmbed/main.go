// An EXPORTED struct of another package whose methods are promoted from fields that package does not export
// (P3's SF1 close-check NOTE1). `type Outer struct{ lib.Handle }` with `Handle struct{ holder }` and
// `holder struct{ decoderI }`: Go promotes Decode and N to Outer through the hidden fields. The converter named
// lib's unexported decoderI in Outer's [GoImplement] record (CS0122), and a call walked into the hidden holder.
// Every reach now stops at Handle, whose own members go2cs-gen writes in lib.
package main

import (
	"fmt"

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

// X's Decode sits at depth 2 in Shallow and 4 in Deep; Handle's, behind lib's hidden fields, at 3. Go calls X's in
// Shallow and Handle's in Deep. Twice is W2 over PtrOuter's pointer embed.
type X struct{}

func (X) Decode() string { return "X.Decode" }

type L struct{ X }

type Shallow struct {
	lib.Handle
	L
}

type M struct{ L }

type N struct{ M }

type Deep struct {
	lib.Handle
	N
}

type W2 struct{ PtrOuter }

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
	dw := Deep{lib.NewHandle("deep"), N{}}
	var dwd lib.Decoder = dw
	var dwpd lib.Decoder = &dw
	dwf := dw.Decode
	fmt.Println(sh.Decode(), shd.Decode(), shpd.Decode(), shf(), dw.Decode(), dwd.Decode(), dwpd.Decode(), dwf())

	h2 := lib.NewHandle("w2")
	w2 := W2{PtrOuter{&h2}}
	var w2d lib.Decoder = w2
	var w2pd lib.Decoder = &w2
	w2f := w2.Decode
	fmt.Println(w2.Decode(), w2d.Decode(), w2pd.Decode(), w2f())
}
