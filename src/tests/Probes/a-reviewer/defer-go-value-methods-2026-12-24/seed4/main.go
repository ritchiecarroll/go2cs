// Generated: one deferred, started or plain call of a value method a unit.
package main

import (
	"errors"
	"fmt"
)

type Str string
type B bool
type Dur int64
type N int
type P struct{ X, Y int }

func (n N) String() string { return fmt.Sprint("N", int(n)) }

const cs = "cs"
const cst Str = "cst"
const c8 byte = 8
const cb = true
const ci = 12
const cf = 1.5
const cr = 'c'
const Sec Dur = 1000

type T struct {
	id  int
	log *[]string
	d   chan bool
}

type E struct {
	T
	extra int
}

type EP struct{ *T }

type E2 struct{ E }

type G[X any] struct {
	id  int
	log *[]string
	d   chan bool
}

type IM interface {
	Mb(v ...byte)
	Many(v ...any)
	Ms(v ...Str)
	Mfix(a0 byte, a1 Str, a2 B, a3 float64, a4 any)
}

func sh(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case *int:
		if x == nil {
			return "*int:nil"
		}
		return fmt.Sprint("*int:", *x)
	case func() int:
		if x == nil {
			return "func:nil"
		}
		return fmt.Sprint("func:", x())
	case []int:
		return fmt.Sprintf("[]int:%v:%v", x, x == nil)
	case map[string]int:
		return fmt.Sprintf("map:%v:%v", x, x == nil)
	case error:
		return "error:" + x.Error()
	}
	return fmt.Sprintf("%T:%v", v, v)
}

func rec(log *[]string, d chan bool, name string, id int, s string) {
	*log = append(*log, fmt.Sprintf("%s#%d %s", name, id, s))
	if d != nil {
		d <- true
	}
}

func mkT(id int, log *[]string, d chan bool) T { return T{id: id, log: log, d: d} }
func two() (int, int64)                        { return 21, 22 }
func bytes3() (byte, byte, byte)               { return 1, 2, 3 }
func mix3() (uint8, Str, B)                    { return 4, "m", true }

func (t T) M16v(a0 int8, a1 uint8, a2 int16, a3 uint16, a4 int32, a5 uint32, a6 int64, a7 uint64, a8 float32, a9 float64, a10 Str, a11 B, a12 rune, a13 byte, a14 Dur, v ...uint16) {
	s := sh(a0) + " " + sh(a1) + " " + sh(a2) + " " + sh(a3) + " " + sh(a4) + " " + sh(a5) + " " + sh(a6) + " " + sh(a7) + " " + sh(a8) + " " + sh(a9) + " " + sh(a10) + " " + sh(a11) + " " + sh(a12) + " " + sh(a13) + " " + sh(a14)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "M16v", t.id, s)
}

func (t T) M17(a0 int8, a1 uint8, a2 int16, a3 uint16, a4 int32, a5 uint32, a6 int64, a7 uint64, a8 float32, a9 float64, a10 Str, a11 B, a12 rune, a13 byte, a14 Dur, a15 any, a16 *int) {
	s := sh(a0) + " " + sh(a1) + " " + sh(a2) + " " + sh(a3) + " " + sh(a4) + " " + sh(a5) + " " + sh(a6) + " " + sh(a7) + " " + sh(a8) + " " + sh(a9) + " " + sh(a10) + " " + sh(a11) + " " + sh(a12) + " " + sh(a13) + " " + sh(a14) + " " + sh(a15) + " " + sh(a16)
	rec(t.log, t.d, "M17", t.id, s)
}

func (t T) Many(v ...any) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Many", t.id, s)
}

func (t T) Marr(v ...[2]byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Marr", t.id, s)
}

func (t T) Mb(v ...byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mb", t.id, s)
}

func (t T) Mbool(a0 B, v ...B) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mbool", t.id, s)
}

func (t T) Mcx(v ...complex64) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mcx", t.id, s)
}

func (t T) Mdur(a0 Dur, v ...Dur) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mdur", t.id, s)
}

func (t T) Merr(v ...error) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Merr", t.id, s)
}

func (t T) Mf(a0 float32, v ...float64) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mf", t.id, s)
}

func (t T) Mfix(a0 byte, a1 Str, a2 B, a3 float64, a4 any) {
	s := sh(a0) + " " + sh(a1) + " " + sh(a2) + " " + sh(a3) + " " + sh(a4)
	rec(t.log, t.d, "Mfix", t.id, s)
}

func (t T) Mfn(v ...func() int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mfn", t.id, s)
}

func (t T) Mi(a0 int, v ...int64) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mi", t.id, s)
}

func (t T) Mif(v ...fmt.Stringer) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mif", t.id, s)
}

func (t T) Mm(v ...map[string]int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mm", t.id, s)
}

func (t T) Mmix(a0 uint8, a1 Str, a2 B, a3 float32, a4 *int, a5 any, v ...uint16) {
	s := sh(a0) + " " + sh(a1) + " " + sh(a2) + " " + sh(a3) + " " + sh(a4) + " " + sh(a5)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mmix", t.id, s)
}

func (t T) Mmix3(a0 uint8, a1 Str, a2 B) {
	s := sh(a0) + " " + sh(a1) + " " + sh(a2)
	rec(t.log, t.d, "Mmix3", t.id, s)
}

func (t T) Mp(v ...*int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mp", t.id, s)
}

func (t T) Mrune(a0 rune, v ...rune) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mrune", t.id, s)
}

func (t T) Ms(v ...Str) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Ms", t.id, s)
}

func (t T) Msl(v ...[]int) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Msl", t.id, s)
}

func (t T) Mst(v ...P) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mst", t.id, s)
}

func (t T) Mstr(a0 Str, a1 string, v ...string) {
	s := sh(a0) + " " + sh(a1)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(t.log, t.d, "Mstr", t.id, s)
}

func (g G[X]) M(a0 X, v ...X) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(g.log, g.d, "GM", g.id, s)
}

func (r Str) Rec(log *[]string, d chan bool, v ...byte) {
	s := ""
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(log, d, "Rec:"+string(r), 0, s)
}

func (r Str) RecS(log *[]string, d chan bool, a0 Str, v ...Str) {
	s := sh(a0)
	s += fmt.Sprint(" [", len(v), v == nil)
	for _, e := range v {
		s += " " + sh(e)
	}
	s += "]"
	rec(log, d, "RecS:"+string(r), 0, s)
}

func join(sb []string) (s string) {
	for i, x := range sb {
		if i > 0 {
			s += "|"
		}
		s += x
	}
	return
}

func show(id int, f func() string) { fmt.Printf("%04d %s\n", id, f()) }

func u0001() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(c8)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0002() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mstr(cs, "a"+cs)
		p.id = 2
	}()
	return join(sb)
}

func u0003() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mmix('b', "x"+cst, !cb, cf*2, nil, cs, cr*2)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0004() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mfn(t, nil, func() int { return 3 }, func() int { return 3 }, func() int { return 3 })
		t.id = 2
	}()
	return join(sb)
}

func u0006() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		n := 5
		defer T{id: 1, log: &sb, d: nil}.M17('a', 'b', -300, 1<<15, xr, ci+1, int64(xi), ci+1, ci+1, 1, cst, B(xi > 3), 1<<3, cf*2, 1<<3, int64(5), &n)
		xi = 99
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0007() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		defer T{id: 1, log: &sb, d: nil}.Mfn(nil, fn, func() int { return xi })
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0008() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mb(bytes3())
		e.id = 2
	}()
	return join(sb)
}

func u0009() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mmix('a'+1, "a"+"b", false, ci, nil, pn, 'z', ci+1, 9, cr*2)
		h.t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0010() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).M17(ci+1, (9), 'q', 'z', 'q', 1<<31+1, cf*2, ci, cf, cf, Str("c"), 1 < 2, cr+1, 'a'+'b'-'a', ci*1000, ci, pn)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0011() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		g.M("a" + "b" + "c")
		g.id = 2
	}()
	return join(sb)
}

func u0012() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mfn(func() int { return 3 })
	}()
	return join(sb)
}

func u0013() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: d}
		f := t.Msl
		go f(sl, sl[:1], sl[:1])
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0014() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(ci/5, (2.5), 1<<3+0.5, 1<<3+0.5)
		g.id = 2
	}()
	return join(sb)
}

func u0015() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Ms("", ("a" + "b"))
		<-d
	}()
	return join(sb)
}

func u0016() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		mkT(1, &sb, nil).Mfn(fn)
		fn = nil
	}()
	return join(sb)
}

func u0017() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi(cr-'a', ci)
		p.id = 2
	}()
	return join(sb)
}

func u0018() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfn(nil, fn, nil)
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0019() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mm(mp, mp)
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0020() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		f(2*Sec, (5), ci)
		t.id = 2
	}()
	return join(sb)
}

func u0021() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix('a'+1, ("lit"), cb && true, cf, pn, cst+"x", ci, 'z', 1<<15)
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0022() string {
	var sb []string
	func() {
		xp := P{3, 4}
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mst(P{X: 1}, P{X: 1}, xp, P{X: 1})
		m["k"] = T{id: 2, log: &sb, d: nil}
		xp.X = 99
	}()
	return join(sb)
}

func u0023() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mcx(1 << 3)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0024() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mst(P{X: 1}, P{})
		p.id = 2
	}()
	return join(sb)
}

func u0025() string {
	var sb []string
	func() {
		xi := 11
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfn(func() int { return xi }, func() int { return 3 })
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0026() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		go t.M16v(1, 'a'+1, cr*2, cr*2, 'q', 3, ci+1, cr*2, 'a'+1, 1/2.0, "a"+"b", 1 < 2 || cb, ci+1, x8, ci*1000, cr*2, 1<<15, ci)
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0027() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, cf*2)
		xs = "changed"
	}()
	return join(sb)
}

func u0028() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &T{id: 1, log: &sb, d: nil}
		p.Msl(sl)
		p.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0029() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mb('a'+ci, c8+1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0030() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mb(bytes3())
		h.t.id = 2
	}()
	return join(sb)
}

func u0031() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mp(pn, pn, pn, pn)
		e.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0032() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(true)
		g.id = 2
	}()
	return join(sb)
}

func u0033() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Ms(("lit"), "")
		e.id = 2
	}()
	return join(sb)
}

func u0034() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Msl([]int{1, 2}, sl)
		m["k"] = T{id: 2, log: &sb, d: nil}
		sl[0] = 99
	}()
	return join(sb)
}

func u0035() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mmix3
		defer f(x8, cst+"x", !cb)
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0036() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mb()
		p.id = 2
	}()
	return join(sb)
}

func u0037() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mm(map[string]int{"a": 1}, nil)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0038() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb('z' - 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0039() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Marr([...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		e.T.id = 2
	}()
	return join(sb)
}

func u0040() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mi(two())
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0041() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mm(mp, map[string]int{"a": 1})
		e.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0042() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: d}
		go p.Mb(ci, ('a' + 1), 1+c8, byte(xi))
		p.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0043() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		defer f(7, Sec*2)
		t.id = 2
	}()
	return join(sb)
}

func u0044() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mmix3(mix3())
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0045() string {
	var sb []string
	func() {
		xi := 11
		g := G[B]{id: 1, log: &sb, d: nil}
		g.M(B(xi > 3))
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0046() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(ci + 1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0047() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mcx('a'+1, 1<<3)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0048() string {
	var sb []string
	func() {
		xs := Str("xs")
		for i := 0; i < 2; i++ {
			defer xs.RecS(&sb, nil, Str("c"), cst, cs+"!")
		}
		xs = "changed"
	}()
	return join(sb)
}

func u0049() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mp(pn, nil, &n, pn)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0050() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Ms()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0051() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs)
	}()
	return join(sb)
}

func u0052() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(ci%5, 0x7f)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0053() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mm(map[string]int{"a": 1})
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0054() string {
	var sb []string
	func() {
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix('a'+1, cs, 1 < 2 || cb, cf*2, &n, Sec, 9)
		e.id = 2
		n = 99
	}()
	return join(sb)
}

func u0055() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mcx()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0056() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.M17
		go f(1<<3, 1<<3, 3, 1<<15+1, 'a'+1, 'a'+1, 'r', 'a'+1, (0.5), ci+1, cs, !true, ('r'), cf*2, ci, cst+"x", nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0057() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(cr+1, Str("c"), true, ci, ci+1)
		t.id = 2
	}()
	return join(sb)
}

func u0058() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfix(t, 0x7f, cs+"!", false, ci+1, 1 < 2)
		t.id = 2
	}()
	return join(sb)
}

func u0059() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M17(1<<3, x8, ci+1, 1<<15+1, ci, 'a'+1, -(ci), 'a'+1, cf*2, ci+cf, `raw`+"b", true, 'a'+1, 'z'-1, Sec+1, 2.5*2, pn)
		e.id = 2
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0060() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(!true, true)
		p.id = 2
	}()
	return join(sb)
}

func u0061() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, cr, 'a')
		xs = "changed"
	}()
	return join(sb)
}

func u0062() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+cs, ("a" + "b"), cst)
	}()
	return join(sb)
}

func u0063() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+"!", cs+"!")
	}()
	return join(sb)
}

func u0064() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		defer f(ci+1, Sec+1)
		t.id = 2
	}()
	return join(sb)
}

func u0065() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Marr()
		p.id = 2
	}()
	return join(sb)
}

func u0066() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.M16v(ci, 1<<3, 'a'+1, 9, 'a'+1, 3, -(ci), ci, 1<<3, cf, cs, false, -(-65), x8, Sec, 'z', ci+1)
		h.t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0067() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mf(ci+1, 1<<3+0.5, ci)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0068() string {
	var sb []string
	func() {
		x8 := byte(8)
		xf := 2.25
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].M17(-(ci), x8, -300, 'z', ci, 3, 1<<40+1, cr*2, cf*2, xf, `raw`, 1 < 2, 65, cr, 2*Sec+ci, cf, pn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		x8 = 99
		xf = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0069() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(^0&0x7f, "lit", xb, 1, 2i)
		t.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0070() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mmix3
		go f(mix3())
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0071() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1)
		g.id = 2
	}()
	return join(sb)
}

func u0072() string {
	var sb []string
	func() {
		T{id: 1, log: &sb, d: nil}.Many()
	}()
	return join(sb)
}

func u0073() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mstr
		go f(cst, cs+"?", string(rune(65)), ("lit"), cs+"?")
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0074() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, ci*2, 'z'-1, (7))
	}()
	return join(sb)
}

func u0075() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mi(len(cs)+1, int64(xi), ci)
		ts[0].id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0076() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Many(Sec, xp, 7/2, cf)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0077() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(ci, 5, -3)
		g.id = 2
	}()
	return join(sb)
}

