// Go selects a promoted method through the embed that holds its shallowest occurrence, and promotes none where two
// occurrences tie at that depth or a field of the name is as shallow. Here one of the embeds is another package's
// (lib), or reaches the method through a pointer, or through a defined type's method set entry.
//
//   - A pointer embed: go2cs-gen's adapters forwarded every member its type held through the pointer, wherever it
//     held it. S9 {Y; *D} and its non-generic twin T9 {Y; *D5} called the Decode D's entry gives it two levels down,
//     P1 {Y; *M} and P2 {lib.Direct; *M} X's, and o2 {lib.Box; *mid} deep's Name: Go calls the shallower one.
//   - Another package's embed that PROMOTES the method: its forwarder read as a method the embed declares, one level
//     down. P4 {lib.Wrap; M2} called X's, three levels down, where Go calls the Decode Wrap promotes from two; WWD
//     {lib.Wrap; WDd} the same through an entry. Its forwarder now says how deep, and it is ranked there.
//   - A tie with another package's embed, or a field of the name: P5 {lib.Wrap; M}, WD {lib.Wrap; D} and DirectLocal
//     {lib.Direct; X} tie, P6 {X; Decode int} and OwnField {lib.Direct; D; Decode int} have a field. Go promotes no
//     Decode, so none is a lib.Decoder; the assertion succeeded with one of the tied methods.
//   - A field below the first level: only the struct's own fields and its direct embeds' were ranked. Tie2 {EU; ein2}
//     and Tie2P {*EU; *ein2} hold ET.Elem and the field Elem two levels down, Field2 {EU2; ein2} the field two down
//     and the method three, LibMethod {lib.EWrap; ein2} lib's method and the field both two down: Go promotes no
//     Elem, and reflect lists none; so do Tie2D {EU; ein2d}, through a defined type over ein2, and Tie2G
//     {EU; gin2[int]}, through a generic embed. Method2 {EU; ein3} (the field three down) and LibField
//     {EU; lib.EDeep} (lib's field two down) are the controls.
package main

import (
	"fmt"
	"reflect"

	"PromotedShallowestSelection/lib"
)

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Y struct{}

func (Y) Decode() string { return "Y.Decode" }

type Gn[T any] struct{ X }

// D's entry is the Decode Gn promotes from X: two levels below a struct that embeds D. D5 is the non-generic twin.
type D Gn[int]

type L struct{ X }

type D5 L

type M struct{ X }

type M2 struct{ M }

type WDd struct{ D }

// Y is one level down; D's Decode two, through a pointer embed.
type S9 struct {
	Y
	*D
}

type T9 struct {
	Y
	*D5
}

// The control: the pointer embed holds the shallowest Decode.
type T0 struct {
	*Y
	L
}

// Y is one level down, X two, through a pointer embed.
type P1 struct {
	Y
	*M
}

// lib.Direct declares Decode one level down; X is two down, through a pointer embed, and then a value one.
type P2 struct {
	lib.Direct
	*M
}

type P3 struct {
	lib.Direct
	M
}

// lib.Wrap promotes Decode from two levels down; X is three down.
type P4 struct {
	lib.Wrap
	M2
}

// Two levels each: Go promotes nothing.
type P5 struct {
	lib.Wrap
	M
}

// A field of the name at depth 0 hides the method.
type P6 struct {
	X
	Decode int
}

// The pointer on the shallow side.
type P7 struct {
	*Y
	M
}

// lib.Direct and X both declare Decode one level down: Go promotes neither.
type DirectLocal struct {
	lib.Direct
	X
}

// lib.Wrap's Decode is two levels down: X's one, D's entry two, WDd's three.
type WX struct {
	lib.Wrap
	X
}

type WD struct {
	lib.Wrap
	D
}

type WWD struct {
	lib.Wrap
	WDd
}

// The field hides both Decode methods below it.
type OwnField struct {
	lib.Direct
	D
	Decode int
}

// lib.Box declares Name and Bump one level down; deep's are two down, through mid.
type deep struct{ N int }

func (deep) Name() string { return "deep" }

func (d *deep) Bump() { d.N += 100 }

type mid struct{ deep }

type o1 struct {
	*lib.Box
	mid
}

type o2 struct {
	lib.Box
	*mid
}

type o3 struct {
	*lib.Box
	*mid
}

// A field and a promoted method of one name, both below the first level.
type ET struct{}

func (ET) Elem() string { return "ET.Elem" }

func (ET) Kind() string { return "ET.Kind" }

