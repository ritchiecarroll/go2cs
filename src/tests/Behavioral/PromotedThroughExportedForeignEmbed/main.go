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
}