func u0078() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mst(P{})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0079() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mstr(cs+"!", cs, "a"+"b")
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0080() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Marr([...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0081() string {
	var sb []string
	func() {
		x64 := int64(64)
		defer T{id: 1, log: &sb, d: nil}.M16v(-(ci), 'b', 1<<9, 'z', ci, 1<<31+1, x64, ci+1, ci+1, 'a', "", cs == "cs", 'a'+1, 'z'-1, 2*Sec+ci)
		x64 = 99
	}()
	return join(sb)
}

func u0082() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Msl(nil)
	}()
	return join(sb)
}

func u0083() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Many(1.0, cb && true)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0084() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mi(5, -3, x64, ci)
		p.id = 2
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0085() string {
	var sb []string
	func() {
		xp := P{3, 4}
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mst(xp, P{1, 2}, xp, P{X: 1})
		m["k"] = T{id: 2, log: &sb, d: nil}
		xp.X = 99
	}()
	return join(sb)
}

func u0086() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(P{X: 1}, P{1, 2}, xp, P{1, 2})
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0087() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl([]int{1, 2}, []int{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0088() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mcx
		f(xc, 1+2i)
		t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0089() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Merr(nil)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0090() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mst(P{X: 1}, P{1, 2})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0091() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Many(7/2.0, len(cs))
		e.id = 2
	}()
	return join(sb)
}

func u0092() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mbool(cb, cb && true)
		e.id = 2
	}()
	return join(sb)
}

func u0093() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mstr(cs+cs, "a"+cs)
		e.id = 2
	}()
	return join(sb)
}

func u0094() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(c8+1, cst+"x", (true), float64(x32), Sec)
		t.id = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0095() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Many(P{1, 2}, ci, "s")
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0096() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(1<<ci>>10, `raw`, cs == "cs", 1<<3+0.5, cf)
		t.id = 2
	}()
	return join(sb)
}

func u0097() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(('a' + 1))
		g.id = 2
	}()
	return join(sb)
}

func u0098() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Merr(nil, xe, xe, nil)
		e.T.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0099() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mb(bytes3())
		p.id = 2
	}()
	return join(sb)
}

func u0100() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, cs+cs, cs, cst)
		<-d
	}()
	return join(sb)
}

func u0101() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].M17(-2, ci+1, ci, 1<<15, ci+1, 1<<31+1, 1<<40, ci+1, ci+1, ci+1, `raw`, 1 < 2 || cb, 'a'+1, byte(xi), 2*Sec+ci, cr, &n)
		ts[1].id = 2
		k = 0
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0102() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(cf*2, 1+c8, ci*2, ci*2)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0103() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "a"+("b"+"c"), `raw`, "a"+("b"+"c"))
	}()
	return join(sb)
}

func u0104() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mstr(cs+cs, ("lit"))
		ts[0].id = 2
	}()
	return join(sb)
}

func u0105() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(('a' + 1))
		t.id = 2
	}()
	return join(sb)
}

func u0106() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(1, ci+2i, 'a'+1)
		p.id = 2
	}()
	return join(sb)
}

func u0107() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb([]byte{5, 6}...)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0108() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mbool(t, 1 < 2 || cb, 1 < 2 || cb, (true))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0109() string {
	var sb []string
	func() {
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mp(&n)
		t.id = 2
		n = 99
	}()
	return join(sb)
}

func u0110() string {
	var sb []string
	func() {
		anys := []any{1, "a", nil}
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(anys...)
		t.id = 2
		anys[0] = 99
	}()
	return join(sb)
}

func u0111() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mdur((5), ci*1000, ci, Sec, 'a'+1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0112() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xd := Dur(3)
		go mkT(1, &sb, d).M16v(1, x8, 1<<9, 1<<15, 1<<3, ci, 2.0, cr*2, cf, ci/5, cst+"x", !cb, 'a'+ci, ('a' + 1), xd, 1<<15+1, cr*2, cr*2, 'a'+1)
		x8 = 99
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0113() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: d}
		go t.Mif(nil, N(1), xn, nil)
		t.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0114() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		i.Ms(`raw`+"b", "a"+"b")
		t.id = 2
	}()
	return join(sb)
}

func u0115() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(Sec)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0116() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Marr()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0117() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mp
		defer f(pn, pn, pn, &n)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0118() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(xd, Sec)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0119() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mp(pn, nil)
		p.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0120() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer mkT(1, &sb, nil).Mmix(9, "", 1 < 2, 'a'+1, nil, xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0121() string {
	var sb []string
	func() {
		xp := P{3, 4}
		defer T{id: 1, log: &sb, d: nil}.Many(xp, ci)
		xp.X = 99
	}()
	return join(sb)
}

func u0122() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Ms("", "a"+("b"+"c"), `raw`, `raw`+"b")
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0123() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Msl(nil, sl[:1])
		p.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0124() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(`raw`+"b", ("a" + "b"), cs+"!")
		t.id = 2
	}()
	return join(sb)
}

func u0125() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix(9, cst, true, 1<<3, pn, ci, 1<<15+1, 'a'+1, 1<<15+1, 9)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0126() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: d}
		f := t.Msl
		go f(sl[:1], sl)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0127() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(nil, nil, nil, N(1))
		p.id = 2
	}()
	return join(sb)
}

func u0128() string {
	var sb []string
	func() {
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(func() int { return xi })
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
	}()
	return join(sb)
}

func u0129() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f(-(-65), cr+1)
		t.id = 2
	}()
	return join(sb)
}

func u0130() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(Sec+1, xd, ci)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0131() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mcx()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0132() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mi(two())
		e.id = 2
	}()
	return join(sb)
}

func u0133() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Ms(cs+cs, Str("c"))
		p.id = 2
	}()
	return join(sb)
}

func u0134() string {
	var sb []string
	func() {
		x64 := int64(64)
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(x64)
		g.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0135() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(0x7f, cs+cs, cb, ci/5, xp)
		t.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0136() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(mp)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0137() string {
	var sb []string
	func() {
		xs := Str("xs")
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.M17(ci+1, 9, ci, ci+1, ci+1, 'a'+1, 2.0, 3, ci/5, 1, xs, cb, 'r', 1<<3, 1<<3, (7), pn)
		p.id = 2
		xs = "changed"
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0138() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		p := &T{id: 1, log: &sb, d: d}
		go p.Mif(xn)
		p.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0139() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many('a'+1, cr+1)
		e.id = 2
	}()
	return join(sb)
}

func u0140() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Many()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0141() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: d}
		f := t.Mst
		go f(xp)
		t.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0142() string {
	var sb []string
	func() {
		xr := 'x'
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.M17(-(ci), 9, ci+1, ci+1, xr, 3, ci, 1<<63, cf, 1/2.0, cs, !cb, -(-65), 0x7f, 5, ci+cf, &n)
		h.t.id = 2
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0143() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.M16v(1, 'a'+1, ci, 1<<15+1, 'q', 1<<31, int64(xi), 1<<63+1, ci/5, cf*2, cs, false, 1<<3, ci, Sec+1, 9, 'a'+1, ci+1)
		h.t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0144() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Marr()
		p.id = 2
	}()
	return join(sb)
}

func u0145() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(7.0, cs, !cb, 'a'+1.5, cst+"x")
		t.id = 2
	}()
	return join(sb)
}

func u0146() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0147() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Mp(nil)
		t.id = 2
	}()
	return join(sb)
}

func u0148() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mbool(true, cs == "cs", true, 1 < 2 || cb)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0149() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mstr("x"+cst, string(rune(65)), string(rune(65)), ("lit"), string(rune(65)))
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0150() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(Str("s"), xs)
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0151() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(ci, cst+"x", cb, cf*2, Str("s"))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0152() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: d}
		f := t.M17
		go f(ci+1, c8, cr*2, cr*2, cr+1, 'a'+1, ci, 1<<63, 0.5, float64(x32), `raw`+"b", B(xi > 3), ci+1, ^0&0x7f, -Sec, cr+1, nil)
		t.id = 2
		xi = 99
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0153() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(+7, "a"+"b"+"c", (true), 1e3, ci+cf)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0154() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mm(nil, nil)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0155() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		defer mkT(1, &sb, nil).Mfn(func() int { return 3 }, func() int { return xi }, fn, func() int { return 3 })
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0157() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Marr([2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0158() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Merr(nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0159() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, ci, ci+1)
	}()
	return join(sb)
}

func u0160() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(nil)
		e.T.id = 2
	}()
	return join(sb)
}

func u0161() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Ms([]Str{"x", cs}...)
		h.t.id = 2
	}()
	return join(sb)
}

func u0162() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mbool(B(xi > 3), 1 < 2, xb)
		e.id = 2
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0163() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		defer mkT(1, &sb, nil).Mm(mp, mp)
		mp["k"] = 99
	}()
	return join(sb)
}

func u0164() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mf(x32)
		h.t.id = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0165() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mb(bytes3())
		ts[0].id = 2
	}()
	return join(sb)
}

func u0166() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Ms
		defer f("a"+("b"+"c"), `raw`, Str("c"))
		t.id = 2
	}()
	return join(sb)
}

func u0167() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Merr(nil)
		h.t.id = 2
	}()
	return join(sb)
}

func u0168() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, ("a" + "b"), cs)
	}()
	return join(sb)
}

func u0169() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif()
		p.id = 2
	}()
	return join(sb)
}

func u0170() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "a"+"b"+"c", ("lit"))
	}()
	return join(sb)
}

func u0172() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.Rec(&sb, d, ci*2, 7.5-0.5, ci)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0173() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mcx(xc, 1<<3)
		e.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0174() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Msl([]int{1, 2}, sl[:1], sl[:1])
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0175() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mdur((5), -Sec, 2*Sec+ci)
	}()
	return join(sb)
}

func u0176() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Ms(Str("c"), "a"+cs)
	}()
	return join(sb)
}

func u0177() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Merr(errors.New("e"), nil, xe, nil)
		e.T.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0178() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Ms("")
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0179() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mcx(xc)
		ts[1].id = 2
		k = 0
		xc = 9
	}()
	return join(sb)
}

func u0180() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix(1<<3, ("lit"), B(xi > 3), ci, &n, 'r', cr*2, ci)
		p.id = 2
		xi = 99
		n = 99
	}()
	return join(sb)
}

func u0181() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mb(7/2, +7, 'a'|1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0182() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mi(two())
	}()
	return join(sb)
}

func u0183() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb()
		t.id = 2
	}()
	return join(sb)
}

func u0184() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Many(c8+1, 7)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0185() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M('a'+1.5, xf)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0186() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		f()
		t.id = 2
	}()
	return join(sb)
}

func u0187() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		mkT(1, &sb, nil).Mp(nil, &n, pn)
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0188() string {
	var sb []string
	func() {
		xr := 'x'
		defer mkT(1, &sb, nil).Mrune('a'+ci, cr, ('r'), xr)
		xr = 'y'
	}()
	return join(sb)
}

func u0189() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 7/2, -(-1), 1<<ci>>10)
		xs = "changed"
	}()
	return join(sb)
}

func u0190() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Ms()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0191() string {
	var sb []string
	func() {
		xi := 11
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.M16v(ci, 'a'+1, -300, 'z', 3, 3, int64(xi), ci, cf*2, 1<<3+0.5, cst, 1 < 2 || cb, 'a'*1, 'a'+ci, 2*Sec+ci, ci)
		e.T.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0192() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mdur(2*Sec+ci, 5)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0193() string {
	var sb []string
	func() {
		xs := Str("xs")
		n := 5
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M17('a', 'b', -300, ci, ci+1, 'a'+1, 2.0, cr*2, ci/5, 'a', xs, ci > 3, 1<<3, 'a', 'a'+1, cb, &n)
		e.T.id = 2
		xs = "changed"
		n = 99
	}()
	return join(sb)
}

func u0194() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M16v(-(ci), 'b', 3, ci+1, 3, 'a'+1, 'r', 1<<63+1, (0.5), 2.5, cs+cs, true, 'a'+ci, cr, ci, ci+1, 'a'+1)
		e.id = 2
	}()
	return join(sb)
}

func u0195() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0196() string {
	var sb []string
	func() {
		xi := 11
		defer T{id: 1, log: &sb, d: nil}.Mfn(func() int { return xi }, nil, func() int { return 3 }, func() int { return xi })
		xi = 99
	}()
	return join(sb)
}

func u0197() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M('a')
		g.id = 2
	}()
	return join(sb)
}

func u0198() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mbool(1 < 2, 1 < 2 || cb, cb)
	}()
	return join(sb)
}

func u0199() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mstr(cs+"!", "a"+cs, xstr, cs+"?")
		m["k"] = T{id: 2, log: &sb, d: d}
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0200() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0201() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Mdur('a'+1, 2*Sec+ci, 'a'+1, 'a'+1, (5))
		p.id = 2
	}()
	return join(sb)
}

func u0202() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mi(two())
		e.T.id = 2
	}()
	return join(sb)
}

func u0203() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mfix('a'+1, Str("c"), 1 < 2 || cb, xf, 7/2.0)
		e.id = 2
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0204() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mrune('a'+1, 'r')
		p.id = 2
	}()
	return join(sb)
}

func u0205() string {
	var sb []string
	func() {
		xr := 'x'
		defer T{id: 1, log: &sb, d: nil}.M16v(1, (9), 'q', ci+1, xr, ci+1, 2.0, ci, 1, cf*2, ("a" + "b"), false, 'r', 'a'+1, -Sec, ci+1)
		xr = 'y'
	}()
	return join(sb)
}

func u0206() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mmix3(mix3())
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0207() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mif(N(1), nil)
		e.id = 2
	}()
	return join(sb)
}

func u0208() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Marr([2]byte{1, 2}, [2]byte{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0209() string {
	var sb []string
	func() {
		xb := B(true)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M16v(-2, 1<<3, 3, cr*2, 'a'+1, cr*2, -(ci), ci, cf*2, 1<<3+0.5, cs, xb, 'r', 'a'+ci, 2*Sec+ci, 'z', 'z', 1<<15)
		e.T.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0210() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.Rec(&sb, d, 'a', cf*2)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0211() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		defer f(sl)
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0212() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mcx(1 + 2i)
		e.id = 2
	}()
	return join(sb)
}

func u0213() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mcx(1+2i, ci+1)
		t.id = 2
	}()
	return join(sb)
}

func u0214() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(ci)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0215() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(1, x8, 'q', 1<<15+1, 'q', ci+1, 'a'+1, ci+1, 1/2.0, 1e3, "", 1 < 2 || cb, cr, 1<<ci>>10, ci+1, Str("s"), pn)
		ts[1].id = 2
		k = 0
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0216() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mbool(t, cs == "cs", (true))
		t.id = 2
	}()
	return join(sb)
}

func u0217() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mp(pn, &n, nil, &n)
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0218() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mbool(B(xi > 3))
		m["k"] = T{id: 2, log: &sb, d: d}
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0219() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, ci%5, ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0220() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M((true), cs == "cs")
		g.id = 2
	}()
	return join(sb)
}

func u0221() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(false)
		g.id = 2
	}()
	return join(sb)
}

