package main

import (
	"fmt"

	"DepthProbe/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type L struct{ X }

type Gn[T any] struct{ X }

// Entries: D and DG over generic instantiations, D5 and DH their non-generic twins.
type D Gn[int]
type DG lib.Gen[int]
type D5 L
type DH lib.Handle

// MUST-FIX 1 and NOTE 4: Direct's Decode is at depth 1, each entry's at 2 or deeper.
type DirD struct {
	lib.Direct
	D
}
type DirG struct {
	lib.Direct
	DG
}
type DirH struct {
	lib.Direct
	DH
}
type Dir5 struct {
	lib.Direct
	D5
}

// SHOULD-FIX 2 and its NOTE 4 twin: a local Y declares Decode at depth 1.
type Y struct{}

func (Y) Decode() string { return "Y.Decode" }

type YD struct {
	Y
	D
}
type YG struct {
	Y
	DG
}
type Y2 struct{ Y }
type WD struct{ D }
type Y2WD struct {
	Y2
	WD
}
type YD5 struct {
	Y
	D5
}

// FOUND 3: lib.NBox declares Name and Bump at depth 1; deep declares both, reached at depth 2 through mid.
type deep struct{}

func (deep) Name() string { return "deep.Name" }

func (*deep) Bump() int { return -1 }

type mid struct{ deep }

type outer struct {
	lib.NBox
	mid
}

type Bumper interface{ Bump() int }

func main() {
	dirD := DirD{lib.Direct{}, D{}}
	dirG := DirG{lib.Direct{}, DG(lib.NewGen[int]("dg"))}
	dirH := DirH{lib.Direct{}, DH(lib.NewHandle("dh"))}
	dir5 := Dir5{lib.Direct{}, D5{}}
	var a, ap lib.Decoder = dirD, &dirD
	var b, bp lib.Decoder = dirG, &dirG
	var c, cp lib.Decoder = dirH, &dirH
	var e, ep lib.Decoder = dir5, &dir5
	fmt.Println("DirD", dirD.Decode(), a.Decode(), ap.Decode())
	fmt.Println("DirG", dirG.Decode(), b.Decode(), bp.Decode())
	fmt.Println("DirH", dirH.Decode(), c.Decode(), cp.Decode())
	fmt.Println("Dir5", dir5.Decode(), e.Decode(), ep.Decode())

	yd := YD{Y{}, D{}}
	yg := YG{Y{}, DG(lib.NewGen[int]("yg"))}
	y2wd := Y2WD{Y2{Y{}}, WD{D{}}}
	yd5 := YD5{Y{}, D5{}}
	var f, fp lib.Decoder = yd, &yd
	var g, gp lib.Decoder = yg, &yg
	var h, hp lib.Decoder = y2wd, &y2wd
	var k, kp lib.Decoder = yd5, &yd5
	fmt.Println("YD", yd.Decode(), f.Decode(), fp.Decode())
	fmt.Println("YG", yg.Decode(), g.Decode(), gp.Decode())
	fmt.Println("Y2WD", y2wd.Decode(), h.Decode(), hp.Decode())
	fmt.Println("YD5", yd5.Decode(), k.Decode(), kp.Decode())

	o := outer{lib.NBox{S: "o"}, mid{}}
	var n lib.Namer = o
	var ob Bumper = &o
	fmt.Println("FOUND3", o.Name(), n.Name(), ob.Bump(), o.NBox.S)

	// SHOULD-FIX 3: method expressions on the entries.
	fmt.Println("MX", D.Decode(D{}), (*D).Decode(&D{}), DG.Decode(DG(lib.NewGen[int]("mx"))), D5.Decode(D5{}), DH.Decode(DH(lib.NewHandle("mh"))))
}