// elem is this package's own name: no field elem of another package can hide it.
func (ET) elem() string { return "ET.elem" }

type EU struct{ ET }

type EU2 struct{ EU }

type ein struct{ Elem int }

type ein2 struct{ ein }

type ein3 struct{ ein2 }

// The method and the field both two levels down: a tie, so Go promotes no Elem.
type Tie2 struct {
	EU
	ein2
}

// The same through pointer embeds.
type Tie2P struct {
	*EU
	*ein2
}

// The same through a defined type over ein2, and through a generic embed.
type ein2d ein2

type gin2[T any] struct {
	ein
	v T
}

type Tie2D struct {
	EU
	ein2d
}

type Tie2G struct {
	EU
	gin2[int]
}

// The field two levels down hides the method three down.
type Field2 struct {
	EU2
	ein2
}

// The method two levels down is promoted past the field three down.
type Method2 struct {
	EU
	ein3
}

// Another package's field two levels down ties the method two down; another package's method ties the field.
type LibField struct {
	EU
	lib.EDeep
}

type LibMethod struct {
	lib.EWrap
	ein2
}

// Another package's field promoted through an UNEXPORTED embed ranks like any other: two levels down it ties the
// method two down and hides the one three down, three levels down it ties the method three down. Its unexported
// field elem is another package's name, so it hides nothing of this package's elem.
type GV2a struct {
	lib.VHold
	EU
}

type GV2b struct {
	lib.VHold
	EU2
}

type GV2d struct {
	lib.VHold2
	EU2
}

type GV2c1 struct {
	lib.VHold
	ET
}

type GV2c2 struct {
	lib.VHold2
	EU
}

type elemer interface{ Elem() string }

func elems(name string, v any) {
	got := "none"
	if e, ok := v.(elemer); ok {
		got = e.Elem()
	}
	t := reflect.TypeOf(v)
	s := fmt.Sprint(t.NumMethod())
	for i := 0; i < t.NumMethod(); i++ {
		s += " " + t.Method(i).Name
	}
	fmt.Println(name, got, "|", s)
}

type Namer interface{ Name() string }

type Bumper interface{ Bump() }

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

// A field that this package's struct reaches at two depths through another package's structs: Go takes Meta's Label, the
// shallower, as in kustomize's ConfigMapGeneratorPlugin struct{ types.ObjectMeta; types.ConfigMapArgs }.
type LA struct {
	lib.Meta
	lib.Args
}

type LB struct {
	lib.Args
	lib.Meta
}

type LC struct {
	*lib.Args
	*lib.Meta
}

type LD struct {
	lib.Hidden
	lib.OverArgs
	lib.Meta
}

// LE has no Meta: Args' Label, two levels down, against Far's, three.
type LE struct {
	lib.Far
	A
}

type A struct{ lib.GArgs }

// LG and LH embed a type defined over a defined type: Args' Label, two levels down, against Over2's and Over2Far's, three.
type LG struct {
	lib.Args
	G
}

type G struct{ lib.Over2 }

type LH struct {
	lib.Args
	lib.Over2Far
}

type LF struct {
	LB
	n int
}

