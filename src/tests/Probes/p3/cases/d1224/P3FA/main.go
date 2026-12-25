package main

import (
	"fmt"

	"P3FA/lib"
	"P3FA/other"
)

type Mine lib.Press
type Deep Mine
type Yours lib.Release
type MK lib.Key
type LA = lib.Key
type OverLA LA
type R = lib.Release

type Loc struct {
	Code  int
	Text  string
	Cells [3]int
	Tags  []string
	In    lib.Inner
}

type OverLoc Loc

type box struct{ p lib.Press }

var global = lib.Release(lib.Press{Code: 7, Text: "global"})

func (m Mine) String() string { return "mine " + m.Text }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func c1() {
	p := lib.Make("p")
	r := lib.Release(p)
	r.Cells[0] = 9
	r.Code = 5
	line(1, p.Cells, r.Cells, p.Code, r.Code, r.Text)
}

func c2() {
	p := lib.Make("p")
	r := lib.Release(p)
	r.Tags[0] = "z"
	r.In.Grid[1][1] = 40
	r.In.M["m"] = 2
	line(2, p.Tags, p.In.Grid, p.In.M["m"], r.In.Grid)
}

func c3() {
	k := lib.Key(lib.Make("k"))
	lg := lib.Longer(k)
	lg.Cells[2] = 30
	line(3, lg.Text, lg.Cells, k.Cells, fmt.Sprintf("%T", lg))
}

func c4() {
	lg := lib.Longer(lib.Long(lib.Release(lib.Make("lg"))))
	k := lib.Key(lg)
	k.Cells[0] = 11
	line(4, k, lg.Cells)
}

func c5() {
	lg := lib.Longer(lib.Long(lib.Release(lib.Make("lg"))))
	p := lib.Press(lg)
	p.Cells[1] = 22
	line(5, p, lg.Cells, fmt.Sprintf("%T", p))
}

func c6() {
	p := lib.Make("one")
	k := lib.Key(p)
	r := lib.Release(k)
	l := lib.Long(r)
	line(6, k, r, lib.Release(l), l.Text)
}

func c7() {
	p := lib.Make("oa")
	oa := lib.OverAlias(p)
	oa.Cells[0] = 70
	line(7, oa.Text, oa.Cells, p.Cells, lib.Press(oa), fmt.Sprintf("%T", oa))
}

func c8() {
	p := lib.Make("ev")
	e := other.Event(p)
	e.Cells[0] = 80
	line(8, e, e.Cells, p.Cells)
}

func c9() {
	e := other.Event{Text: "e", Cells: [3]int{9, 9, 9}}
	l := lib.Long(e)
	l.Cells[1] = 0
	line(9, l.Text, l.Cells, e.Cells, fmt.Sprintf("%T", l))
}

func c10() {
	lg := lib.Longer(lib.Long(lib.Release(lib.Make("lg"))))
	d := other.Deep(lg)
	back := lib.Longer(other.Deep{Text: "back"})
	line(10, d.Text, d.Cells, back.Text, fmt.Sprintf("%T %T", d, back))
}

func c11() {
	d1 := lib.D1{X: 1, Y: [2]int{2, 3}}
	d2 := lib.D2(d1)
	d2.Y[0] = 20
	line(11, d2.Sum(), d1.Y, d2.Y, lib.D1(d2) == d1, lib.D2(d1) == lib.D2(d1))
}

func c12() {
	d1 := lib.D1{X: 1, Y: [2]int{2, 3}}
	t2 := lib.T2(d1)
	back := lib.D2(lib.T1{X: 4})
	line(12, t2, back.Sum(), fmt.Sprintf("%T %T", t2, back))
}

func c13() {
	m := map[lib.D2]int{lib.D2(lib.D1{X: 1}): 1}
	m[lib.D2(lib.D1{X: 1})]++
	m[lib.D2(lib.D1{X: 2})]++
	line(13, len(m), m[lib.D2{X: 1}])
}

func c14() {
	gi := lib.GI{V: 3}
	gj := lib.GJ(gi)
	line(14, gj.V, fmt.Sprintf("%T", gj))
}

func c15() {
	e1 := lib.E1{Key: lib.Key(lib.Make("emb")), Extra: 1}
	e2 := lib.E2(e1)
	e2.Cells[0] = 15
	line(15, e2.Text, e2.Extra, e2.Cells, e1.Cells, e2.String())
}

func c16() {
	h1 := lib.H1(lib.NewHid(3))
	h2 := lib.H2(h1)
	h2.Set(0, 50)
	line(16, h2.Cells(), lib.H2(h1).Cells(), h2.N)
}

func c17() {
	p := lib.Make("ptr")
	pp := &p
	ps := []lib.Press{lib.Make("s0"), lib.Make("s1")}
	mp := map[string]lib.Press{"a": lib.Make("ma")}
	line(17, lib.Release(*pp).Text, lib.Release(ps[1]).Text, lib.Release(mp["a"]).Text, lib.Release((p)).Text)
}

func c18() {
	before := lib.Calls
	r := lib.Release(lib.Next())
	line(18, r.Text, lib.Calls-before)
}

func c19() {
	bx := box{p: lib.Make("sel")}
	var i any = lib.Make("asserted")
	ch := make(chan lib.Press, 1)
	ch <- lib.Make("recv")
	line(19, lib.Release(bx.p).Text, lib.Release(i.(lib.Press)).Text, lib.Release(<-ch).Text)
}