func u0222() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mrune('a' + ci)
		e.id = 2
	}()
	return join(sb)
}

func u0224() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mmix3(ci, "x"+cst, B(xi > 3))
		p.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0225() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mbool((true), xb, xb)
		e.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0226() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi(5, 1<<40+1)
		p.id = 2
	}()
	return join(sb)
}

func u0227() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mmix3(c8, "lit", B(xi > 3))
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0228() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(nil)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0229() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: d}
		go T.M16v(t, 'a', 9, 'q', 'z', cr+1, ci+1, -3, 1<<63, 1, ci+1, cs, !cb, 'a'*1, 'a'|1, xd, 9, cr*2, cr*2, 1<<15)
		t.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0230() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(nil, 7, 'a'+1)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0231() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs+cs, ("a" + "b"), cs, cs)
		g.id = 2
	}()
	return join(sb)
}

func u0232() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mmix(t, 'a'+1, "lit", false, x32, &n, Str("s"), ci+1)
		t.id = 2
		x32 = 99
		n = 99
	}()
	return join(sb)
}

func u0233() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xs := Str("xs")
		n := 5
		t := T{id: 1, log: &sb, d: d}
		go t.Mmix(x8, ("a" + "b"), (true), 0.5, &n, xs, ci+1, 'z')
		t.id = 2
		x8 = 99
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0234() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mdur(Sec, ci+1, (5))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0236() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Msl(t, sl, nil, sl[:1], sl)
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0237() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mmix3(ci+1, cs+"!", (true))
		e.id = 2
	}()
	return join(sb)
}

func u0238() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(-(ci))
		g.id = 2
	}()
	return join(sb)
}

func u0239() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr(("lit"), "lit", "a"+"b", "a"+"b"+"c")
		p.id = 2
	}()
	return join(sb)
}

func u0240() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mst(P{}, P{X: 1}, P{})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0241() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[float64]{id: 1, log: &sb, d: d}
		go g.M(cf, 1, 2.5, cf*2)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0242() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Marr([2]byte{1, 2}, [...]byte{3, 4})
		p.id = 2
	}()
	return join(sb)
}

func u0243() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mf(cf*2, ci+cf, ci/5)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0244() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.M17('a'+1, x8, 3, 1<<15, 'a'+1, ci+1, cr*2, 1<<63, ci/5, 1/2.0, cs+"!", (true), 'a'+ci, x8, Sec, xs, nil)
		h.t.id = 2
		x8 = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0245() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mdur(ci+1, 1<<3, ci*1000)
	}()
	return join(sb)
}

func u0246() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer T.M17(t, -2, ci+1, -300, ci, 'q', 'a'+1, 1<<40+1, 1<<63+1, ci, 'a', "a"+cs, !cb, 1<<3, 7.0, (5), Sec, pn)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0247() string {
	var sb []string
	func() {
		n := 5
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mp(&n)
		p.id = 2
		n = 99
	}()
	return join(sb)
}

func u0249() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb()
		t.id = 2
	}()
	return join(sb)
}

func u0250() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mb([]byte("hi")...)
		h.t.id = 2
	}()
	return join(sb)
}

func u0251() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Msl(sl, nil, sl[:1], []int{1, 2})
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0252() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr(cst, string(rune(65)), cs+"?", cs+"?", cs+"?")
		p.id = 2
	}()
	return join(sb)
}

func u0253() string {
	var sb []string
	func() {
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.M17(-2, ci, 1<<9, ci, 1<<3, 1<<31, 'a'+1, ci, -cf, 2.5, ("lit"), cb, 'a'+ci, 7, 2*Sec+ci, "a"+"b", &n)
		h.t.id = 2
		n = 99
	}()
	return join(sb)
}

func u0254() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(ci+1, 'a'+1.5, 1<<3)
		g.id = 2
	}()
	return join(sb)
}

func u0255() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		n := 5
		pn := &n
		xp := P{3, 4}
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M17('a'+1, 1<<3, -300, 9, 3, 1<<31+1, 4.0/2, 1<<63+1, ci/5, ci+cf, `raw`, 1 < 2, xr, 1<<ci>>10, 2*Sec, xp, pn)
		e.id = 2
		xr = 'y'
		pn = nil
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0256() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix(ci, cs+cs, 1 < 2 || cb, cf*2, pn, Sec, 9, 'a'+1)
		h.t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0257() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, 'a'+'b'-'a', 'a', 1+c8)
	}()
	return join(sb)
}

func u0258() string {
	var sb []string
	func() {
		xf := 2.25
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(1/2.0, (2.5), xf)
		p.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0259() string {
	var sb []string
	func() {
		xs := Str("xs")
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr(xs, "a"+cs, ("lit"))
		p.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0260() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		x32 := float32(0.5)
		xr := 'x'
		t := T{id: 1, log: &sb, d: d}
		go T.M16v(t, -(ci), 1<<3, 'q', 1<<15, xr, ci, 1<<40, 1<<63+1, x32, float64(x32), ("a" + "b"), B(xi > 3), 'r', cr, 2*Sec)
		t.id = 2
		xi = 99
		x32 = 99
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0261() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix('a'|1, `raw`+"b", false, 'a'+1.5, cf)
		t.id = 2
	}()
	return join(sb)
}

func u0262() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.M16v(ci, 'b', 'a'+1, 1<<15, 'a'+1, cr*2, 'r', cr*2, -cf, cf*2, "a"+cs, cs == "cs", 1<<3, 7.5-0.5, (5), ci, cr*2, 9)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0263() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Ms("a" + "b" + "c")
		ts[0].id = 2
	}()
	return join(sb)
}

func u0264() string {
	var sb []string
	func() {
		xn := N(4)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mif(nil, xn, nil, nil)
		e.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0265() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "a"+"b", cs+cs, cst+"x")
		xs = "changed"
	}()
	return join(sb)
}

func u0266() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mf(t, 1, 1e3)
		t.id = 2
	}()
	return join(sb)
}

func u0267() string {
	var sb []string
	func() {
		xb := B(true)
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17('a', 1<<3, 'q', cr*2, 1<<3, 3, 'r', ci+1, ci+1, cf, "x"+cst, xb, 1<<3, cr+1, 5, "s", &n)
		ts[1].id = 2
		k = 0
		xb = !xb
		n = 99
	}()
	return join(sb)
}

func u0269() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M16v(1, ci, cr*2, cr*2, ci+1, 3, ci, ci, 1<<3, ci+cf, cs+"!", true, 'a'*1, ci+1, ci, ci)
		e.id = 2
	}()
	return join(sb)
}

func u0270() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix('b', "", cb && true, ci+1, pn, cr+1, 1<<15)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0271() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0273() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(cf, ci/5, cf)
		p.id = 2
	}()
	return join(sb)
}

func u0274() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(cf * 2)
		p.id = 2
	}()
	return join(sb)
}

func u0275() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mf(1<<3, ci/5, ci+1)
	}()
	return join(sb)
}

func u0277() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(`raw`, Str("c"))
		g.id = 2
	}()
	return join(sb)
}

func u0278() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mdur(-Sec, 1<<3)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0279() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go p.Mmix(c8, "", B(xi > 3), ci+1, pn, c8+1, 9, 'a'+1)
		p.id = 2
		xi = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0280() string {
	var sb []string
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mif
		defer f(nil, xn, nil)
		t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0281() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "x"+cst, ("lit"), Str("c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0282() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Mf('a' + 1)
		p.id = 2
	}()
	return join(sb)
}

func u0283() string {
	var sb []string
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mst(P{1, 2}, xp, P{}, P{})
		t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0284() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mf(ci+1, xf)
		p.id = 2
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0285() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mi(ci, cf*2)
		e.id = 2
	}()
	return join(sb)
}

func u0286() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(1<<3, ci*1000, Sec+1)
		g.id = 2
	}()
	return join(sb)
}

func u0287() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mb('z'-1, ('a' + 1), c8+1, c8+1)
		p.id = 2
	}()
	return join(sb)
}

func u0288() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mfn(fn, func() int { return 3 }, nil)
		ts[1].id = 2
		k = 0
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0289() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Ms()
		e.id = 2
	}()
	return join(sb)
}

func u0290() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mb(7.5 - 0.5)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0291() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mcx(1)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0292() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mfn(nil)
		p.id = 2
	}()
	return join(sb)
}

func u0293() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(xp)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0295() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mdur(ci*1000, 'a'+1)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0296() string {
	var sb []string
	func() {
		xi := 11
		defer Str("lit").Rec(&sb, nil, 'a', byte(xi))
		xi = 99
	}()
	return join(sb)
}

func u0297() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(&n, pn, nil)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0299() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Marr()
		e.id = 2
	}()
	return join(sb)
}

func u0300() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mstr(cst, ("lit"), xstr)
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0301() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mstr("", "a"+"b"+"c", string(rune(65)), cs+"?", string(rune(65)))
		<-d
	}()
	return join(sb)
}

func u0302() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: d}
		f := t.Msl
		go f(sl[:1], sl[:1], sl, nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0303() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mst(P{})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0304() string {
	var sb []string
	func() {
		n := 5
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mp(&n, nil)
		e.id = 2
		n = 99
	}()
	return join(sb)
}

func u0305() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M(cs+"!", cs+"!", ("lit"), "a"+("b"+"c"))
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0306() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mbool(true, 1 < 2 || cb)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0307() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Msl(nil, []int{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0308() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Ms("x" + cst)
		p.id = 2
	}()
	return join(sb)
}

func u0309() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Marr([...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2}, [...]byte{3, 4})
		<-d
	}()
	return join(sb)
}

func u0310() string {
	var sb []string
	func() {
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mp(&n)
		e.id = 2
		n = 99
	}()
	return join(sb)
}

func u0311() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Marr([2]byte{1, 2}, [...]byte{3, 4})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0312() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		g.M(Str("s"), ci+cf)
		g.id = 2
	}()
	return join(sb)
}

func u0313() string {
	var sb []string
	func() {
		x8 := byte(8)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mb(x8, 'a')
		m["k"] = T{id: 2, log: &sb, d: nil}
		x8 = 99
	}()
	return join(sb)
}

func u0314() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		f(5, (5), ci+1, -Sec, (5))
		t.id = 2
	}()
	return join(sb)
}

func u0315() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M16v(ci, 9, 1<<9, 9, 3, 1<<31, cr*2, 1<<63, 1/2.0, 1/2.0, "lit", 1 < 2 || cb, cr, c8, ci, 'a'+1, ci+1, ci, cr*2)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0316() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mb
		defer f(bytes3())
		t.id = 2
	}()
	return join(sb)
}

func u0317() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f(1<<3, cr+1, 65)
		t.id = 2
	}()
	return join(sb)
}

func u0318() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl([]int{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0319() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mstr("a"+("b"+"c"), "a"+"b"+"c", "a"+"b"+"c")
		h.t.id = 2
	}()
	return join(sb)
}

func u0320() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mst(P{}, P{1, 2}, P{X: 1})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0321() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mb()
		e.id = 2
	}()
	return join(sb)
}

func u0322() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mf(t, -cf, ci+1)
		t.id = 2
	}()
	return join(sb)
}

func u0323() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Many()
	}()
	return join(sb)
}

func u0324() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfn(t, nil, func() int { return 3 })
		t.id = 2
	}()
	return join(sb)
}

func u0325() string {
	var sb []string
	func() {
		strs := []Str{"p", "q"}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Ms(strs...)
		h.t.id = 2
		strs[0] = "changed"
	}()
	return join(sb)
}

func u0326() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Msl([]int{1, 2})
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0327() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		T.M17(t, 1<<3, 'a'+1, 1<<9, 'a'+1, 'a'+1, 3, 5, 1<<63+1, x32, ci+cf, "x"+cst, cs == "cs", cr, ^0&0x7f, 'a'+1, cst, nil)
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0328() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mf(ci/5, (2.5), float64(x32), (2.5))
		h.t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0329() string {
	var sb []string
	func() {
		x8 := byte(8)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix3(x8, cst, cs == "cs")
		ts[0].id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0330() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mdur(Sec+1, Sec)
		p.id = 2
	}()
	return join(sb)
}

func u0331() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mmix3(mix3())
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0332() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mcx(1 + 2i)
		p.id = 2
	}()
	return join(sb)
}

func u0333() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		defer f(cr + 1)
		t.id = 2
	}()
	return join(sb)
}

func u0334() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		p := &T{id: 1, log: &sb, d: d}
		go (*p).M17(ci, (9), 'a'+1, cr*2, ci, 1<<31, cr*2, ci, 0.5, 2.5, "x"+cst, (true), ci+1, ('a' + 1), xd, "a"+"b", nil)
		p.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0335() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mf(0.5, 'a', cf*2, ci+1, ci+1)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0336() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mmix(9, `raw`+"b", B(xi > 3), ci, pn, (7))
		p.id = 2
		xi = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0338() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mmix3(mix3())
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0339() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(cf * 2)
		g.id = 2
	}()
	return join(sb)
}

func u0340() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(nil, mp, nil, map[string]int{"a": 1})
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0341() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Marr([...]byte{3, 4})
		h.t.id = 2
	}()
	return join(sb)
}

func u0342() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl()
		h.t.id = 2
	}()
	return join(sb)
}

func u0343() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mfix(+7, `raw`, !cb, 1e3, nil)
		h.t.id = 2
	}()
	return join(sb)
}

func u0344() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mif()
		p.id = 2
	}()
	return join(sb)
}

func u0345() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(`raw`+"b", cs+"!", cs, cs)
		g.id = 2
	}()
	return join(sb)
}

func u0346() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, `raw`+"b")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0347() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mdur(ci, xd)
		h.t.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0348() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Msl([]int{1, 2}, nil)
		p.id = 2
	}()
	return join(sb)
}

func u0349() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(ci * 2)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0350() string {
	var sb []string
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfn(func() int { return xi })
		p.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0351() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mif()
		p.id = 2
	}()
	return join(sb)
}

func u0352() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mst(P{})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0353() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(ci+1, 1e3, 1<<3, xf)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0354() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Many(struct{}{}, ci)
	}()
	return join(sb)
}

func u0355() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mb()
		p.id = 2
	}()
	return join(sb)
}

func u0356() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mb()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0357() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Msl(sl[:1])
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0358() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0359() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mf(1/2.0, float64(x32))
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0360() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mcx()
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0361() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mmix(t, 'b', cs+"!", ci > 3, cf, nil, cst+"x")
		t.id = 2
	}()
	return join(sb)
}

func u0362() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mi
		f('a'+1, 4.0/2)
		t.id = 2
	}()
	return join(sb)
}

func u0363() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mif(nil, N(1), nil)
		h.t.id = 2
	}()
	return join(sb)
}

func u0364() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mdur(ci, ci, (5), 2*Sec)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0365() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mfn(func() int { return xi })
		h.t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0366() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(0x7f, cs+"!", 1 < 2 || cb, cf*2, 2.5*2)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0367() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Mif(nil)
		e.T.id = 2
	}()
	return join(sb)
}

