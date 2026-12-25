package main

import (
	"fmt"

	"m5/lib"
)

// the shape: one interface embedded directly and below a struct embed, both orders, by pointer and by value
type R1 struct {
	*lib.App
	lib.Namer
}
type R2 struct {
	lib.Namer
	*lib.App
}
type R3 struct {
	lib.App
	lib.Namer
}
type R4 struct {
	lib.Namer
	lib.App
}

// three levels: only the deep path, depth 0 and 2, depth 1 and 2
type M2 struct{ lib.Namer }
type M1 struct{ M2 }
type L3a struct{ M1 }
type L3b struct {
	*M1
	lib.Namer
}
type L3bv struct {
	lib.Namer
	M1
}
type Q struct{ lib.Namer }
type L3c struct {
	M1
	Q
}
type L3d struct {
	Q
	*M1
}
type PM1 struct{ *M2 }
type L3e struct{ *PM1 }

// two interfaces that share a method
type T1 struct {
	*lib.App
	lib.Both
}
type X struct{ lib.Both }
type T2 struct {
	lib.App
	X
}
type Y struct{ X }
type T3 struct {
	Q
	Y
}
type T4 struct {
	Y
	Q
}

// the direct embed shadowed by the struct's own method, by value and by pointer; and ambiguous
type U1 struct {
	*lib.App
	lib.Namer
}

func (u U1) Name() string { return "own" }

type U2 struct {
	*lib.App
	lib.Namer
}

func (u *U2) Name() string { return "ownp" }

type U3 struct {
	lib.Namer
	lib.Both
	*lib.PApp
}

// an interface that embeds the other
type V1 struct {
	*lib.App
	lib.NS
}
type W struct{ lib.NS }
type V2 struct {
	lib.Namer
	W
}
type V3 struct {
	W
	lib.Namer
}
type V4 struct {
	*lib.PApp
	lib.NS
}
type V5 struct {
	lib.NS
	lib.PApp
}
type V6 struct {
	*lib.PApp
	lib.Sizer
}
type V7 struct {
	lib.Sizer
	lib.PApp
}

// unexported methods of another package
type H1 struct {
	*lib.HApp
	lib.Hidden
}
type H2 struct{ lib.HApp }
type HM struct{ *lib.HApp }
type H3 struct{ HM }
type H4 struct {
	HM
	lib.Hidden
}

// an exported struct of another package over its unexported one
type P1 struct {
	lib.Pub
	lib.Namer
}
type P2 struct{ lib.Pub }

// generic
type G1[T any] struct {
	*lib.App
	lib.Namer
	v T
}
type GB[T any] struct {
	lib.Namer
	t T
}
type G2[T any] struct {
	GB[T]
	lib.Namer
}
type G3[T any] struct{ GB[T] }

func show(label string, v any) {
	out := label + ":"
	if n, ok := v.(lib.Namer); ok {
		out += " Namer=" + n.Name()
	} else {
		out += " Namer=-"
	}
	if s, ok := v.(lib.Sizer); ok {
		out += fmt.Sprint(" Sizer=", s.Size())
	} else {
		out += " Sizer=-"
	}
	if x, ok := v.(lib.NS); ok {
		out += fmt.Sprint(" NS=", x.Name(), x.Size())
	} else {
		out += " NS=-"
	}
	if b, ok := v.(lib.Both); ok {
		out += fmt.Sprint(" Both=", b.Name(), b.Extra())
	} else {
		out += " Both=-"
	}
	if h, ok := v.(lib.Hidden); ok {
		out += fmt.Sprint(" Hidden=", h.Name(), lib.UseHidden(h))
	} else {
		out += " Hidden=-"
	}
	fmt.Println(out)
}

func deepApp() *lib.App { return &lib.App{Namer: lib.N{S: "deep"}, Tag: "t"} }