func c20() {
	p := lib.Make("nest")
	line(20, lib.Long(lib.Release(p)).Text, lib.Release(lib.Press{Text: "lit"}).Text, lib.Release(func() lib.Press { return lib.Make("fl") }()).Text)
}

func c21() {
	p := lib.Make("use")
	var s fmt.Stringer = lib.Release(p)
	f := lib.Release(p).String
	line(21, lib.Release(p).String(), lib.Release(p).Cells[1], s, f(), lib.Release(p))
}

func c22() {
	p := lib.Make("sw")
	var i any = lib.Release(p)
	switch v := i.(type) {
	case lib.Press:
		line(22, "press", v.Text)
	case lib.Release:
		line(22, "release", v.Text, fmt.Sprintf("%T", i))
	}
}

func c23() {
	p := lib.Make("bump")
	r := lib.Release(p)
	r.Bump()
	(&r).Bump()
	p.Bump()
	line(23, r.Code, p.Code)
}

func c24() {
	x := Mine(lib.Make("x"))
	r := lib.Release(x)
	r.Cells[0] = 24
	line(24, r, x.Cells, lib.Key(x), lib.Press(x))
}

func c25() {
	p := lib.Make("p")
	m := Mine(lib.Release(p))
	m.Cells[0] = 25
	d := Deep(lib.Longer(lib.Long(lib.Release(p))))
	line(25, m, p.Cells, d.Text, fmt.Sprintf("%T %T", m, d))
}

func c26() {
	x := Mine(lib.Make("x"))
	d := Deep(x)
	y := Yours(x)
	y.Cells[0] = 26
	line(26, y.Text, y.Cells, x.Cells, Mine(Yours(d)).Text, lib.Release(d), lib.Longer(d).Text, other.Event(d))
}

func c27() {
	x := Mine(lib.Make("x"))
	mk := MK(x)
	mk.Cells[0] = 27
	line(27, mk.Text, mk.Cells, x.Cells, Mine(mk), fmt.Sprintf("%T", mk))
}

func c28() {
	x := Mine(lib.Make("x"))
	l := Loc(x)
	l.Cells[0] = 28
	line(28, l.Text, l.Cells, x.Cells, fmt.Sprintf("%T", l))
}

func c29() {
	l := Loc{Text: "loc", Cells: [3]int{2, 9, 2}}
	m := Mine(l)
	m.Cells[1] = 0
	line(29, m, l.Cells, fmt.Sprintf("%T", m))
}

func c30() {
	x := Mine(lib.Make("x"))
	ol := OverLoc(x)
	back := Mine(ol)
	back.Cells[2] = 30
	line(30, ol.Text, back, ol.Cells, x.Cells)
}

func c31() {
	l := Loc{Text: "loc"}
	mk := MK(l)
	l2 := Loc(mk)
	line(31, mk.Text, l2.Text, fmt.Sprintf("%T %T", mk, l2))
}

func c32() {
	l := Loc{Text: "loc"}
	k := lib.Key(l)
	l2 := Loc(k)
	line(32, k, l2.Text)
}

func c33() {
	l := Loc{Text: "loc"}
	p := lib.Press(l)
	l2 := Loc(p)
	line(33, p, l2.Text)
}

func c34() {
	type inner lib.Press
	in := inner(lib.Make("inner"))
	r := lib.Release(in)
	line(34, r, inner(r).Text)
}

func conv[T any](t T, p lib.Press) (T, lib.Release) { return t, lib.Release(p) }

func c35() {
	t, r := conv(35, lib.Make("generic"))
	line(t, r)
}

func c36() {
	p := lib.Make("defer")
	ch := make(chan lib.Release)
	go func() { ch <- lib.Release(p) }()
	defer line(36, lib.Release(p), <-ch)
	p.Text = "changed"
}

func c37() {
	p := lib.Make("alias")
	o := OverLA(p)
	o.Cells[0] = 37
	line(37, global, R(p), LA(p), o.Text, o.Cells, p.Cells, lib.Press(o))
}

func c38() {
	p := lib.Make("pp")
	pp := &p
	rp := (*lib.Release)(pp)
	rp.Code = 38
	line(38, p.Code, rp.Text)
}

func c39() {
	p := lib.Make("th")
	t := other.Theirs(p)
	r := lib.Release(t)
	m := Mine(t)
	y := Yours(t)
	line(39, t, r, m, y.Text, other.Theirs(y), other.Theirs(m), other.Event(t))
}

func c40() {
	rs := []lib.Release{}
	for _, p := range []lib.Press{lib.Make("a"), lib.Make("b")} {
		rs = append(rs, lib.Release(p))
	}
	var r lib.Release = lib.Release(lib.Make("v"))
	arr := [1]lib.Release{lib.Release(lib.Make("arr"))}
	st := struct{ r lib.Release }{lib.Release(lib.Make("st"))}
	line(40, rs, r, arr, st.r)
}

func main() {
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
	c11()
	c12()
	c13()
	c14()
	c15()
	c16()
	c17()
	c18()
	c19()
	c20()
	c21()
	c22()
	c23()
	c24()
	c25()
	c26()
	c27()
	c28()
	c29()
	c30()
	c31()
	c32()
	c33()
	c34()
	c35()
	c36()
	c37()
	c38()
	c39()
	c40()
}
