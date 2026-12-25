package main

import (
	"fmt"

	"P3PA/lib"
)

type inner struct {
	Name  string
	Count int
}

func (i inner) Hello() string { return "main hello " + i.Name }

type near struct{ inner }

// 1. P2's shape: Far's Name is three levels down, near's is two.
type both struct {
	lib.Far
	near
}

// 2. Only the library's struct: one path, whatever its depth.
type only struct{ lib.Far }

// 3. The library's Name at three, the program's own at four.
type i1 struct{ Name string }
type i2 struct{ i1 }
type i3 struct{ i2 }
type n4 struct{ i3 }
type deepOwn struct {
	lib.Far
	n4
}

// 4. The embedded struct's own name as a field: Far.MapArgs at one, the program's at two.
type inMA struct{ MapArgs int }
type nMA struct{ inMA }
type embedName struct {
	lib.Far
	nMA
}

// 5. Far.MapArgs.Args at two, the program's Args at three.
type dpA struct{ Args int }
type inA struct{ dpA }
type nA struct{ inA }
type embedName2 struct {
	lib.Far
	nA
}

// 6. A pointer to the library's struct.
type ptrFar struct {
	*lib.Far
	near
}

// 7. The library reaches Args through a pointer.
type viaPtr struct {
	lib.PFar
	near
}

// 8. The library's defined type over Far.
type defLib struct {
	lib.DFar
	near
}
type defLibName struct {
	lib.DFar
	nMA
}

// 9. The program's defined type over the library's struct.
type LFar lib.Far
type defOwn struct {
	LFar
	near
}
type defOwnName struct {
	LFar
	nMA
}

// 10. A method beside a field of its name.
type mth struct{}

func (mth) Name() string { return "method Name" }

type fieldDeepMethodNear struct {
	lib.Far
	mth
}
type wrapm struct{ mth }
type fieldNearMethodDeep struct {
	lib.Near1
	wrapm
}

// 11. Two library structs: X at two below Two, at three below Three.
type twoThree struct {
	lib.Two
	lib.Three
}

// 12. A direct field of the library's struct beside a deeper one.
type directDeep struct {
	lib.Near1
	lib.Far
}

// 13. The program's wrapper over the library's struct: Name at four, near's at two.
type wrap struct{ lib.Far }
type wrapped struct {
	wrap
	near
}

// 14. Methods: Args.Hello at three, inner.Hello at two.
func main() {
	var b both
	b.Far.Name, b.near.Name = "far", "near"
	fmt.Println("1", b.Name, b.Hello())
	b.Name = "changed"
	b.Count = 7
	p := &b.Name
	*p += "!"
	pb := &b
	pb.Count++
	fmt.Println("1", b.Far.Name, b.near.Name, b.Far.Count, b.near.Count, b.Hello())

	var o only
	o.Name = "only"
	o.Count = 2
	po := &o.Count
	*po *= 21
	o.SetName(o.Name + "+set")
	fmt.Println("2", o.Name, o.Far.MapArgs.Args.Name, o.Count, o.Hello())

	var d deepOwn
	d.Far.Name, d.n4.Name = "far", "own4"
	d.Name += " w"
	fmt.Println("3", d.Name, d.Far.Name, d.n4.Name)

	var e embedName
	e.MapArgs.Name = "via embed name"
	e.nMA.MapArgs = 5
	fmt.Println("4", e.MapArgs.Name, e.Far.Name, e.nMA.MapArgs, e.Name)

	var e2 embedName2
	e2.Args.Name = "via Args"
	e2.nA.Args = 6
	fmt.Println("5", e2.Args.Name, e2.Name, e2.nA.Args)

	pf := ptrFar{Far: &lib.Far{}}
	pf.Far.Name, pf.near.Name = "pfar", "pnear"
	pf.Name += " w"
	pf.Count = 3
	fmt.Println("6", pf.Name, pf.Far.Name, pf.near.Name, pf.Far.Count, pf.near.Count, pf.Hello())

	vp := viaPtr{PFar: lib.NewPFar("vfar")}
	vp.near.Name = "vnear"
	vp.Name += " w"
	q := &vp.Name
	*q += "!"
	fmt.Println("7", vp.Name, vp.PFar.Name, vp.near.Name, vp.MapArgs.Args.Name)

	var dl defLib
	dl.DFar.Name, dl.near.Name = "dfar", "dnear"
	dl.Name += " w"
	dl.Count = 9
	fmt.Println("8", dl.Name, dl.DFar.Name, dl.near.Name, dl.DFar.Count, dl.near.Count)
	var dn defLibName
	dn.MapArgs.Name = "dfar ma"
	dn.nMA.MapArgs = 8
	fmt.Println("8", dn.MapArgs.Name, dn.Name, dn.nMA.MapArgs)

	var do defOwn
	do.LFar.Name, do.near.Name = "lfar", "lnear"
	do.Name += " w"
	fmt.Println("9", do.Name, do.LFar.Name, do.near.Name)
	var don defOwnName
	don.MapArgs.Name = "lfar ma"
	don.nMA.MapArgs = 4
	fmt.Println("9", don.MapArgs.Name, don.Name, don.nMA.MapArgs)

	var fm fieldDeepMethodNear
	fm.Far.Name = "field far"
	fmt.Println("10", fm.Name(), fm.Far.Name, fm.Count)
	var fn fieldNearMethodDeep
	fn.Name = "field near"
	fmt.Println("10", fn.Name, fn.wrapm.Name())

	var tt twoThree
	tt.X = 2
	tt.Three.X = 30
	tt.X++
	fmt.Println("11", tt.X, tt.Two.X, tt.Three.X)

	var dd directDeep
	dd.Name = "direct"
	dd.Far.Name = "deep"
	dd.Count = 1
	fmt.Println("12", dd.Name, dd.Near1.Name, dd.Far.Name, dd.Count)

	var w wrapped
	w.wrap.Name, w.near.Name = "wrapfar", "wnear"
	w.Name += " w"
	fmt.Println("13", w.Name, w.wrap.Name, w.near.Name, w.Hello())

	var w2 wrap
	w2.Name = "w2"
	w2.Count = 5
	fmt.Println("13", w2.Name, w2.Count, w2.Hello())
}