func u0368() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0369() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mst(xp)
		h.t.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0370() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M16v(-2, ci, 'q', 9, ci+1, ci+1, cf*2, 3, cf*2, ci+cf, "x"+cst, cs == "cs", ci+1, ci+1, 1<<3, 1<<15, 1<<15+1)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0371() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mf(-cf, 1e3, cf*2)
		<-d
	}()
	return join(sb)
}

func u0372() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		g.M(2*Sec+ci, xd, xd)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0373() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		xr := 'x'
		xd := Dur(3)
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].M17(ci+1, 'b', 'a'+1, 1<<15+1, xr, 'a'+1, cf*2, 3, x32, cf*2, ("a" + "b"), (true), xr, ci%5, xd, true, pn)
		ts[1].id = 2
		k = 0
		x32 = 99
		xr = 'y'
		xd = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0374() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mcx(ci + 1)
		e.id = 2
	}()
	return join(sb)
}

func u0375() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mf(t, 0.5, cf)
		t.id = 2
	}()
	return join(sb)
}

func u0376() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0377() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Many(cs, 2.5*2)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0378() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr([2]byte{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0379() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mm()
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0380() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		strs := []Str{"p", "q"}
		p := &T{id: 1, log: &sb, d: d}
		go p.Ms(strs...)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0381() string {
	var sb []string
	func() {
		xr := 'x'
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mrune(xr, 65, cr+1)
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0382() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mb(bytes3())
		h.t.id = 2
	}()
	return join(sb)
}

func u0383() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mfix(^0&0x7f, ("lit"), 1 < 2 || cb, ci, cr+1)
		<-d
	}()
	return join(sb)
}

func u0384() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mfn(nil, func() int { return 3 }, fn)
		ts[1].id = 2
		k = 0
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0385() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		g.M(cf)
		g.id = 2
	}()
	return join(sb)
}

func u0386() string {
	var sb []string
	func() {
		xd := Dur(3)
		defer mkT(1, &sb, nil).Mdur(xd)
		xd = 99
	}()
	return join(sb)
}

func u0387() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Many("a"+"b", nil)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0388() string {
	var sb []string
	func() {
		n := 5
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix(1<<3, `raw`+"b", cb, 1<<3, &n, "s", 'z')
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
	}()
	return join(sb)
}

func u0389() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix((9), "", !true, 0.5, nil, ci+cf, 'a'+1, cr*2)
		p.id = 2
	}()
	return join(sb)
}

func u0390() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mb()
		e.id = 2
	}()
	return join(sb)
}

func u0391() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mstr
		defer f("", string(rune(65)))
		t.id = 2
	}()
	return join(sb)
}

func u0392() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Marr([2]byte{1, 2}, [2]byte{1, 2}, [...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0393() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0394() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		mkT(1, &sb, nil).Mp(&n, &n, pn)
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0395() string {
	var sb []string
	func() {
		n := 5
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mp(&n)
		e.T.id = 2
		n = 99
	}()
	return join(sb)
}

func u0396() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mrune('a' + ci)
	}()
	return join(sb)
}

func u0397() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mm(nil, nil, mp, nil)
		e.T.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0398() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mfix(c8+1, ("a" + "b"), B(xi > 3), 'a'+1.5, 7/2)
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0399() string {
	var sb []string
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mbool(t, xb)
		t.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0400() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Many('r')
	}()
	return join(sb)
}

func u0401() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf('a'+1, 1/2.0, (2.5))
		p.id = 2
	}()
	return join(sb)
}

func u0402() string {
	var sb []string
	func() {
		xs := Str("xs")
		xs.Rec(&sb, nil, 0x7f, 1<<3)
		xs = "changed"
	}()
	return join(sb)
}

func u0403() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(1, 'a'+1, 1<<3, xc)
		p.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0404() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		go T.Mb(t, x8, cf*2, c8)
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0405() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(cs == "cs")
		p.id = 2
	}()
	return join(sb)
}

func u0406() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1/2.0, ci+cf)
		g.id = 2
	}()
	return join(sb)
}

func u0407() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mdur(2*Sec, Sec+1, ci+1, 'a'+1)
	}()
	return join(sb)
}

func u0408() string {
	var sb []string
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mst(t, xp)
		t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0409() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mcx(ci+1, 2i)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0410() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mmix
		defer f('b', "a"+"b", false, ci+1, nil, c8+1, ci+1)
		t.id = 2
	}()
	return join(sb)
}

func u0411() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "x"+cst, ("a" + "b"))
	}()
	return join(sb)
}

func u0412() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mcx(ci + 2i)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0413() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mmix(ci, `raw`+"b", B(xi > 3), 1, pn, 1.0, cr*2, 'a'+1, 1<<15+1)
		p.id = 2
		xi = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0414() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mrune(ci+1, cr+1)
		t.id = 2
	}()
	return join(sb)
}

func u0415() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mfix(^0&0x7f, "x"+cst, ci > 3, 1, 2i)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0416() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, "", "x"+cst, "a"+("b"+"c"))
		<-d
	}()
	return join(sb)
}

func u0417() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mrune(-(-65), -(-65), 65)
	}()
	return join(sb)
}

func u0418() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Marr([2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2}, [...]byte{3, 4})
		e.id = 2
	}()
	return join(sb)
}

func u0419() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mm(map[string]int{"a": 1})
		e.id = 2
	}()
	return join(sb)
}

func u0420() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Msl(nil, sl[:1], sl)
		ts[0].id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0421() string {
	var sb []string
	func() {
		xs := Str("xs")
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix('b', "lit", (true), cf, &n, xs, ci+1)
		e.id = 2
		xs = "changed"
		n = 99
	}()
	return join(sb)
}

func u0422() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mbool(ci > 3, cb, !true, ci > 3, ci > 3)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0423() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xb := B(true)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M17(ci+1, x8, ci, 'z', 1<<3, 1<<31, cr*2, 1<<63, ci+1, 'a'+1.5, "a"+"b", xb, 'a'+ci, c8+1, 1<<3, x8, nil)
		e.id = 2
		x8 = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0424() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, ("lit"), cst+"x", "a"+("b"+"c"))
	}()
	return join(sb)
}

func u0425() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mdur(ci+1, Sec+1)
	}()
	return join(sb)
}

func u0426() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cst, "x"+cst, cst+"x")
		g.id = 2
	}()
	return join(sb)
}

func u0427() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Merr(nil, errors.New("e"))
		e.id = 2
	}()
	return join(sb)
}

func u0428() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Merr(errors.New("e"), nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0429() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, Str("c"), cst, ("lit"))
	}()
	return join(sb)
}

func u0430() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(c8, 'a'|1)
		g.id = 2
	}()
	return join(sb)
}

func u0431() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Mi(two())
		t.id = 2
	}()
	return join(sb)
}

func u0432() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mbool
		f(true, 1 < 2, !cb, ci > 3)
		t.id = 2
	}()
	return join(sb)
}

func u0433() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.M16v
		defer f(1, c8, 1<<9, ci+1, 1<<3, 1<<31, 4.0/2, 1<<63, 0.5, 1<<3+0.5, ("a" + "b"), 1 < 2 || cb, 1<<3, 7.0, 'a'+1, ci+1)
		t.id = 2
	}()
	return join(sb)
}

func u0434() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mfn(fn, fn)
		p.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0435() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "a"+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0436() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mif
		go f(nil, N(1))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0437() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mstr(`raw`+"b", "a"+"b", cs)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0438() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(4.0 / 2)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0439() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Msl(sl, sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0440() string {
	var sb []string
	func() {
		xn := N(4)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mif(xn, N(1))
		e.T.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0441() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(ci)
		g.id = 2
	}()
	return join(sb)
}

func u0442() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mfn(fn)
		e.id = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0443() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M16v('a'+1, 9, ci, ci+1, 'a'+1, 1<<31+1, 'r', 1<<63+1, cf*2, 'a', cst+"x", cb && true, ('r'), 'a'+1, 'a'+1, ci, 'z')
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0444() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mrune(-(-65), cr)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0445() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		for i := 0; i < 2; i++ {
			defer m["k"].Mi(i, 'a'+1)
		}
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0446() string {
	var sb []string
	func() {
		xn := N(4)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(N(1), xn)
		p.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0447() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		defer mkT(1, &sb, nil).Merr(xe, xe)
		xe = nil
	}()
	return join(sb)
}

func u0448() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mp(&n, nil, pn, nil)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0449() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		go T{id: 1, log: &sb, d: d}.Mstr(cs+cs, "a"+"b"+"c", xstr, cs+"?", cs, "a"+"b")
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0450() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfix
		defer f(ci%5, "a"+"b"+"c", cs == "cs", cf, 1+2i)
		t.id = 2
	}()
	return join(sb)
}

func u0451() string {
	var sb []string
	func() {
		x8 := byte(8)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mfix(x8, cs, cb, 1, 1.0)
		h.t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0452() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfix(ci, cs, true, (2.5), cf)
		e.id = 2
	}()
	return join(sb)
}

func u0453() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.M17(-2, x8, 3, 1<<15, 'q', cr*2, 5, 3, 1/2.0, cf*2, cs+cs, !true, 'a'+1, ci+1, ci, true, &n)
		h.t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0454() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Merr(nil, nil)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0455() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Many(t, 2i)
		t.id = 2
	}()
	return join(sb)
}

func u0456() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mf
		defer f(ci/5, 1, ci+cf, ci)
		t.id = 2
	}()
	return join(sb)
}

func u0457() string {
	var sb []string
	func() {
		xr := 'x'
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		f := t.M17
		defer f('a'+1, ci, -300, ci+1, xr, cr*2, 'r', 3, 0.5, ci/5, cs, true, ('r'), 1<<3, 2*Sec, N(2), pn)
		t.id = 2
		xr = 'y'
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0458() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		go mkT(1, &sb, d).Mfn(func() int { return 3 }, fn)
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0459() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Msl(sl[:1], sl[:1], sl[:1], nil)
		ts[0].id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0460() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mbool(true, 1 < 2, B(xi > 3), !true)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0461() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0462() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Msl(sl[:1], nil, nil)
		p.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0463() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		g.M('a')
		g.id = 2
	}()
	return join(sb)
}

func u0464() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mmix3(mix3())
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0465() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mb(('a' + 1))
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0466() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.Rec(&sb, d)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0467() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(7/2, "a"+"b")
		g.id = 2
	}()
	return join(sb)
}

func u0468() string {
	var sb []string
	func() {
		xb := B(true)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfix(c8, cs, xb, 'a'+1.5, cst+"x")
		p.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0469() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mdur((5))
		ts[0].id = 2
	}()
	return join(sb)
}

func u0470() string {
	var sb []string
	func() {
		xd := Dur(3)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(xd, xd)
		h.t.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0471() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		f := t.Mp
		go f(pn)
		t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0472() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Marr([...]byte{3, 4})
		e.id = 2
	}()
	return join(sb)
}

func u0473() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xs := Str("xs")
		go T{id: 1, log: &sb, d: d}.M17('a'+1, c8, 1<<9, 1<<15, 'q', 1<<31, 'a'+1, ci+1, 1/2.0, 1e3, xs, ci > 3, 'r', x8, ci+1, cs, nil)
		x8 = 99
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0474() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb((7), ('a' + 1), 'a'+ci, ci+1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0475() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		go t.M17(ci, c8, cr*2, ci, 1<<3, ci, int64(xi), 1<<63+1, (0.5), cf, cs+cs, !cb, ('r'), cr, 'a'+1, "s", nil)
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0476() string {
	var sb []string
	func() {
		xs := Str("xs")
		xs.RecS(&sb, nil, "a"+cs, "a"+("b"+"c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0477() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mstr(`raw`+"b", "a"+"b", cs+"?", cs, "a"+"b", "a"+cs)
	}()
	return join(sb)
}

func u0478() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mdur((5), 5)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0480() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mif()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0481() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, cs)
		<-d
	}()
	return join(sb)
}

func u0482() string {
	var sb []string
	func() {
		cst.Rec(&sb, nil, 1<<ci>>10, 7.5-0.5, 1<<3)
	}()
	return join(sb)
}

func u0483() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Ms
		f("", ("a" + "b"), "")
		t.id = 2
	}()
	return join(sb)
}

func u0484() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mmix(9, "a"+"b"+"c", ci > 3, -cf, &n, cst, ci+1, ci)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0485() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Marr()
		e.id = 2
	}()
	return join(sb)
}

func u0486() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mi('r', 2.0, cr*2)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0487() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mmix3
		defer f(ci, cs+cs, 1 < 2 || cb)
		t.id = 2
	}()
	return join(sb)
}

func u0488() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xb := B(true)
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mmix(9, `raw`+"b", B(xi > 3), 0.5, &n, xb, 9)
		e.id = 2
		xi = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0489() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M16v(-2, c8, ci+1, ci, ci, ci, 'a'+1, cr*2, ci+1, 1<<3+0.5, "x"+cst, false, 'r', 'a'+ci, 1<<3, 'z', 1<<15)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0490() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		f(cb && true, len(cs))
		t.id = 2
	}()
	return join(sb)
}

func u0491() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Merr(errors.New("e"), xe, errors.New("e"), xe)
		h.t.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0492() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		g := G[float64]{id: 1, log: &sb, d: nil}
		for i := 0; i < 2; i++ {
			defer g.M(1<<3, float64(x32), 'a'+1.5)
		}
		g.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0493() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mrune(('r'), 1<<3, 'a'+1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0494() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many((7), 'r', ci+cf)
		p.id = 2
	}()
	return join(sb)
}

func u0495() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mb('a'+'b'-'a', ci*2, ci+1)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0496() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		go T{id: 1, log: &sb, d: d}.M16v(1, 1<<3, 'q', 'a'+1, xr, 1<<31+1, -3, ci, cf, ci/5, ("a" + "b"), !true, cr, c8+1, ci+1, 'z', 1<<15+1, cr*2, ci)
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0497() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		g.M(cr+1, cf*2)
		g.id = 2
	}()
	return join(sb)
}

func u0498() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix3((9), `raw`+"b", cb && true)
		p.id = 2
	}()
	return join(sb)
}

func u0499() string {
	var sb []string
	func() {
		x8 := byte(8)
		xb := B(true)
		defer mkT(1, &sb, nil).Mfix(x8, cs+cs, xb, cf*2, 2i)
		x8 = 99
		xb = !xb
	}()
	return join(sb)
}

func u0500() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(2.5)
		g.id = 2
	}()
	return join(sb)
}

func u0501() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mstr("a"+("b"+"c"), ("lit"), "a"+"b"+"c")
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0502() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(cf*2, cf)
		g.id = 2
	}()
	return join(sb)
}

func u0503() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go T{id: 1, log: &sb, d: d}.Mfix(ci%5, cs, !cb, 1<<3, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0504() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mm(map[string]int{"a": 1}, mp, mp, mp)
		e.T.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0505() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mmix3(mix3())
		<-d
	}()
	return join(sb)
}