func main() {
	s9 := S9{Y{}, &D{}}
	t9 := T9{Y{}, &D5{}}
	t0 := T0{&Y{}, L{}}
	fmt.Println("S9", has(s9), has(&s9), s9.Decode())
	fmt.Println("T9", has(t9), has(&t9), t9.Decode())
	fmt.Println("T0", has(t0), has(&t0), t0.Decode())
	var d lib.Decoder = s9
	fmt.Println(d.Decode())
	d = &s9
	fmt.Println(d.Decode())
	d = t9
	fmt.Println(d.Decode())
	d = &t9
	fmt.Println(d.Decode())

	p1 := P1{Y{}, &M{}}
	p2 := P2{lib.Direct{}, &M{}}
	p3 := P3{}
	p4 := P4{}
	p7 := P7{&Y{}, M{}}
	fmt.Println("P1", has(p1), has(&p1), p1.Decode())
	fmt.Println("P2", has(p2), has(&p2), p2.Decode())
	fmt.Println("P3", has(p3), has(&p3), p3.Decode())
	fmt.Println("P4", has(p4), has(&p4), p4.Decode())
	fmt.Println("P5", has(P5{}), has(&P5{}))
	fmt.Println("P6", has(P6{}), has(&P6{}), P6{Decode: 3}.Decode)
	fmt.Println("P7", has(p7), has(&p7), p7.Decode())
	d = p1
	fmt.Println(d.Decode())
	d = p2
	fmt.Println(d.Decode())
	d = &p2
	fmt.Println(d.Decode())
	d = p4
	fmt.Println(d.Decode())

	wx, wwd := WX{}, WWD{}
	fmt.Println("DirectLocal", has(DirectLocal{}), has(&DirectLocal{}))
	fmt.Println("WX", has(wx), has(&wx), wx.Decode())
	fmt.Println("WD", has(WD{}), has(&WD{}))
	fmt.Println("WWD", has(wwd), has(&wwd), wwd.Decode())
	fmt.Println("OwnField", has(OwnField{}), has(&OwnField{}), OwnField{Decode: 4}.Decode)

	a := o1{&lib.Box{}, mid{}}
	b := o2{lib.Box{}, &mid{}}
	c := o3{&lib.Box{}, &mid{}}
	a.Bump()
	b.Bump()
	c.Bump()
	fmt.Println(a.Name(), b.Name(), c.Name())
	fmt.Println(a.N, a.Box.N, a.mid.N, b.N, b.Box.N, b.mid.N, c.N, c.Box.N, c.mid.N)
	var n Namer = a
	var bm Bumper = a
	bm.Bump()
	fmt.Println(n.Name(), a.Box.N, a.mid.N)
	n, bm = b, &b
	bm.Bump()
	fmt.Println(n.Name(), b.Box.N, b.mid.N)
	n, bm = &c, c
	bm.Bump()
	fmt.Println(n.Name(), c.Box.N, c.mid.N)
	_, ok := any(b).(Bumper)
	fmt.Println(ok)
	fmt.Println(lib.NewGen[int]("g").Decode())

	elems("Tie2", Tie2{})
	elems("&Tie2", &Tie2{})
	elems("Tie2P", Tie2P{&EU{}, &ein2{}})
	elems("Tie2D", Tie2D{})
	elems("Tie2G", Tie2G{})
	elems("Field2", Field2{})
	elems("Method2", Method2{})
	elems("&Method2", &Method2{})
	elems("LibField", LibField{})
	elems("LibMethod", LibMethod{})
	f := Field2{}
	f.Elem = 3
	m := Method2{}
	fmt.Println(f.Elem, f.EU2.Elem(), m.Elem(), m.ein3.Elem, Tie2{}.Kind())

	elems("GV2a", GV2a{})
	elems("GV2b", GV2b{})
	elems("GV2d", GV2d{})
	elems("GV2c1", GV2c1{})
	elems("GV2c2", GV2c2{})
	g := GV2b{}
	g.Elem = 7
	fmt.Println(g.Elem, g.EU2.Elem(), GV2a{}.elem(), GV2b{}.elem(), GV2d{}.elem())

	la := LA{lib.Meta{Label: "meta"}, lib.NewArgs("args")}
	lb := LB{lib.NewArgs("args"), lib.Meta{Label: "meta"}}
	args := lib.NewArgs("args")
	lc := LC{&args, &lib.Meta{Label: "meta"}}
	ld := LD{lib.NewHidden("hidden"), lib.OverArgs(lib.NewArgs("over")), lib.Meta{Label: "meta"}}
	le := LE{lib.Far{Args: lib.NewArgs("far")}, A{lib.GArgs{Label: "near", Count: 2}}}
	lf := LF{lb, 1}
	fmt.Println(la.Label, lb.Label, lc.Label, ld.Label, le.Label, lf.Label)
	fmt.Println(la.Args.Label, lb.Args.Label, lc.Args.Label, ld.Hidden.Label, ld.OverArgs.Label, le.Far.Label, lf.Args.Label)
	la.Label += "+"
	*(&lb.Label) += "+"
	pc, pf := &lc, &lf
	pc.Label += "+"
	*(&pf.Label) += "+"
	pf.Count++
	fmt.Println(la.Meta.Label, lb.Meta.Label, lc.Meta.Label, lf.LB.Meta.Label, lf.LB.Args.Count, le.Count)

	lg := LG{lib.NewArgs("args"), G{lib.NewOver2("over2")}}
	lh := LH{lib.NewArgs("args"), lib.NewOver2Far("over2far")}
	fmt.Println(lg.Label, lg.Args.Label, lg.G.Label, lh.Label, lh.Args.Label, lh.Over2Far.Label)
	lg.Label += "+"
	*(&lh.Label) += "+"
	fmt.Println(lg.Args.Label, lg.G.Label, lh.Args.Label, lh.Over2Far.Label)
}