func main() {
	r1 := R1{deepApp(), lib.N{S: "direct"}}
	r2 := R2{lib.N{S: "direct"}, deepApp()}
	r3 := R3{*deepApp(), lib.N{S: "direct"}}
	r4 := R4{lib.N{S: "direct"}, *deepApp()}
	show("R1", r1)
	show("&R1", &r1)
	show("R2", r2)
	show("R3", r3)
	show("&R4", &r4)
	fmt.Println(r1.Name(), r2.Name(), r3.Name(), r4.Name(), r1.App.Name(), r3.App.Namer.Name(), r1.Tag)

	l3a := L3a{M1{M2{lib.N{S: "d2"}}}}
	l3b := L3b{&M1{M2{lib.N{S: "d2"}}}, lib.N{S: "d0"}}
	l3bv := L3bv{lib.N{S: "d0"}, M1{M2{lib.N{S: "d2"}}}}
	l3c := L3c{M1{M2{lib.N{S: "d2"}}}, Q{lib.N{S: "d1"}}}
	l3d := L3d{Q{lib.N{S: "d1"}}, &M1{M2{lib.N{S: "d2"}}}}
	l3e := L3e{&PM1{&M2{lib.N{S: "d2p"}}}}
	show("L3a", l3a)
	show("&L3a", &l3a)
	show("L3b", l3b)
	show("L3bv", l3bv)
	show("L3c", l3c)
	show("&L3d", &l3d)
	show("L3e", l3e)
	fmt.Println(l3a.Name(), l3b.Name(), l3bv.Name(), l3c.Name(), l3d.Name(), l3e.Name(), l3c.M1.Name(), l3b.M1.M2.Name())

	t1 := T1{deepApp(), lib.B{S: "both", E: 3}}
	t2 := T2{*deepApp(), X{lib.B{S: "x", E: 4}}}
	t3 := T3{Q{lib.N{S: "q"}}, Y{X{lib.B{S: "y", E: 7}}}}
	t4 := T4{Y{X{lib.B{S: "y", E: 8}}}, Q{lib.N{S: "q"}}}
	show("T1", t1)
	show("T2", t2)
	show("T3", t3)
	show("&T4", &t4)
	fmt.Println(t1.Name(), t1.Extra(), t2.Extra(), t3.Name(), t3.Extra(), t4.Name(), t4.Extra(), t3.Y.Name())

	u1 := U1{deepApp(), lib.N{S: "direct"}}
	u2 := U2{deepApp(), lib.N{S: "direct"}}
	u3 := U3{lib.N{S: "n"}, lib.B{S: "b", E: 5}, &lib.PApp{Namer: lib.N{S: "deep"}, Sizer: lib.Sz(6)}}
	show("U1", u1)
	show("U2", u2)
	show("&U2", &u2)
	show("U3", u3)
	fmt.Println(u1.Name(), u2.Name(), u1.Namer.Name(), u2.App.Name(), u3.Extra(), u3.Size(), u3.Namer.Name(), u3.PApp.Name())

	v1 := V1{deepApp(), lib.NSv{S: "ns", Z: 1}}
	v2 := V2{lib.N{S: "direct"}, W{lib.NSv{S: "w", Z: 2}}}
	v3 := V3{W{lib.NSv{S: "w", Z: 3}}, lib.N{S: "direct"}}
	v4 := V4{&lib.PApp{Namer: lib.N{S: "deep"}, Sizer: lib.Sz(6)}, lib.NSv{S: "ns", Z: 4}}
	v5 := V5{lib.NSv{S: "ns", Z: 5}, lib.PApp{Namer: lib.N{S: "deep"}, Sizer: lib.Sz(6)}}
	v6 := V6{&lib.PApp{Namer: lib.N{S: "deep"}, Sizer: lib.Sz(6)}, lib.Sz(9)}
	v7 := V7{lib.Sz(9), lib.PApp{Namer: lib.N{S: "deep"}, Sizer: lib.Sz(6)}}
	show("V1", v1)
	show("V2", v2)
	show("V3", v3)
	show("V4", v4)
	show("&V5", &v5)
	show("V6", v6)
	show("V7", v7)
	fmt.Println(v1.Name(), v1.Size(), v2.Name(), v2.Size(), v3.Name(), v3.Size(), v4.Name(), v4.Size(), v5.Name(), v6.Name(), v6.Size(), v7.Name(), v7.Size())

	h1 := H1{&lib.HApp{Hidden: lib.H{S: "deep", V: 1}}, lib.H{S: "direct", V: 2}}
	h2 := H2{lib.HApp{Hidden: lib.H{S: "h2", V: 3}}}
	h3 := H3{HM{&lib.HApp{Hidden: lib.H{S: "h3", V: 4}}}}
	h4 := H4{HM{&lib.HApp{Hidden: lib.H{S: "deep", V: 5}}}, lib.H{S: "direct", V: 6}}
	show("H1", h1)
	show("H2", h2)
	show("&H3", &h3)
	show("H4", h4)
	fmt.Println(h1.Name(), lib.UseHidden(h1), h2.Name(), lib.UseHidden(h2), h3.Name(), lib.UseHidden(&h3), h4.Name(), lib.UseHidden(h4))

	p1 := P1{lib.NewPub("pub"), lib.N{S: "direct"}}
	p2 := P2{lib.NewPub("pub")}
	show("P1", p1)
	show("P2", p2)
	fmt.Println(p1.Name(), p2.Name(), p1.Pub.Name())

	g1 := G1[int]{deepApp(), lib.N{S: "direct"}, 5}
	g2 := G2[string]{GB[string]{lib.N{S: "deep"}, "t"}, lib.N{S: "direct"}}
	g3 := G3[bool]{GB[bool]{lib.N{S: "deep"}, true}}
	show("G1", g1)
	show("&G2", &g2)
	show("G3", g3)
	fmt.Println(g1.Name(), g2.Name(), g3.Name(), g1.v, g2.t, g3.t)

	var n lib.Namer = r1
	names := []lib.Namer{n, &r2, l3a, l3b, l3c, t1, t3, u1, &u2, v1, v2, v6, h1, h2, p1, p2, g1, g3}
	for i, n := range names {
		fmt.Print(i, "=", n.Name(), " ")
	}
	fmt.Println()

	var sizers = []lib.Sizer{u3, v1, v2, v3, v4, v6, &v7}
	for i, s := range sizers {
		fmt.Print(i, "=", s.Size(), " ")
	}
	fmt.Println()

	var ns lib.NS = v6
	var both lib.Both = t3
	var hidden lib.Hidden = h4
	fmt.Println(ns.Name(), ns.Size(), both.Name(), both.Extra(), hidden.Name(), lib.UseHidden(hidden))
}