func u0506() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr("x"+cst, "a"+cs, "a"+cs, ("lit"))
		p.id = 2
	}()
	return join(sb)
}

func u0507() string {
	var sb []string
	func() {
		xn := N(4)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mif(xn)
		ts[1].id = 2
		k = 0
		xn = 99
	}()
	return join(sb)
}

func u0508() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xstr := "xstr"
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mi(len(xstr), int64(xi), 1<<40+1)
		e.T.id = 2
		xi = 99
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0509() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "", cs, "a"+"b"+"c")
	}()
	return join(sb)
}

func u0510() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Merr()
	}()
	return join(sb)
}

func u0511() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn(fn, func() int { return xi })
		e.id = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0512() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		defer mkT(1, &sb, nil).Merr(errors.New("e"), xe)
		xe = nil
	}()
	return join(sb)
}

func u0513() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl([]int{1, 2})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0514() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(Sec+1, 'a'+1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0515() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: d}
		go T.Mm(t, nil, mp)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0516() string {
	var sb []string
	func() {
		xi := 11
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfix((7), ("lit"), B(xi > 3), 1<<3, len(cs))
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0517() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(cf*2, 2.0, 2.0)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0518() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(ci, 0x7f, cf*2)
		t.id = 2
	}()
	return join(sb)
}

func u0519() string {
	var sb []string
	func() {
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mdur((5), 5, (5), xd)
		ts[0].id = 2
		xd = 99
	}()
	return join(sb)
}

func u0520() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfn()
		p.id = 2
	}()
	return join(sb)
}

func u0521() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mmix(c8, cs, true, 1, nil, 1<<3, 'a'+1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0522() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.M16v('a'+1, (9), 3, 'a'+1, xr, 1<<31, 2.0, ci+1, 1<<3, ci+1, ("a" + "b"), ci > 3, -(-65), 7.5-0.5, 'a'+1, ci, 'z')
		e.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0523() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mdur(2*Sec, Sec, ci*1000)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0524() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mst(P{})
	}()
	return join(sb)
}

func u0525() string {
	var sb []string
	func() {
		xi := 11
		defer mkT(1, &sb, nil).Mfn(func() int { return xi }, func() int { return 3 })
		xi = 99
	}()
	return join(sb)
}

func u0526() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mi(len(cs)+1, -(ci))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0527() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mp()
		t.id = 2
	}()
	return join(sb)
}

func u0528() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many([]int{1}, cr)
		t.id = 2
	}()
	return join(sb)
}

func u0529() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mstr(cs+"!", cs, "lit", ("lit"), ("lit"), xstr)
		e.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0530() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfix
		defer f(c8+1, cst, cb, 1, "a"+"b")
		t.id = 2
	}()
	return join(sb)
}

func u0531() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 'a'+ci, c8+1)
	}()
	return join(sb)
}

func u0532() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mcx(ci + 2i)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0533() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+"!")
	}()
	return join(sb)
}

func u0534() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix(x8, cs, cb, ci, nil, 7/2)
		e.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0535() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mb(7 / 2)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0536() string {
	var sb []string
	func() {
		xi := 11
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].M16v(-2, (9), ci, 'a'+1, cr+1, 1<<31+1, int64(xi), 1<<63, 0.5, 1e3, "", false, ci+1, ci+1, ci, ci+1, 'z')
		ts[0].id = 2
		xi = 99
	}()
	return join(sb)
}

func u0537() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix3((9), cst+"x", false)
		h.t.id = 2
	}()
	return join(sb)
}

func u0538() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Merr(nil, errors.New("e"), errors.New("e"))
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0539() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfix(t, 1<<3, "a"+("b"+"c"), B(xi > 3), ci+1, (7))
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0540() string {
	var sb []string
	func() {
		xi := 11
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mbool(B(xi > 3), cb)
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0541() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mmix3(9, cs, cb)
	}()
	return join(sb)
}

func u0542() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mi
		for i := 0; i < 2; i++ {
			defer f('a'+1, -3, 2.0)
		}
		t.id = 2
	}()
	return join(sb)
}

func u0543() string {
	var sb []string
	func() {
		strs := []Str{"p", "q"}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Ms(strs...)
		p.id = 2
		strs[0] = "changed"
	}()
	return join(sb)
}

func u0544() string {
	var sb []string
	func() {
		xi := 11
		defer mkT(1, &sb, nil).Mb('a', 'a'+1, byte(xi))
		xi = 99
	}()
	return join(sb)
}

func u0545() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(byte(xi), 1<<ci>>10, byte(xi), cf*2)
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0547() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mi(ci, 'a'+1, -(ci))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0548() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs, "lit")
		g.id = 2
	}()
	return join(sb)
}

func u0549() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Mdur(ci, ci)
		t.id = 2
	}()
	return join(sb)
}

func u0550() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mstr("lit", "a"+"b"+"c", ("lit"), cs)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0551() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mmix3('b', cs+cs, 1 < 2 || cb)
		<-d
	}()
	return join(sb)
}

func u0552() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf('a'+1, (2.5))
		e.id = 2
	}()
	return join(sb)
}

func u0553() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mmix('b', cst, false, ci/5, pn, true, ci)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0554() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many(Str("s"), 7)
		e.id = 2
	}()
	return join(sb)
}

func u0555() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mmix3(ci, cs+cs, 1 < 2 || cb)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0556() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mrune(65, ('r'), cr+1, ci+1, 65)
	}()
	return join(sb)
}

func u0557() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(Sec+1, Sec, xd)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0558() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mif(nil)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0559() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Marr([...]byte{3, 4})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0560() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many(P{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0561() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0562() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		go t.Mmix3(x8, Str("c"), !true)
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0563() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mstr(`raw`+"b", "lit", "a"+"b", "lit")
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0564() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(7.0, "", cb, 'a', 1.0)
		e.id = 2
	}()
	return join(sb)
}

func u0565() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M((true))
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0566() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mcx(xc)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xc = 9
	}()
	return join(sb)
}

func u0567() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Many(true)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0568() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cst, "a"+"b", "a"+"b"+"c")
		xs = "changed"
	}()
	return join(sb)
}

func u0569() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, cr, 'a'+'b'-'a', ('a' + 1))
		xs = "changed"
	}()
	return join(sb)
}

func u0570() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Msl(nil)
	}()
	return join(sb)
}

func u0571() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mf(0.5, ci+1, 2.5)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0572() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Merr(errors.New("e"))
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0573() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mm()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0574() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		p := &T{id: 1, log: &sb, d: d}
		go p.Mif(xn)
		p.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0575() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer T{id: 1, log: &sb, d: nil}.Many(c8+1, xs, cs, 'a'+1)
		xs = "changed"
	}()
	return join(sb)
}

func u0576() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Marr([...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2})
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0577() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer Str("lit").RecS(&sb, nil, xs, `raw`)
		xs = "changed"
	}()
	return join(sb)
}

func u0578() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "a"+"b")
	}()
	return join(sb)
}

func u0579() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mbool(!true, B(xi > 3), cs == "cs", cs == "cs", 1 < 2)
		e.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0580() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mrune(-(-65), xr, 65)
		e.T.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0581() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mbool((true), false, 1 < 2)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0582() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mdur(ci+1, 2*Sec+ci, 'a'+1)
		t.id = 2
	}()
	return join(sb)
}

func u0583() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(Sec, nil, 7/2)
		t.id = 2
	}()
	return join(sb)
}

func u0584() string {
	var sb []string
	func() {
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mp(&n, nil)
		h.t.id = 2
		n = 99
	}()
	return join(sb)
}

func u0585() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf(1/2.0, cf)
		e.id = 2
	}()
	return join(sb)
}

func u0586() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		defer f()
		t.id = 2
	}()
	return join(sb)
}

func u0587() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mmix3('b', "a"+"b", cb && true)
		e.id = 2
	}()
	return join(sb)
}

func u0588() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mfn(nil)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0589() string {
	var sb []string
	func() {
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mdur(xd, Sec, 'a'+1, 5, xd)
		ts[0].id = 2
		xd = 99
	}()
	return join(sb)
}

func u0590() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M('a', 'a', ci, 1)
		g.id = 2
	}()
	return join(sb)
}

func u0591() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, nil, nil)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0592() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mcx(1 + 2i)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0593() string {
	var sb []string
	func() {
		xs := Str("xs")
		xstr := "xstr"
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mstr(xs, xstr, "a"+"b"+"c")
		m["k"] = T{id: 2, log: &sb, d: nil}
		xs = "changed"
		xstr = "changed"
	}()
	return join(sb)
}

func u0594() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: d}
		go t.M17(ci, ci, 3, cr*2, 'q', 1<<31, int64(xi), 1<<63, cf*2, cf, "a"+"b", false, cr, ci%5, xd, 7, nil)
		t.id = 2
		xi = 99
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0595() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mdur(ci*1000, Sec)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0596() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mbool(ci > 3, false)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0598() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 0x7f)
		xs = "changed"
	}()
	return join(sb)
}

func u0599() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(nil, xs, "a"+cs, 'a'+1)
		t.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0600() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(2*Sec+ci, Sec+1)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0601() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mb([]byte{5, 6}...)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0602() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(-3)
		g.id = 2
	}()
	return join(sb)
}

func u0603() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mbool(1 < 2, cb && true, true, cs == "cs")
		e.id = 2
	}()
	return join(sb)
}

func u0604() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(2.5, 1<<3, cb && true)
		g.id = 2
	}()
	return join(sb)
}

func u0605() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mm(nil, nil, map[string]int{"a": 1}, nil)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0606() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(9, cst, cb && true)
		e.T.id = 2
	}()
	return join(sb)
}

func u0607() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mi(ci+1, 'a'+1, ci+1, 4.0/2, x64)
		m["k"] = T{id: 2, log: &sb, d: d}
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0608() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, ("a" + "b"), "a"+cs, `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0609() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		n := 5
		p := &T{id: 1, log: &sb, d: d}
		go (*p).M17('a', ci, cr*2, 1<<15, 1<<3, ci, int64(xi), 1<<63+1, ci/5, cf*2, ("a" + "b"), (true), 'a'+1, 7, 1<<3, 'a'+1.0, &n)
		p.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0610() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mfn(nil, fn)
		ts[0].id = 2
		fn = nil
	}()
	return join(sb)
}

func u0611() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, ('a' + 1))
	}()
	return join(sb)
}

func u0612() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Merr(errors.New("e"))
		p.id = 2
	}()
	return join(sb)
}

func u0613() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mb(bytes3())
		ts[0].id = 2
	}()
	return join(sb)
}

func u0614() string {
	var sb []string
	func() {
		xi := 11
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(B(xi > 3), 1 < 2 || cb)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0615() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		n := 5
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.M17(1, x8, ci+1, 1<<15, cr+1, 'a'+1, 'r', cr*2, cf*2, ci/5, cs+"!", !cb, ('r'), 'a'+'b'-'a', 5, "s", &n)
		e.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0616() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(-(ci), ci+1, 1<<40+1, 1<<40)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0617() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(1 < 2, Sec, x8, true)
		g.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0618() string {
	var sb []string
	func() {
		xp := P{3, 4}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mst(xp)
		p.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0619() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cs+cs, cs+cs, cst)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0620() string {
	var sb []string
	func() {
		xf := 2.25
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].M17(1<<3, 1<<3, 'q', 'z', ci, cr*2, ci+1, ci+1, 'a'+1, xf, "a"+"b"+"c", !true, -(-65), 1+c8, (5), 1+2i, nil)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xf = 99
	}()
	return join(sb)
}

func u0621() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(cr*2, 2.0)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0622() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, `raw`)
	}()
	return join(sb)
}

func u0623() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix3(mix3())
		p.id = 2
	}()
	return join(sb)
}

func u0624() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(true, 'a'+1, 7)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0625() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Merr()
	}()
	return join(sb)
}

func u0626() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mi(xi, 5, 4.0/2, cr*2, cr*2)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0627() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f(-(-65), 'r')
		t.id = 2
	}()
	return join(sb)
}

func u0628() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(cs, Sec*2)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0629() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(pn, nil, &n)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0630() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mrune(1<<3, 'a'+ci)
		h.t.id = 2
	}()
	return join(sb)
}

func u0631() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0632() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+cs, "a"+"b")
	}()
	return join(sb)
}

func u0633() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Ms(`raw` + "b")
		p.id = 2
	}()
	return join(sb)
}

func u0634() string {
	var sb []string
	func() {
		xb := B(true)
		n := 5
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M17(1, ci, 3, 9, 'a'+1, 3, 1<<40, ci, cf, ci+1, Str("c"), xb, -(-65), 'a'+1, -Sec, true, &n)
		e.id = 2
		xb = !xb
		n = 99
	}()
	return join(sb)
}

func u0635() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		f := t.M17
		defer f('a'+1, 9, 'a'+1, 9, ci+1, ci+1, 'a'+1, 1<<63, 1<<3, 'a', cs, 1 < 2 || cb, cr+1, +7, ci*1000, ci+1, pn)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0636() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0637() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfix(7.0, ("a" + "b"), !cb, 'a', 1<<3)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0638() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		i64s := []int64{7, 8}
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mi(-1, i64s...)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0639() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mdur('a'+1, 2*Sec)
		e.id = 2
	}()
	return join(sb)
}

func u0640() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cs)
		xs = "changed"
	}()
	return join(sb)
}

func u0641() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Many(Sec * 2)
		h.t.id = 2
	}()
	return join(sb)
}

func u0642() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mrune('a'+1, 'a'+1)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0643() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mst(xp, P{1, 2})
		p.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0644() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Many()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0645() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 0x7f, 7)
		<-d
	}()
	return join(sb)
}

func u0646() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs, cs, `raw`)
		g.id = 2
	}()
	return join(sb)
}

func u0647() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('a'+ci, 'a'*1)
		e.id = 2
	}()
	return join(sb)
}

func u0648() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(true, 'a'+1, P{1, 2}, 7/2.0)
		g.id = 2
	}()
	return join(sb)
}

func u0649() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mstr
		defer f("a"+"b"+"c", "a"+cs, ("lit"))
		t.id = 2
	}()
	return join(sb)
}

func u0650() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(bytes3())
		p.id = 2
	}()
	return join(sb)
}

func u0651() string {
	var sb []string
	func() {
		Str("lit").Rec(&sb, nil, 'a'+ci)
	}()
	return join(sb)
}

func u0652() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mstr(cst, cs, string(rune(65)))
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0653() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, nil, nil)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0654() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: d}
		go T.Mstr(t, "x"+cst, xstr)
		t.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0655() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		go T{id: 1, log: &sb, d: d}.Mdur(1<<3, ci, xd, -Sec, Sec)
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0656() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Mfn()
		t.id = 2
	}()
	return join(sb)
}

func u0657() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		go T{id: 1, log: &sb, d: d}.Merr(xe, errors.New("e"), xe)
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0659() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mdur('a'+1, 2*Sec+ci, ci*1000)
		p.id = 2
	}()
	return join(sb)
}

func u0660() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(-cf, (2.5), ci, 1)
		p.id = 2
	}()
	return join(sb)
}

func u0661() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mfix(c8+1, cst, (true), 1e3, 1 < 2)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0662() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mi('a' + 1)
	}()
	return join(sb)
}

func u0663() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(xc, 1<<3, ci+2i)
		e.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0664() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Marr([...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2})
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0665() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mcx(1, ci+2i)
	}()
	return join(sb)
}

func u0666() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Merr()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0667() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Many(1.0, "a"+cs, 'a'+1, nil)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0668() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(cr + 1)
		t.id = 2
	}()
	return join(sb)
}

func u0669() string {
	var sb []string
	func() {
		xb := B(true)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix3('b', "x"+cst, xb)
		h.t.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0670() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Marr([2]byte{1, 2}, [2]byte{1, 2}, [...]byte{3, 4}, [2]byte{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0671() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		for i := 0; i < 2; i++ {
			defer g.M('a', ci, 1<<3)
		}
		g.id = 2
	}()
	return join(sb)
}

func u0673() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Ms(`raw`, ("a" + "b"), "", `raw`)
	}()
	return join(sb)
}

func u0674() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi(two())
		p.id = 2
	}()
	return join(sb)
}

func u0675() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(Str("s"), ci, cr+1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0676() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi(5)
		p.id = 2
	}()
	return join(sb)
}

func u0677() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mcx
		go f(ci + 2i)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0678() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M(!cb, xb, (true))
		g.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0679() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mrune('a'*1, 'r')
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0680() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Merr(errors.New("e"))
		t.id = 2
	}()
	return join(sb)
}

func u0681() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(2*Sec + ci)
		g.id = 2
	}()
	return join(sb)
}

func u0682() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0683() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mst(P{1, 2})
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0684() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer t.M17(1<<3, x8, ci, cr*2, 'a'+1, cr*2, -3, 'a'+1, (0.5), ci/5, cs, !true, cr, ^0&0x7f, 5, 'a'+1, pn)
		t.id = 2
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0685() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(-Sec, Sec+1)
		g.id = 2
	}()
	return join(sb)
}

func u0686() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		m["k"].Mst(P{1, 2})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0687() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(("lit"), "a"+"b")
		t.id = 2
	}()
	return join(sb)
}

func u0688() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mrune(t, cr+1, cr+1, ('r'))
		t.id = 2
	}()
	return join(sb)
}

func u0689() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, Str("c"), "a"+"b"+"c", cst+"x")
	}()
	return join(sb)
}

func u0690() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mm(map[string]int{"a": 1}, mp)
		e.T.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0691() string {
	var sb []string
	func() {
		xs := Str("xs")
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Ms(xs)
		ts[0].id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0693() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		xd := Dur(3)
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go p.M17(ci, ci, -300, 1<<15, xr, ci+1, -3, cr*2, ci, cf*2, "a"+"b", false, -(-65), 7.5-0.5, xd, ci+1, pn)
		p.id = 2
		xr = 'y'
		xd = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0694() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(cf)
		p.id = 2
	}()
	return join(sb)
}

func u0695() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mstr(cs+cs, "a"+"b", "a"+cs, string(rune(65)))
		t.id = 2
	}()
	return join(sb)
}

func u0696() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mm(t, mp, nil)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0697() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix((9), "x"+cst, 1 < 2, cf, pn, (7), 'z', ci+1)
		h.t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0698() string {
	var sb []string
	func() {
		n := 5
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix(c8, cst+"x", true, ci/5, &n, 7/2, 'a'+1)
		ts[0].id = 2
		n = 99
	}()
	return join(sb)
}

func u0699() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		T.Mm(t, mp)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0700() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl(sl, sl, sl)
		h.t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0701() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(1<<ci>>10, x8, ci*2)
		g.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0702() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mp(pn, pn, pn, pn)
		ts[0].id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0703() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mrune(('r'), xr)
		h.t.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0704() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many(cr, x8)
		e.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0705() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(2.5, "a"+"b")
		g.id = 2
	}()
	return join(sb)
}

func u0706() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Merr
		go f(errors.New("e"), nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0707() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cst, cs)
	}()
	return join(sb)
}

func u0708() string {
	var sb []string
	func() {
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mmix
		defer f(1<<3, "a"+cs, ci > 3, (0.5), &n, 'a'+1.0, cr*2, 'a'+1)
		t.id = 2
		n = 99
	}()
	return join(sb)
}

func u0710() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mm(map[string]int{"a": 1}, map[string]int{"a": 1}, mp, nil)
		e.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0711() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mst(P{X: 1})
		e.id = 2
	}()
	return join(sb)
}

func u0712() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mp(&n, &n)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0713() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(ci + 1)
		g.id = 2
	}()
	return join(sb)
}

func u0714() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer Str("lit").Rec(&sb, nil, 'a'|1, x8, cf*2)
		x8 = 99
	}()
	return join(sb)
}

func u0715() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Merr(xe)
		e.T.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0716() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: d}
		go T.Mcx(t, 'a'+1, xc)
		t.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0717() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Ms(("lit"), "a"+"b"+"c", cs+"!")
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0718() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Many()
		e.id = 2
	}()
	return join(sb)
}

func u0719() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(cs, "a"+("b"+"c"), cs)
		t.id = 2
	}()
	return join(sb)
}

func u0720() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, -(-1), 'a'+ci, 'a'+ci)
	}()
	return join(sb)
}

func u0721() string {
	var sb []string
	func() {
		xb := B(true)
		mkT(1, &sb, nil).Mbool(xb, true, 1 < 2 || cb, cs == "cs")
		xb = !xb
	}()
	return join(sb)
}

func u0722() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(x8, cr+1)
		g.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0723() string {
	var sb []string
	func() {
		xr := 'x'
		mkT(1, &sb, nil).M16v(ci+1, 'a'+1, 1<<9, ci, 'q', ci, 2.0, cr*2, cf*2, ci/5, "x"+cst, 1 < 2, xr, ^0&0x7f, ci, 'z', ci)
		xr = 'y'
	}()
	return join(sb)
}

func u0724() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, `raw`, `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0725() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(cf*2, -(ci), cr*2)
		g.id = 2
	}()
	return join(sb)
}

func u0726() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mdur((5), Sec, 5, 'a'+1)
		<-d
	}()
	return join(sb)
}

func u0727() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mif()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0728() string {
	var sb []string
	func() {
		xn := N(4)
		defer T{id: 1, log: &sb, d: nil}.Mif(N(1), N(1), nil, xn)
		xn = 99
	}()
	return join(sb)
}

func u0729() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Marr([...]byte{3, 4}, [...]byte{3, 4})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0730() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(int64(xi), cr*2)
		g.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0731() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		strs := []Str{"p", "q"}
		t := T{id: 1, log: &sb, d: d}
		f := t.Ms
		go f(strs...)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0732() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(('a' + 1))
		t.id = 2
	}()
	return join(sb)
}

func u0733() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: d}
		go T.Mstr(t, cst+"x", xstr, cs+"?")
		t.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0735() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Marr
		go f()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0736() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfn
		defer f(fn, nil, nil)
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0737() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mbool(cb, cb)
	}()
	return join(sb)
}

func u0738() string {
	var sb []string
	func() {
		x64 := int64(64)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mi(len(cs)+1, -(ci), x64, ci, ci+1)
		e.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0739() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mdur((5))
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0741() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mif(nil, nil, N(1), nil)
		<-d
	}()
	return join(sb)
}

func u0742() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0743() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(cr + 1)
		t.id = 2
	}()
	return join(sb)
}

func u0744() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms("lit")
		t.id = 2
	}()
	return join(sb)
}

func u0745() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(true)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0746() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Marr([2]byte{1, 2}, [...]byte{3, 4})
		h.t.id = 2
	}()
	return join(sb)
}

func u0747() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mmix(t, c8, "a"+cs, true, 1/2.0, pn, 'a'+1, 'a'+1, 1<<15+1, ci)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0748() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mrune('r')
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0749() string {
	var sb []string
	func() {
		xi := 11
		defer mkT(1, &sb, nil).M17(ci+1, 1<<3, ci, 1<<15, cr+1, 3, 5, 1<<63, cf, cf*2, cs, B(xi > 3), 1<<3, 'a'+ci, Sec, 2i, nil)
		xi = 99
	}()
	return join(sb)
}

func u0750() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Ms(cs + cs)
		e.T.id = 2
	}()
	return join(sb)
}

func u0751() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mb()
		e.id = 2
	}()
	return join(sb)
}

func u0752() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Marr([2]byte{1, 2}, [2]byte{1, 2})
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0753() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mcx(cf*2, ci+2i, ci+2i, 1+2i)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0754() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mf(x32)
		e.T.id = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0755() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 'a'+ci, +7, ('a' + 1))
		xs = "changed"
	}()
	return join(sb)
}

func u0756() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xb := B(true)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfix(ci%5, ("a" + "b"), xb, float64(x32), "a"+"b")
		e.id = 2
		x32 = 99
		xb = !xb
	}()
	return join(sb)
}

func u0757() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mm(mp)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0758() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(ci%5, "a"+("b"+"c"), cs == "cs", ci+1, cst+"x")
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0759() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: d}
		go T.M16v(t, 1, c8, 3, 'z', 3, ci+1, 'a'+1, cr*2, cf*2, 'a'+1.5, cs, ci > 3, 65, 7.5-0.5, xd)
		t.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0760() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix(ci+1, "a"+("b"+"c"), cs == "cs", x32, pn, cb && true, ci, 'z', 1<<15+1)
		ts[0].id = 2
		x32 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0761() string {
	var sb []string
	func() {
		xp := P{3, 4}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Many(xp)
		ts[1].id = 2
		k = 0
		xp.X = 99
	}()
	return join(sb)
}

func u0762() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mp()
	}()
	return join(sb)
}

func u0763() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(Sec, -Sec)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0764() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Msl()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0765() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mst(P{})
		h.t.id = 2
	}()
	return join(sb)
}

func u0766() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Msl(sl)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0767() string {
	var sb []string
	func() {
		xd := Dur(3)
		T{id: 1, log: &sb, d: nil}.Mdur(xd, xd, (5))
		xd = 99
	}()
	return join(sb)
}

func u0768() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mfix(ci*2, cs, !true, 2.5, cb && true)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0769() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		go T{id: 1, log: &sb, d: d}.M17('a', 1<<3, ci+1, 9, cr+1, 3, cr*2, 3, ci, 1e3, cs+cs, cs == "cs", cr+1, 1<<3, 1<<3, P{1, 2}, pn)
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0770() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(P{1, 2}, xp)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0771() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mst
		f(P{}, P{}, P{X: 1})
		t.id = 2
	}()
	return join(sb)
}

func u0772() string {
	var sb []string
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mbool(t, !true, 1 < 2 || cb, xb, false)
		t.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0773() string {
	var sb []string
	func() {
		xp := P{3, 4}
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(1<<3, xp, P{1, 2})
		g.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0774() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Many(cr+1, ci)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0775() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		go T{id: 1, log: &sb, d: d}.Mm(nil, mp, nil, nil)
		<-d
	}()
	return join(sb)
}

func u0776() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mm(mp, map[string]int{"a": 1})
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0777() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Many(cst, 7/2, c8+1, struct{}{})
	}()
	return join(sb)
}

func u0778() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mcx(1+2i, 1<<3, 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0779() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Marr([...]byte{3, 4})
		<-d
	}()
	return join(sb)
}

func u0780() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(1, 1<<3, cf*2, ci+1)
		e.id = 2
	}()
	return join(sb)
}

func u0781() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mcx(1, ci+1, 'a'+1, 2i)
		e.id = 2
	}()
	return join(sb)
}

func u0782() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mf(cf, 1e3, 'a')
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0783() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Marr()
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0784() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mb(1 + c8)
		<-d
	}()
	return join(sb)
}

func u0785() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(7, `raw`+"b", (true), 'a'+1.5, 'a'+1)
		e.id = 2
	}()
	return join(sb)
}

func u0786() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf((0.5))
		p.id = 2
	}()
	return join(sb)
}

func u0787() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		f := t.M16v
		defer f(ci, 1<<3, 3, 1<<15+1, xr, cr*2, 1<<40, cr*2, x32, ci+cf, "", !cb, ci+1, 7, 2*Sec+ci, 'z', 'z')
		t.id = 2
		x32 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0788() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mdur(2*Sec+ci, 'a'+1, 5, 2*Sec+ci, 2*Sec)
		p.id = 2
	}()
	return join(sb)
}

func u0789() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mbool(cs == "cs", ci > 3)
		t.id = 2
	}()
	return join(sb)
}

func u0790() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl(sl)
		ts[1].id = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0791() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(ci, cf*2)
		g.id = 2
	}()
	return join(sb)
}

func u0792() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(nil)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0793() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Msl(sl[:1], []int{1, 2})
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0794() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, "a"+"b"+"c", cs+cs)
	}()
	return join(sb)
}

func u0795() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mif(nil)
		e.id = 2
	}()
	return join(sb)
}

func u0796() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.M17('a', 1<<3, 'a'+1, 9, 'q', 'a'+1, -(ci), ci+1, ci+1, 'a'+1.5, cs+"!", ci > 3, cr, 7.0, (5), struct{}{}, nil)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0797() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mif()
		e.id = 2
	}()
	return join(sb)
}

func u0798() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4})
		h.t.id = 2
	}()
	return join(sb)
}

func u0799() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cs, "a"+cs, "a"+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0800() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mi('a'+1, cr*2)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0801() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(1 < 2 || cb, true, cb && true)
		p.id = 2
	}()
	return join(sb)
}

func u0802() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mstr(cs, "a"+cs, string(rune(65)), "a"+"b", cs+"?", ("lit"))
		ts[0].id = 2
	}()
	return join(sb)
}

func u0803() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mf
		go f(cf * 2)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0804() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M(cs, "", `raw`+"b")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0805() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mst(P{X: 1})
		e.id = 2
	}()
	return join(sb)
}

func u0806() string {
	var sb []string
	func() {
		xd := Dur(3)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mdur('a'+1, xd, ci)
		p.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0807() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Many(nil...)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0808() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Many('a'+1, 7/2, "a"+"b", 2.5*2)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0809() string {
	var sb []string
	func() {
		xb := B(true)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mbool(xb, (true), cb && true, cb && true)
		ts[0].id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0810() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(nil, &n, nil, &n)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0811() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Merr(nil, xe, errors.New("e"))
		ts[1].id = 2
		k = 0
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0812() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		defer mkT(1, &sb, nil).Mfn(func() int { return xi }, fn, func() int { return 3 })
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0813() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf(cf)
		p.id = 2
	}()
	return join(sb)
}

func u0814() string {
	var sb []string
	func() {
		xi := 11
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(7.5-0.5, byte(xi))
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0815() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mmix(t, c8, "a"+"b", (true), cf, nil, !cb, 'a'+1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0816() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, Str("c"), "a"+("b"+"c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0817() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs, cs)
		g.id = 2
	}()
	return join(sb)
}

func u0818() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M16v(-2, 'a'+1, ci, 9, 'q', ci, x64, ci, 'a'+1, 1e3, cs+"!", true, 'a'+1, 7.0, ci+1, 1<<15)
		e.id = 2
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0819() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(ci/5, 1<<3+0.5, xf)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0820() string {
	var sb []string
	func() {
		xstr := "xstr"
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mstr(cs, xstr, string(rune(65)), "a"+cs, ("lit"))
		p.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0821() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mm(nil, nil, mp)
		h.t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0822() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		g.M(int64(5), cs, len(cs), 1<<3+0.5)
		g.id = 2
	}()
	return join(sb)
}

func u0823() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mdur(5, 'a'+1)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0824() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0825() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr()
		p.id = 2
	}()
	return join(sb)
}

func u0826() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(+7)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0827() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "a"+cs, "x"+cst)
	}()
	return join(sb)
}

func u0828() string {
	var sb []string
	func() {
		bs := []byte{1, 2}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Mb(bs...)
		e.T.id = 2
		bs[0] = 99
	}()
	return join(sb)
}

func u0829() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mrune(cr+1, ('r'))
		t.id = 2
	}()
	return join(sb)
}

func u0830() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mfn(fn, fn, func() int { return 3 })
		ts[1].id = 2
		k = 0
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0831() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: d}
		go T.Mcx(t, xc, 2i, 1)
		t.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0832() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mp(pn, pn, pn, nil)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0833() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		f := t.Mp
		go f(&n, nil, pn, nil)
		t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0834() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, Str("c"), `raw`, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0835() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Many(1 < 2, 'a'+1)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0836() string {
	var sb []string
	func() {
		mkT(1, &sb, nil).Mf(ci, cf, ci/5, ci, 1/2.0)
	}()
	return join(sb)
}

func u0837() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mrune(1<<3, ci+1, 65, 'a'*1)
		e.id = 2
	}()
	return join(sb)
}

func u0838() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mmix('a'+1, cs, (true), cf*2, pn, ci+cf, 1<<15+1, ci)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0839() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, 1+c8, 0x7f)
	}()
	return join(sb)
}

func u0840() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(2.5, cb && true)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0841() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 'a'+1, 1<<3)
		<-d
	}()
	return join(sb)
}

func u0842() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(7/2, cr, 'a'+ci)
		t.id = 2
	}()
	return join(sb)
}

func u0843() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "a"+"b", "a"+cs, Str("c"))
	}()
	return join(sb)
}

func u0844() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mmix3(mix3())
	}()
	return join(sb)
}

func u0845() string {
	var sb []string
	func() {
		xs := Str("xs")
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfix('a'+'b'-'a', xs, 1 < 2 || cb, ci, 7/2)
		p.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0846() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mi(-1, ci, x64)
		e.T.id = 2
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0847() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl(nil, sl, sl[:1], nil)
		ts[1].id = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0848() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Ms(cs, ("a" + "b"))
		p.id = 2
	}()
	return join(sb)
}

func u0849() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(7, "", false, 1, struct{}{})
		e.id = 2
	}()
	return join(sb)
}

func u0850() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mi(len(cs)+1, -3, 4.0/2)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0851() string {
	var sb []string
	func() {
		x64 := int64(64)
		g := G[int64]{id: 1, log: &sb, d: nil}
		g.M(1<<40, x64, ci)
		g.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0852() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Merr(nil, nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0853() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mmix3
		go f(mix3())
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0854() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mfn(fn, func() int { return xi })
		ts[0].id = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0855() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mp(t, nil, pn)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0856() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, c8+1, 1<<ci>>10)
		xs = "changed"
	}()
	return join(sb)
}

func u0857() string {
	var sb []string
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mst(xp, P{1, 2}, P{1, 2})
		t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0858() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mfix('a'+1, "a"+("b"+"c"), cb, 'a'+1.5, struct{}{})
		<-d
	}()
	return join(sb)
}

func u0859() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mm(nil, mp, nil)
		e.T.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0860() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mfix(c8, Str("c"), 1 < 2 || cb, ci/5, 7/2)
		h.t.id = 2
	}()
	return join(sb)
}

func u0861() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mrune('a' * 1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0862() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(1<<3, (9), 1<<9, 9, 'q', 'a'+1, 5, 1<<63+1, ci, cf*2, "", false, 'r', byte(xi), 2*Sec, 1 < 2, nil)
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0863() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, Str("c"))
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0864() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mdur(ci + 1)
		e.id = 2
	}()
	return join(sb)
}

func u0865() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(+7, ('a' + 1), ci, 'a')
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0866() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		defer mkT(1, &sb, nil).Mcx(xc, ci+2i)
		xc = 9
	}()
	return join(sb)
}

func u0867() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mm(mp, map[string]int{"a": 1}, mp, map[string]int{"a": 1})
		m["k"] = T{id: 2, log: &sb, d: nil}
		mp["k"] = 99
	}()
	return join(sb)
}

func u0868() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(7/2, ci*2, cr, -(-1))
		t.id = 2
	}()
	return join(sb)
}

func u0869() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl()
		e.id = 2
	}()
	return join(sb)
}

func u0870() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mbool(!cb, cb && true, B(xi > 3), 1 < 2 || cb)
		p.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0871() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Marr()
		t.id = 2
	}()
	return join(sb)
}

func u0872() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mi(len(cs)+1, cr*2)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0873() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		defer f(cst+"x", len(cs), nil)
		t.id = 2
	}()
	return join(sb)
}

func u0874() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mcx(cf*2, cf*2)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0875() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		go mkT(1, &sb, d).Mp(&n, pn, nil, &n)
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0876() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mif(N(1), nil, xn, N(1))
		e.T.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0877() string {
	var sb []string
	func() {
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mrune(ci+1, 1<<3, xr)
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0878() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mrune(1<<3, cr+1)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0879() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Marr(t, [2]byte{1, 2}, [...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0880() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mst()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0881() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mcx(ci+1, 1+2i, ci+1, xc)
		ts[0].id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0882() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M("x"+cst, `raw`)
		g.id = 2
	}()
	return join(sb)
}

func u0883() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Merr(xe, xe, nil, xe)
		p.id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0884() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mrune(ci+1, 'a'+1, 'a'+ci, 'a'+ci)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0885() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		defer mkT(1, &sb, nil).M17('a', ci, 'a'+1, 9, cr+1, 1<<31, -(ci), 1<<63, 'a'+1, ci/5, `raw`+"b", !cb, 'a'+ci, ci, 'a'+1, ci, pn)
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0886() string {
	var sb []string
	func() {
		x8 := byte(8)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M16v('a'+1, x8, 'q', 1<<15+1, 1<<3, 'a'+1, -(ci), 1<<63, cf, 'a'+1.5, Str("c"), cb && true, 'a'+1, cr+1, ci+1, 1<<15, 'a'+1)
		ts[1].id = 2
		k = 0
		x8 = 99
	}()
	return join(sb)
}

func u0887() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Marr([2]byte{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0888() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mcx(xc)
		e.T.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0889() string {
	var sb []string
	func() {
		mkT(1, &sb, nil).Mrune('r', 'a'+1, 'r', 'r')
	}()
	return join(sb)
}

func u0890() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfix(cr, cs+cs, !true, 1<<3, len(cs))
		t.id = 2
	}()
	return join(sb)
}

func u0891() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mf(1, 1<<3+0.5, (2.5), 1<<3+0.5, (2.5))
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0892() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		p := &T{id: 1, log: &sb, d: d}
		go p.M17(ci+1, c8, 'a'+1, 'z', xr, cr*2, ci+1, 'a'+1, 1<<3, 1<<3+0.5, "a"+("b"+"c"), (true), 'a'*1, 7, -Sec, 1+2i, nil)
		p.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0893() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(xd, ci, ci, Sec)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0894() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfn
		defer f(fn, func() int { return 3 })
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0895() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mbool(cs == "cs", ci > 3, ci > 3)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0896() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(cb)
		g.id = 2
	}()
	return join(sb)
}

func u0897() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mstr(xs, "a"+"b", "a"+"b", string(rune(65)), cs+"?")
		ts[1].id = 2
		k = 0
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0898() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mbool(cs == "cs", false, !cb, true)
		e.id = 2
	}()
	return join(sb)
}

func u0899() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mp(pn)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0900() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix('z'-1, "lit", cs == "cs", 2.5, xp)
		t.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
	show(14, u0014)
	show(15, u0015)
	show(16, u0016)
	show(17, u0017)
	show(18, u0018)
	show(19, u0019)
	show(20, u0020)
	show(21, u0021)
	show(22, u0022)
	show(23, u0023)
	show(24, u0024)
	show(25, u0025)
	show(26, u0026)
	show(27, u0027)
	show(28, u0028)
	show(29, u0029)
	show(30, u0030)
	show(31, u0031)
	show(32, u0032)
	show(33, u0033)
	show(34, u0034)
	show(35, u0035)
	show(36, u0036)
	show(37, u0037)
	show(38, u0038)
	show(39, u0039)
	show(40, u0040)
	show(41, u0041)
	show(42, u0042)
	show(43, u0043)
	show(44, u0044)
	show(45, u0045)
	show(46, u0046)
	show(47, u0047)
	show(48, u0048)
	show(49, u0049)
	show(50, u0050)
	show(51, u0051)
	show(52, u0052)
	show(53, u0053)
	show(54, u0054)
	show(55, u0055)
	show(56, u0056)
	show(57, u0057)
	show(58, u0058)
	show(59, u0059)
	show(60, u0060)
	show(61, u0061)
	show(62, u0062)
	show(63, u0063)
	show(64, u0064)
	show(65, u0065)
	show(66, u0066)
	show(67, u0067)
	show(68, u0068)
	show(69, u0069)
	show(70, u0070)
	show(71, u0071)
	show(72, u0072)
	show(73, u0073)
	show(74, u0074)
	show(75, u0075)
	show(76, u0076)
	show(77, u0077)
	show(78, u0078)
	show(79, u0079)
	show(80, u0080)
	show(81, u0081)
	show(82, u0082)
	show(83, u0083)
	show(84, u0084)
	show(85, u0085)
	show(86, u0086)
	show(87, u0087)
	show(88, u0088)
	show(89, u0089)
	show(90, u0090)
	show(91, u0091)
	show(92, u0092)
	show(93, u0093)
	show(94, u0094)
	show(95, u0095)
	show(96, u0096)
	show(97, u0097)
	show(98, u0098)
	show(99, u0099)
	show(100, u0100)
	show(101, u0101)
	show(102, u0102)
	show(103, u0103)
	show(104, u0104)
	show(105, u0105)
	show(106, u0106)
	show(107, u0107)
	show(108, u0108)
	show(109, u0109)
	show(110, u0110)
	show(111, u0111)
	show(112, u0112)
	show(113, u0113)
	show(114, u0114)
	show(115, u0115)
	show(116, u0116)
	show(117, u0117)
	show(118, u0118)
	show(119, u0119)
	show(120, u0120)
	show(121, u0121)
	show(122, u0122)
	show(123, u0123)
	show(124, u0124)
	show(125, u0125)
	show(126, u0126)
	show(127, u0127)
	show(128, u0128)
	show(129, u0129)
	show(130, u0130)
	show(131, u0131)
	show(132, u0132)
	show(133, u0133)
	show(134, u0134)
	show(135, u0135)
	show(136, u0136)
	show(137, u0137)
	show(138, u0138)
	show(139, u0139)
	show(140, u0140)
	show(141, u0141)
	show(142, u0142)
	show(143, u0143)
	show(144, u0144)
	show(145, u0145)
	show(146, u0146)
	show(147, u0147)
	show(148, u0148)
	show(149, u0149)
	show(150, u0150)
	show(151, u0151)
	show(152, u0152)
	show(153, u0153)
	show(154, u0154)
	show(155, u0155)
	show(157, u0157)
	show(158, u0158)
	show(159, u0159)
	show(160, u0160)
	show(161, u0161)
	show(162, u0162)
	show(163, u0163)
	show(164, u0164)
	show(165, u0165)
	show(166, u0166)
	show(167, u0167)
	show(168, u0168)
	show(169, u0169)
	show(170, u0170)
	show(172, u0172)
	show(173, u0173)
	show(174, u0174)
	show(175, u0175)
	show(176, u0176)
	show(177, u0177)
	show(178, u0178)
	show(179, u0179)
	show(180, u0180)
	show(181, u0181)
	show(182, u0182)
	show(183, u0183)
	show(184, u0184)
	show(185, u0185)
	show(186, u0186)
	show(187, u0187)
	show(188, u0188)
	show(189, u0189)
	show(190, u0190)
	show(191, u0191)
	show(192, u0192)
	show(193, u0193)
	show(194, u0194)
	show(195, u0195)
	show(196, u0196)
	show(197, u0197)
	show(198, u0198)
	show(199, u0199)
	show(200, u0200)
	show(201, u0201)
	show(202, u0202)
	show(203, u0203)
	show(204, u0204)
	show(205, u0205)
	show(206, u0206)
	show(207, u0207)
	show(208, u0208)
	show(209, u0209)
	show(210, u0210)
	show(211, u0211)
	show(212, u0212)
	show(213, u0213)
	show(214, u0214)
	show(215, u0215)
	show(216, u0216)
	show(217, u0217)
	show(218, u0218)
	show(219, u0219)
	show(220, u0220)
	show(221, u0221)
	show(222, u0222)
	show(224, u0224)
	show(225, u0225)
	show(226, u0226)
	show(227, u0227)
	show(228, u0228)
	show(229, u0229)
	show(230, u0230)
	show(231, u0231)
	show(232, u0232)
	show(233, u0233)
	show(234, u0234)
	show(236, u0236)
	show(237, u0237)
	show(238, u0238)
	show(239, u0239)
	show(240, u0240)
	show(241, u0241)
	show(242, u0242)
	show(243, u0243)
	show(244, u0244)
	show(245, u0245)
	show(246, u0246)
	show(247, u0247)
	show(249, u0249)
	show(250, u0250)
	show(251, u0251)
	show(252, u0252)
	show(253, u0253)
	show(254, u0254)
	show(255, u0255)
	show(256, u0256)
	show(257, u0257)
	show(258, u0258)
	show(259, u0259)
	show(260, u0260)
	show(261, u0261)
	show(262, u0262)
	show(263, u0263)
	show(264, u0264)
	show(265, u0265)
	show(266, u0266)
	show(267, u0267)
	show(269, u0269)
	show(270, u0270)
	show(271, u0271)
	show(273, u0273)
	show(274, u0274)
	show(275, u0275)
	show(277, u0277)
	show(278, u0278)
	show(279, u0279)
	show(280, u0280)
	show(281, u0281)
	show(282, u0282)
	show(283, u0283)
	show(284, u0284)
	show(285, u0285)
	show(286, u0286)
	show(287, u0287)
	show(288, u0288)
	show(289, u0289)
	show(290, u0290)
	show(291, u0291)
	show(292, u0292)
	show(293, u0293)
	show(295, u0295)
	show(296, u0296)
	show(297, u0297)
	show(299, u0299)
	show(300, u0300)
	show(301, u0301)
	show(302, u0302)
	show(303, u0303)
	show(304, u0304)
	show(305, u0305)
	show(306, u0306)
	show(307, u0307)
	show(308, u0308)
	show(309, u0309)
	show(310, u0310)
	show(311, u0311)
	show(312, u0312)
	show(313, u0313)
	show(314, u0314)
	show(315, u0315)
	show(316, u0316)
	show(317, u0317)
	show(318, u0318)
	show(319, u0319)
	show(320, u0320)
	show(321, u0321)
	show(322, u0322)
	show(323, u0323)
	show(324, u0324)
	show(325, u0325)
	show(326, u0326)
	show(327, u0327)
	show(328, u0328)
	show(329, u0329)
	show(330, u0330)
	show(331, u0331)
	show(332, u0332)
	show(333, u0333)
	show(334, u0334)
	show(335, u0335)
	show(336, u0336)
	show(338, u0338)
	show(339, u0339)
	show(340, u0340)
	show(341, u0341)
	show(342, u0342)
	show(343, u0343)
	show(344, u0344)
	show(345, u0345)
	show(346, u0346)
	show(347, u0347)
	show(348, u0348)
	show(349, u0349)
	show(350, u0350)
	show(351, u0351)
	show(352, u0352)
	show(353, u0353)
	show(354, u0354)
	show(355, u0355)
	show(356, u0356)
	show(357, u0357)
	show(358, u0358)
	show(359, u0359)
	show(360, u0360)
	show(361, u0361)
	show(362, u0362)
	show(363, u0363)
	show(364, u0364)
	show(365, u0365)
	show(366, u0366)
	show(367, u0367)
	show(368, u0368)
	show(369, u0369)
	show(370, u0370)
	show(371, u0371)
	show(372, u0372)
	show(373, u0373)
	show(374, u0374)
	show(375, u0375)
	show(376, u0376)
	show(377, u0377)
	show(378, u0378)
	show(379, u0379)
	show(380, u0380)
	show(381, u0381)
	show(382, u0382)
	show(383, u0383)
	show(384, u0384)
	show(385, u0385)
	show(386, u0386)
	show(387, u0387)
	show(388, u0388)
	show(389, u0389)
	show(390, u0390)
	show(391, u0391)
	show(392, u0392)
	show(393, u0393)
	show(394, u0394)
	show(395, u0395)
	show(396, u0396)
	show(397, u0397)
	show(398, u0398)
	show(399, u0399)
	show(400, u0400)
	show(401, u0401)
	show(402, u0402)
	show(403, u0403)
	show(404, u0404)
	show(405, u0405)
	show(406, u0406)
	show(407, u0407)
	show(408, u0408)
	show(409, u0409)
	show(410, u0410)
	show(411, u0411)
	show(412, u0412)
	show(413, u0413)
	show(414, u0414)
	show(415, u0415)
	show(416, u0416)
	show(417, u0417)
	show(418, u0418)
	show(419, u0419)
	show(420, u0420)
	show(421, u0421)
	show(422, u0422)
	show(423, u0423)
	show(424, u0424)
	show(425, u0425)
	show(426, u0426)
	show(427, u0427)
	show(428, u0428)
	show(429, u0429)
	show(430, u0430)
	show(431, u0431)
	show(432, u0432)
	show(433, u0433)
	show(434, u0434)
	show(435, u0435)
	show(436, u0436)
	show(437, u0437)
	show(438, u0438)
	show(439, u0439)
	show(440, u0440)
	show(441, u0441)
	show(442, u0442)
	show(443, u0443)
	show(444, u0444)
	show(445, u0445)
	show(446, u0446)
	show(447, u0447)
	show(448, u0448)
	show(449, u0449)
	show(450, u0450)
	show(451, u0451)
	show(452, u0452)
	show(453, u0453)
	show(454, u0454)
	show(455, u0455)
	show(456, u0456)
	show(457, u0457)
	show(458, u0458)
	show(459, u0459)
	show(460, u0460)
	show(461, u0461)
	show(462, u0462)
	show(463, u0463)
	show(464, u0464)
	show(465, u0465)
	show(466, u0466)
	show(467, u0467)
	show(468, u0468)
	show(469, u0469)
	show(470, u0470)
	show(471, u0471)
	show(472, u0472)
	show(473, u0473)
	show(474, u0474)
	show(475, u0475)
	show(476, u0476)
	show(477, u0477)
	show(478, u0478)
	show(480, u0480)
	show(481, u0481)
	show(482, u0482)
	show(483, u0483)
	show(484, u0484)
	show(485, u0485)
	show(486, u0486)
	show(487, u0487)
	show(488, u0488)
	show(489, u0489)
	show(490, u0490)
	show(491, u0491)
	show(492, u0492)
	show(493, u0493)
	show(494, u0494)
	show(495, u0495)
	show(496, u0496)
	show(497, u0497)
	show(498, u0498)
	show(499, u0499)
	show(500, u0500)
	show(501, u0501)
	show(502, u0502)
	show(503, u0503)
	show(504, u0504)
	show(505, u0505)
	show(506, u0506)
	show(507, u0507)
	show(508, u0508)
	show(509, u0509)
	show(510, u0510)
	show(511, u0511)
	show(512, u0512)
	show(513, u0513)
	show(514, u0514)
	show(515, u0515)
	show(516, u0516)
	show(517, u0517)
	show(518, u0518)
	show(519, u0519)
	show(520, u0520)
	show(521, u0521)
	show(522, u0522)
	show(523, u0523)
	show(524, u0524)
	show(525, u0525)
	show(526, u0526)
	show(527, u0527)
	show(528, u0528)
	show(529, u0529)
	show(530, u0530)
	show(531, u0531)
	show(532, u0532)
	show(533, u0533)
	show(534, u0534)
	show(535, u0535)
	show(536, u0536)
	show(537, u0537)
	show(538, u0538)
	show(539, u0539)
	show(540, u0540)
	show(541, u0541)
	show(542, u0542)
	show(543, u0543)
	show(544, u0544)
	show(545, u0545)
	show(547, u0547)
	show(548, u0548)
	show(549, u0549)
	show(550, u0550)
	show(551, u0551)
	show(552, u0552)
	show(553, u0553)
	show(554, u0554)
	show(555, u0555)
	show(556, u0556)
	show(557, u0557)
	show(558, u0558)
	show(559, u0559)
	show(560, u0560)
	show(561, u0561)
	show(562, u0562)
	show(563, u0563)
	show(564, u0564)
	show(565, u0565)
	show(566, u0566)
	show(567, u0567)
	show(568, u0568)
	show(569, u0569)
	show(570, u0570)
	show(571, u0571)
	show(572, u0572)
	show(573, u0573)
	show(574, u0574)
	show(575, u0575)
	show(576, u0576)
	show(577, u0577)
	show(578, u0578)
	show(579, u0579)
	show(580, u0580)
	show(581, u0581)
	show(582, u0582)
	show(583, u0583)
	show(584, u0584)
	show(585, u0585)
	show(586, u0586)
	show(587, u0587)
	show(588, u0588)
	show(589, u0589)
	show(590, u0590)
	show(591, u0591)
	show(592, u0592)
	show(593, u0593)
	show(594, u0594)
	show(595, u0595)
	show(596, u0596)
	show(598, u0598)
	show(599, u0599)
	show(600, u0600)
	show(601, u0601)
	show(602, u0602)
	show(603, u0603)
	show(604, u0604)
	show(605, u0605)
	show(606, u0606)
	show(607, u0607)
	show(608, u0608)
	show(609, u0609)
	show(610, u0610)
	show(611, u0611)
	show(612, u0612)
	show(613, u0613)
	show(614, u0614)
	show(615, u0615)
	show(616, u0616)
	show(617, u0617)
	show(618, u0618)
	show(619, u0619)
	show(620, u0620)
	show(621, u0621)
	show(622, u0622)
	show(623, u0623)
	show(624, u0624)
	show(625, u0625)
	show(626, u0626)
	show(627, u0627)
	show(628, u0628)
	show(629, u0629)
	show(630, u0630)
	show(631, u0631)
	show(632, u0632)
	show(633, u0633)
	show(634, u0634)
	show(635, u0635)
	show(636, u0636)
	show(637, u0637)
	show(638, u0638)
	show(639, u0639)
	show(640, u0640)
	show(641, u0641)
	show(642, u0642)
	show(643, u0643)
	show(644, u0644)
	show(645, u0645)
	show(646, u0646)
	show(647, u0647)
	show(648, u0648)
	show(649, u0649)
	show(650, u0650)
	show(651, u0651)
	show(652, u0652)
	show(653, u0653)
	show(654, u0654)
	show(655, u0655)
	show(656, u0656)
	show(657, u0657)
	show(659, u0659)
	show(660, u0660)
	show(661, u0661)
	show(662, u0662)
	show(663, u0663)
	show(664, u0664)
	show(665, u0665)
	show(666, u0666)
	show(667, u0667)
	show(668, u0668)
	show(669, u0669)
	show(670, u0670)
	show(671, u0671)
	show(673, u0673)
	show(674, u0674)
	show(675, u0675)
	show(676, u0676)
	show(677, u0677)
	show(678, u0678)
	show(679, u0679)
	show(680, u0680)
	show(681, u0681)
	show(682, u0682)
	show(683, u0683)
	show(684, u0684)
	show(685, u0685)
	show(686, u0686)
	show(687, u0687)
	show(688, u0688)
	show(689, u0689)
	show(690, u0690)
	show(691, u0691)
	show(693, u0693)
	show(694, u0694)
	show(695, u0695)
	show(696, u0696)
	show(697, u0697)
	show(698, u0698)
	show(699, u0699)
	show(700, u0700)
	show(701, u0701)
	show(702, u0702)
	show(703, u0703)
	show(704, u0704)
	show(705, u0705)
	show(706, u0706)
	show(707, u0707)
	show(708, u0708)
	show(710, u0710)
	show(711, u0711)
	show(712, u0712)
	show(713, u0713)
	show(714, u0714)
	show(715, u0715)
	show(716, u0716)
	show(717, u0717)
	show(718, u0718)
	show(719, u0719)
	show(720, u0720)
	show(721, u0721)
	show(722, u0722)
	show(723, u0723)
	show(724, u0724)
	show(725, u0725)
	show(726, u0726)
	show(727, u0727)
	show(728, u0728)
	show(729, u0729)
	show(730, u0730)
	show(731, u0731)
	show(732, u0732)
	show(733, u0733)
	show(735, u0735)
	show(736, u0736)
	show(737, u0737)
	show(738, u0738)
	show(739, u0739)
	show(741, u0741)
	show(742, u0742)
	show(743, u0743)
	show(744, u0744)
	show(745, u0745)
	show(746, u0746)
	show(747, u0747)
	show(748, u0748)
	show(749, u0749)
	show(750, u0750)
	show(751, u0751)
	show(752, u0752)
	show(753, u0753)
	show(754, u0754)
	show(755, u0755)
	show(756, u0756)
	show(757, u0757)
	show(758, u0758)
	show(759, u0759)
	show(760, u0760)
	show(761, u0761)
	show(762, u0762)
	show(763, u0763)
	show(764, u0764)
	show(765, u0765)
	show(766, u0766)
	show(767, u0767)
	show(768, u0768)
	show(769, u0769)
	show(770, u0770)
	show(771, u0771)
	show(772, u0772)
	show(773, u0773)
	show(774, u0774)
	show(775, u0775)
	show(776, u0776)
	show(777, u0777)
	show(778, u0778)
	show(779, u0779)
	show(780, u0780)
	show(781, u0781)
	show(782, u0782)
	show(783, u0783)
	show(784, u0784)
	show(785, u0785)
	show(786, u0786)
	show(787, u0787)
	show(788, u0788)
	show(789, u0789)
	show(790, u0790)
	show(791, u0791)
	show(792, u0792)
	show(793, u0793)
	show(794, u0794)
	show(795, u0795)
	show(796, u0796)
	show(797, u0797)
	show(798, u0798)
	show(799, u0799)
	show(800, u0800)
	show(801, u0801)
	show(802, u0802)
	show(803, u0803)
	show(804, u0804)
	show(805, u0805)
	show(806, u0806)
	show(807, u0807)
	show(808, u0808)
	show(809, u0809)
	show(810, u0810)
	show(811, u0811)
	show(812, u0812)
	show(813, u0813)
	show(814, u0814)
	show(815, u0815)
	show(816, u0816)
	show(817, u0817)
	show(818, u0818)
	show(819, u0819)
	show(820, u0820)
	show(821, u0821)
	show(822, u0822)
	show(823, u0823)
	show(824, u0824)
	show(825, u0825)
	show(826, u0826)
	show(827, u0827)
	show(828, u0828)
	show(829, u0829)
	show(830, u0830)
	show(831, u0831)
	show(832, u0832)
	show(833, u0833)
	show(834, u0834)
	show(835, u0835)
	show(836, u0836)
	show(837, u0837)
	show(838, u0838)
	show(839, u0839)
	show(840, u0840)
	show(841, u0841)
	show(842, u0842)
	show(843, u0843)
	show(844, u0844)
	show(845, u0845)
	show(846, u0846)
	show(847, u0847)
	show(848, u0848)
	show(849, u0849)
	show(850, u0850)
	show(851, u0851)
	show(852, u0852)
	show(853, u0853)
	show(854, u0854)
	show(855, u0855)
	show(856, u0856)
	show(857, u0857)
	show(858, u0858)
	show(859, u0859)
	show(860, u0860)
	show(861, u0861)
	show(862, u0862)
	show(863, u0863)
	show(864, u0864)
	show(865, u0865)
	show(866, u0866)
	show(867, u0867)
	show(868, u0868)
	show(869, u0869)
	show(870, u0870)
	show(871, u0871)
	show(872, u0872)
	show(873, u0873)
	show(874, u0874)
	show(875, u0875)
	show(876, u0876)
	show(877, u0877)
	show(878, u0878)
	show(879, u0879)
	show(880, u0880)
	show(881, u0881)
	show(882, u0882)
	show(883, u0883)
	show(884, u0884)
	show(885, u0885)
	show(886, u0886)
	show(887, u0887)
	show(888, u0888)
	show(889, u0889)
	show(890, u0890)
	show(891, u0891)
	show(892, u0892)
	show(893, u0893)
	show(894, u0894)
	show(895, u0895)
	show(896, u0896)
	show(897, u0897)
	show(898, u0898)
	show(899, u0899)
	show(900, u0900)
}
