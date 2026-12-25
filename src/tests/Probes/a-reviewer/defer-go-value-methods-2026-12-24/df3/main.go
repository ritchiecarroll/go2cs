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
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Ms("lit", cs)
		p.id = 2
	}()
	return join(sb)
}

func u0002() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		g.M(ci)
		g.id = 2
	}()
	return join(sb)
}

func u0003() string {
	var sb []string
	func() {
		xi := 11
		defer cst.Rec(&sb, nil, byte(xi), c8)
		xi = 99
	}()
	return join(sb)
}

func u0004() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl(sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0005() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl([]int{1, 2}, sl, []int{1, 2})
		h.t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0006() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mfix('a'+1, cst, !cb, ci, Str("s"))
	}()
	return join(sb)
}

func u0007() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Marr(t, [2]byte{1, 2}, [...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0008() string {
	var sb []string
	func() {
		xp := P{3, 4}
		defer mkT(1, &sb, nil).Mst(xp, xp)
		xp.X = 99
	}()
	return join(sb)
}

func u0009() string {
	var sb []string
	func() {
		xp := P{3, 4}
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Many(xp, cr)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xp.X = 99
	}()
	return join(sb)
}

func u0010() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mfn(func() int { return xi }, nil)
		e.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0011() string {
	var sb []string
	func() {
		xn := N(4)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(nil, xn, N(1), N(1))
		p.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0012() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		f([]int{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0013() string {
	var sb []string
	func() {
		xs := Str("xs")
		T{id: 1, log: &sb, d: nil}.Ms("a"+"b", "", xs, cs)
		xs = "changed"
	}()
	return join(sb)
}

func u0014() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mm(map[string]int{"a": 1}, mp, map[string]int{"a": 1}, mp)
		ts[1].id = 2
		k = 0
		mp["k"] = 99
	}()
	return join(sb)
}

func u0015() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mb()
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0016() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		xr := 'x'
		xd := Dur(3)
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		f := t.M17
		go f('a', 'b', 'q', 1<<15, xr, 3, 1<<40, 1<<63, cf, ci, xs, false, xr, 7.0, xd, Sec, pn)
		t.id = 2
		xs = "changed"
		xr = 'y'
		xd = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0017() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mbool(1 < 2)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0018() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cst)
		xs = "changed"
	}()
	return join(sb)
}

func u0019() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mdur
		go f(5, ci)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0020() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mm(map[string]int{"a": 1})
	}()
	return join(sb)
}

func u0021() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mcx
		defer f(2i, xc, 2i)
		t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0022() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		go mkT(1, &sb, d).Mp(&n, nil, &n)
		<-d
	}()
	return join(sb)
}

func u0023() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		p := &T{id: 1, log: &sb, d: nil}
		p.Mcx(2i, xc, 2i)
		p.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0024() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mbool(1 < 2, false, !cb, cb, false)
		e.id = 2
	}()
	return join(sb)
}

func u0025() string {
	var sb []string
	func() {
		xf := 2.25
		x32 := float32(0.5)
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1e3, xf, float64(x32), 'a')
		g.id = 2
		xf = 99
		x32 = 99
	}()
	return join(sb)
}

func u0026() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		t := T{id: 1, log: &sb, d: d}
		f := t.Merr
		go f(nil, xe, nil, errors.New("e"))
		t.id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0027() string {
	var sb []string
	func() {
		xf := 2.25
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(c8, Str("c"), cb, xf, cst)
		t.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0028() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mstr("", cs, cs+"?", cs+"?", cs+"?")
		ts[0].id = 2
	}()
	return join(sb)
}

func u0029() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mst(P{X: 1}, P{})
		p.id = 2
	}()
	return join(sb)
}

func u0030() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(c8, 'a'+1)
		t.id = 2
	}()
	return join(sb)
}

func u0031() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Many(2.5, x8, nil)
		e.T.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0032() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mmix('b', "", true, x32, &n, int64(5), ci, 1<<15, 1<<15)
		p.id = 2
		x32 = 99
		n = 99
	}()
	return join(sb)
}

func u0033() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mbool(cb, false, 1 < 2)
		e.T.id = 2
	}()
	return join(sb)
}

func u0034() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cst)
		xs = "changed"
	}()
	return join(sb)
}

func u0035() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mif()
	}()
	return join(sb)
}

func u0036() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cs+"!")
		xs = "changed"
	}()
	return join(sb)
}

func u0037() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, c8)
	}()
	return join(sb)
}

func u0038() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mcx(1, 2i, 1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0039() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mmix3(9, "", xb)
		e.T.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0040() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(x8)
		g.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0041() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mmix(9, cs, cb, 1, &n, "s", ci)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0042() string {
	var sb []string
	func() {
		xi := 11
		xd := Dur(3)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.M16v(1, c8, 3, ci, 3, 3, int64(xi), ci, 0.5, 'a', "a"+"b", B(xi > 3), 'a'+1, 'a'+1, xd, 1<<15, 'z', ci)
		e.id = 2
		xi = 99
		xd = 99
	}()
	return join(sb)
}

func u0043() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Marr(t)
		t.id = 2
	}()
	return join(sb)
}

func u0044() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mi(5, int64(xi), 1<<40, 'r')
		h.t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0045() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Many()
		e.T.id = 2
	}()
	return join(sb)
}

func u0046() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 1<<3)
	}()
	return join(sb)
}

func u0047() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mm(t, mp)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0048() string {
	var sb []string
	func() {
		n := 5
		defer T{id: 1, log: &sb, d: nil}.Mp(&n, nil)
		n = 99
	}()
	return join(sb)
}

func u0049() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		t.id = 2
	}()
	return join(sb)
}

func u0050() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		x64 := int64(64)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M16v('a', x8, ci, 9, 3, 3, x64, 1<<63, 1, 2.5, Str("c"), !cb, 65, c8, 5, ci)
		e.id = 2
		x8 = 99
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0051() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		go T{id: 1, log: &sb, d: d}.Many(1<<3, 'r', 1.0, pn)
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0052() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mcx(1+2i, 1, 1+2i)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0053() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0054() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(ci, 2*Sec)
		g.id = 2
	}()
	return join(sb)
}

func u0055() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M(xb, 1 < 2)
		g.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0056() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(cf, cf, 2.5)
		g.id = 2
	}()
	return join(sb)
}

func u0057() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Merr(xe, xe, nil, xe)
		p.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0058() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mst()
		e.id = 2
	}()
	return join(sb)
}

func u0059() string {
	var sb []string
	func() {
		xb := B(true)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mbool(false, xb, cb)
		ts[1].id = 2
		k = 0
		xb = !xb
	}()
	return join(sb)
}

func u0060() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Merr(nil)
		e.id = 2
	}()
	return join(sb)
}

func u0061() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mbool(!cb, !cb)
		t.id = 2
	}()
	return join(sb)
}

func u0062() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(5, 5)
		g.id = 2
	}()
	return join(sb)
}

func u0063() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mmix
		defer f('b', "lit", !cb, 0.5, nil, 2.5, 9, 9, ci)
		t.id = 2
	}()
	return join(sb)
}

func u0064() string {
	var sb []string
	func() {
		xb := B(true)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many(struct{}{}, 'r', xb)
		p.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0065() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		defer t.M16v(1, x8, 'q', 9, 'q', 3, 'r', ci, x32, 2.5, "", 1 < 2, cr, 'a', Sec, 'z', 'z')
		t.id = 2
		x8 = 99
		x32 = 99
	}()
	return join(sb)
}

func u0066() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mmix3(c8, "lit", 1 < 2)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0067() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").Rec(&sb, d, 7)
		<-d
	}()
	return join(sb)
}

func u0068() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mb(bytes3())
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0069() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xr := 'x'
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.M17('a', c8, -300, 'z', 'q', 3, int64(xi), 1<<63, ci, 1e3, cs, B(xi > 3), xr, 0x7f, 5, 7, &n)
		h.t.id = 2
		xi = 99
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0070() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mcx(xc, 2i, xc)
		e.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0071() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mmix3(c8, Str("c"), true)
		e.id = 2
	}()
	return join(sb)
}

func u0072() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(xp, P{})
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0073() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mfn(func() int { return 3 })
		<-d
	}()
	return join(sb)
}

func u0074() string {
	var sb []string
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mstr
		f(Str("c"), xstr, string(rune(65)))
		t.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0075() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mm(nil, nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0076() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mcx(1)
		h.t.id = 2
	}()
	return join(sb)
}

func u0077() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfn()
		t.id = 2
	}()
	return join(sb)
}

func u0078() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mp(t, pn, pn, &n)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0079() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mdur(5, 5)
		p.id = 2
	}()
	return join(sb)
}

func u0080() string {
	var sb []string
	func() {
		x8 := byte(8)
		x64 := int64(64)
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		f := t.M16v
		f('a', x8, 3, ci, 3, 3, x64, 3, 0.5, 1, Str("c"), false, xr, cr, 2*Sec, 1<<15, 'z', 9, 1<<15)
		t.id = 2
		x8 = 99
		x64 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0081() string {
	var sb []string
	func() {
		xr := 'x'
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mrune(65, xr)
		ts[1].id = 2
		k = 0
		xr = 'y'
	}()
	return join(sb)
}

func u0082() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mstr("a"+"b", cs, cs+"?")
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0083() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Merr(errors.New("e"))
		e.id = 2
	}()
	return join(sb)
}

func u0084() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 0x7f, 'a'+1, ci)
	}()
	return join(sb)
}

func u0085() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb('a' + 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0086() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mstr("a"+"b", "lit", string(rune(65)), xstr, "lit")
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0087() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mf(ci, cf)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0088() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(x8, 1<<3, ci, 'a')
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0089() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mcx(1+2i, 1+2i, xc)
		e.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0090() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		i64s := []int64{7, 8}
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mi(xi, i64s...)
		h.t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0091() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: d}
		f := t.Mi
		go f(len(xstr))
		t.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0092() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cst, cst)
		xs = "changed"
	}()
	return join(sb)
}

func u0093() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		g.M(2.0, 2.0)
		g.id = 2
	}()
	return join(sb)
}

func u0094() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := G[byte]{id: 1, log: &sb, d: nil}
		g.M(cr, x8)
		g.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0095() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mp(nil)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0096() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mm(nil)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0097() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.M16v(-2, x8, -300, 9, 3, 3, -3, 1<<63, x32, cf, cs, false, 'a'+1, 'a', ci, ci)
		e.id = 2
		x8 = 99
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0098() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mb(c8, c8)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0099() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Marr([...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
		e.id = 2
	}()
	return join(sb)
}

func u0100() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		t.Mm(mp, nil)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0101() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Mrune('a'+1, cr)
		t.id = 2
	}()
	return join(sb)
}

func u0102() string {
	var sb []string
	func() {
		xr := 'x'
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mrune(65, cr, xr)
		ts[1].id = 2
		k = 0
		xr = 'y'
	}()
	return join(sb)
}

func u0103() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mif(N(1))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0104() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mi(xi, 5, -3, int64(xi))
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0105() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(ci)
		g.id = 2
	}()
	return join(sb)
}

func u0106() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0107() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mif(N(1))
	}()
	return join(sb)
}

func u0108() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs + "!")
		g.id = 2
	}()
	return join(sb)
}

func u0109() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs, "", cs+"!")
	}()
	return join(sb)
}

func u0110() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(1<<3, cf, "s", 7)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0111() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M17(-2, ci, -300, 9, 3, 1<<31, 5, 1<<63, 0.5, ci, Str("c"), false, cr, 7, Sec, 1.0, pn)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0112() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1)
		g.id = 2
	}()
	return join(sb)
}

func u0113() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix3(mix3())
		h.t.id = 2
	}()
	return join(sb)
}

func u0114() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: d}
		f := t.Mdur
		go f(2*Sec, xd, Sec, xd)
		t.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0115() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(ci)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0116() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl([]int{1, 2}, nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0117() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		g.M("")
		g.id = 2
	}()
	return join(sb)
}

func u0118() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many(cf, xp)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0119() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mif()
	}()
	return join(sb)
}

func u0120() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mp(nil, nil, pn)
		p.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0121() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mi(ci)
		t.id = 2
	}()
	return join(sb)
}

func u0122() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go (*p).M17(1, 'b', ci, 1<<15, 'q', 1<<31, 5, ci, ci, xf, "a"+"b", true, 'r', 'a'+1, 2*Sec, 2i, pn)
		p.id = 2
		xf = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0123() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(xf)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0124() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Merr()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0125() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, cst)
		<-d
	}()
	return join(sb)
}

func u0126() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(7.0, Str("c"), false, 'a', c8)
		e.id = 2
	}()
	return join(sb)
}

func u0127() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(5, xd, 2*Sec)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0128() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mstr(Str("c"), string(rune(65)), string(rune(65)))
	}()
	return join(sb)
}

func u0129() string {
	var sb []string
	func() {
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mdur(xd, 5, 5)
		t.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0130() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0131() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(Sec, Sec)
		h.t.id = 2
	}()
	return join(sb)
}

func u0132() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf(0.5)
		e.id = 2
	}()
	return join(sb)
}

func u0133() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Merr(xe, xe, errors.New("e"), xe)
		e.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0134() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(0x7f, 1<<3, 7.0)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0135() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, c8)
		<-d
	}()
	return join(sb)
}

func u0136() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mp(nil, &n, pn)
		ts[0].id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0137() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Many(cf, cs, nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0138() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M('r', 'r', ci)
		g.id = 2
	}()
	return join(sb)
}

func u0139() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M(Str("c"), cs, xs)
		g.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0140() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('r', 'a'+1)
		e.id = 2
	}()
	return join(sb)
}

func u0141() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mdur(Sec, 5, Sec)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0142() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Ms("", "a"+"b", cst)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0143() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		n := 5
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.M17(ci, x8, 'q', 1<<15, ci, 1<<31, ci, 3, 1, 1, cs, B(xi > 3), cr, 'a', 2*Sec, true, &n)
		e.id = 2
		x8 = 99
		xi = 99
		n = 99
	}()
	return join(sb)
}

func u0144() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Merr(xe)
		ts[0].id = 2
		xe = nil
	}()
	return join(sb)
}

func u0145() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mp(t, nil)
		t.id = 2
	}()
	return join(sb)
}

func u0146() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		go T{id: 1, log: &sb, d: d}.Mif(xn, N(1))
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0147() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		go T{id: 1, log: &sb, d: d}.Msl([]int{1, 2}, sl[:1], sl[:1], []int{1, 2})
		<-d
	}()
	return join(sb)
}

func u0148() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Merr(nil, xe)
		ts[1].id = 2
		k = 0
		xe = nil
	}()
	return join(sb)
}

func u0149() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mmix3(c8, cst, B(xi > 3))
		h.t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0150() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mmix3('b', "a"+"b", cb)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0151() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(cr, cst, xb, cf, cst)
		t.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0152() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mi
		for i := 0; i < 2; i++ {
			defer f('r')
		}
		t.id = 2
	}()
	return join(sb)
}

func u0153() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(byte(xi), Str("c"), xb, 1, N(2))
		e.id = 2
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0154() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Ms("a" + "b")
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0155() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl([]int{1, 2}, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0156() string {
	var sb []string
	func() {
		xb := B(true)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mbool(1 < 2, xb, true)
		h.t.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0157() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Marr([2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0158() string {
	var sb []string
	func() {
		xn := N(4)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mif(N(1), xn)
		e.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0159() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cst, cst, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0160() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mp()
		<-d
	}()
	return join(sb)
}

func u0161() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(Str("c"), "a"+"b", cst)
		t.id = 2
	}()
	return join(sb)
}

func u0162() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go Str("lit").RecS(&sb, d, xs, "")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0163() string {
	var sb []string
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mbool(B(xi > 3), 1 < 2)
		p.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0164() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0165() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Marr([...]byte{3, 4})
	}()
	return join(sb)
}

func u0166() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mif(nil, xn)
		e.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0167() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Msl(sl[:1], sl[:1])
		ts[0].id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0168() string {
	var sb []string
	func() {
		x64 := int64(64)
		xf := 2.25
		xs := Str("xs")
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.M17(ci, 9, -300, 9, xr, 3, x64, 1<<63, cf, xf, xs, cb, 'r', 7, 5, 7, nil)
		e.id = 2
		x64 = 99
		xf = 99
		xs = "changed"
		xr = 'y'
	}()
	return join(sb)
}

func u0169() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xr := 'x'
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.M16v('a', 'b', -300, 'z', xr, 1<<31, 5, 3, cf, float64(x32), "", true, cr, 7.0, ci, 'z', 1<<15)
		e.id = 2
		x32 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0170() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mp(nil, &n, pn)
		m["k"] = T{id: 2, log: &sb, d: d}
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0171() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		go T.Mfn(t, func() int { return 3 }, func() int { return xi }, nil, func() int { return 3 })
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0172() string {
	var sb []string
	func() {
		xf := 2.25
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mf(1, 'a', xf)
		ts[1].id = 2
		k = 0
		xf = 99
	}()
	return join(sb)
}

func u0173() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "a"+"b", "")
		xs = "changed"
	}()
	return join(sb)
}

func u0174() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mdur(ci, 5)
	}()
	return join(sb)
}

func u0175() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Ms(cs + "!")
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0176() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mdur(2*Sec, 5)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0177() string {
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

func u0178() string {
	var sb []string
	func() {
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f(xr, 65)
		t.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0179() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mrune(cr, cr, 'r')
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0180() string {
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

func u0181() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.M16v('a', 'b', -300, 1<<15, 'q', 3, ci, 3, ci, cf, "lit", !cb, 'a'+1, 0x7f, ci, 1<<15)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0182() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		go T{id: 1, log: &sb, d: d}.Mstr(cs, "lit", xstr, cs)
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0183() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[float64]{id: 1, log: &sb, d: d}
		go g.M(1e3, 2.5)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0184() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		defer mkT(1, &sb, nil).Msl(sl)
		sl[0] = 99
	}()
	return join(sb)
}

func u0185() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, "")
	}()
	return join(sb)
}

func u0186() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mst(P{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0187() string {
	var sb []string
	func() {
		xb := B(true)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mbool(1 < 2, xb, xb, true, 1 < 2)
		ts[0].id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0188() string {
	var sb []string
	func() {
		xb := B(true)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		m["k"].Mfix(ci, cs, cb, 'a', xb)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xb = !xb
	}()
	return join(sb)
}

func u0189() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mm()
		ts[0].id = 2
	}()
	return join(sb)
}

func u0190() string {
	var sb []string
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mif
		defer f(xn, N(1), xn)
		t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0191() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Msl(sl[:1])
		p.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0192() string {
	var sb []string
	func() {
		xd := Dur(3)
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M17(ci, 9, 3, ci, ci, 1<<31, 1<<40, 3, 1, 1, "", false, 'a'+1, 1<<3, xd, true, pn)
		e.id = 2
		xd = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0193() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, "lit")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0194() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.Rec(&sb, d, 1<<3, 1<<3, 7.0)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0195() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mrune(65, cr)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0196() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mb
		defer f(bytes3())
		t.id = 2
	}()
	return join(sb)
}

func u0197() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer T{id: 1, log: &sb, d: nil}.Mmix3(x8, cs+"!", 1 < 2)
		x8 = 99
	}()
	return join(sb)
}

func u0198() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms("", Str("c"))
		t.id = 2
	}()
	return join(sb)
}

func u0199() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		defer mkT(1, &sb, nil).Mfn(fn, func() int { return xi }, fn)
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0200() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mf(1, 2.5, cf)
		e.id = 2
	}()
	return join(sb)
}

func u0201() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		go t.Mp(pn, &n)
		t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0202() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Merr(nil, errors.New("e"), xe)
		e.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0203() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mb('a'+1, cr, x8, x8)
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0204() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mfn()
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0205() string {
	var sb []string
	func() {
		xi := 11
		x64 := int64(64)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		for i := 0; i < 2; i++ {
			defer m["k"].Mi(i, 5, x64, int64(xi))
		}
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
		x64 = 99
	}()
	return join(sb)
}

func u0206() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go T{id: 1, log: &sb, d: d}.Mfix(c8, cs+"!", B(xi > 3), 1<<3, int64(5))
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0207() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go cst.Rec(&sb, d, c8, byte(xi), ci)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0208() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Msl(t, []int{1, 2}, sl)
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0209() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many(cr)
		e.id = 2
	}()
	return join(sb)
}

func u0210() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mst()
		e.id = 2
	}()
	return join(sb)
}

func u0211() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").Rec(&sb, d, 0x7f, cr)
		<-d
	}()
	return join(sb)
}

func u0212() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: d}
		go t.Mf(x32, 'a', float64(x32), xf)
		t.id = 2
		xf = 99
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0213() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mfix(t, 7, cst, false, 1<<3, 7)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0214() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(2 * Sec)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0215() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mif()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0216() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl([]int{1, 2}, sl, []int{1, 2}, sl)
		ts[1].id = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0217() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mf(ci, 1e3, 1e3, ci, cf)
		e.T.id = 2
	}()
	return join(sb)
}

func u0218() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfn
		defer f(func() int { return 3 })
		t.id = 2
	}()
	return join(sb)
}

func u0219() string {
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

func u0220() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(x8, xp, P{1, 2})
		t.id = 2
		x8 = 99
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0221() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		go T{id: 1, log: &sb, d: d}.Mstr(cs, xstr, cs)
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0222() string {
	var sb []string
	func() {
		strs := []Str{"p", "q"}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Ms(strs...)
		e.id = 2
		strs[0] = "changed"
	}()
	return join(sb)
}

func u0223() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(xd, 5)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0224() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mfn()
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0225() string {
	var sb []string
	func() {
		i64s := []int64{7, 8}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mi(5, i64s...)
		e.id = 2
		i64s[0] = 99
	}()
	return join(sb)
}

func u0226() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0227() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Merr(errors.New("e"), errors.New("e"), errors.New("e"))
		h.t.id = 2
	}()
	return join(sb)
}

func u0228() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, 0x7f, cr, cr)
	}()
	return join(sb)
}

func u0229() string {
	var sb []string
	func() {
		xb := B(true)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mbool(1 < 2, true, 1 < 2, xb)
		p.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0230() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mstr(Str("c"), xstr, string(rune(65)), cs)
		e.T.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0231() string {
	var sb []string
	func() {
		n := 5
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mp(&n)
		ts[0].id = 2
		n = 99
	}()
	return join(sb)
}

func u0232() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Many([]int{1})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0233() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mb(bytes3())
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0234() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mbool
		defer f(true, cb, B(xi > 3), !cb)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0235() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many(pn)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0236() string {
	var sb []string
	func() {
		n := 5
		defer mkT(1, &sb, nil).Mmix(9, "lit", !cb, 0.5, &n, "s", ci)
		n = 99
	}()
	return join(sb)
}

func u0237() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mif
		defer f(N(1))
		t.id = 2
	}()
	return join(sb)
}

func u0238() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xr := 'x'
		xd := Dur(3)
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.M16v('a', x8, ci, 1<<15, 'q', 3, -3, 1<<63, 1, 2.5, cs, !cb, xr, x8, xd, 9)
		h.t.id = 2
		x8 = 99
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0239() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mm(nil, mp)
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0240() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, "")
		<-d
	}()
	return join(sb)
}

func u0241() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mstr(cs+"!", cs+"?", cs)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0242() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, cs+"!", "a"+"b")
		<-d
	}()
	return join(sb)
}

func u0243() string {
	var sb []string
	func() {
		xd := Dur(3)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mdur(t, Sec, xd, 5, 5, Sec)
		t.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0245() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfix(cr, "", !cb, 'a', true)
		t.id = 2
	}()
	return join(sb)
}

func u0246() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mst(P{}, xp, P{}, P{1, 2})
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0247() string {
	var sb []string
	func() {
		xs := Str("xs")
		xb := B(true)
		defer mkT(1, &sb, nil).Mfix(cr, xs, xb, cf, cs)
		xs = "changed"
		xb = !xb
	}()
	return join(sb)
}

func u0248() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		defer T{id: 1, log: &sb, d: nil}.Mfix(c8, "a"+"b", !cb, float64(x32), cb)
		x32 = 99
	}()
	return join(sb)
}

func u0249() string {
	var sb []string
	func() {
		for i := 0; i < 2; i++ {
			defer T{id: 1, log: &sb, d: nil}.Mi(i, 5, ci)
		}
	}()
	return join(sb)
}

func u0250() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Many(1 << 3)
		h.t.id = 2
	}()
	return join(sb)
}

func u0251() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Merr(nil)
		t.id = 2
	}()
	return join(sb)
}

func u0252() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Ms("", "lit")
		<-d
	}()
	return join(sb)
}

func u0253() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		for i := 0; i < 2; i++ {
			defer m["k"].Mi(i, 'r', 1<<40, 2.0, 2.0)
		}
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0254() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Many()
		e.id = 2
	}()
	return join(sb)
}

func u0255() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mbool
		defer f(!cb, false, !cb, false)
		t.id = 2
	}()
	return join(sb)
}

func u0256() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs, Str("c"))
	}()
	return join(sb)
}

func u0257() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mdur(xd, 5, 2*Sec, xd, 2*Sec)
		ts[0].id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0258() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Mdur(5, 5)
		p.id = 2
	}()
	return join(sb)
}

func u0259() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		go T.Mp(t, &n, nil, nil, pn)
		t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0260() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(2.5, 2.5, xf, cf)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0261() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(nil, nil, N(1), N(1))
		p.id = 2
	}()
	return join(sb)
}

func u0262() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mif(nil, nil)
	}()
	return join(sb)
}

func u0263() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M("s", N(2))
		g.id = 2
	}()
	return join(sb)
}

func u0264() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		f(1.0)
		t.id = 2
	}()
	return join(sb)
}

func u0265() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(xs, cst, cs)
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0266() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		go mkT(1, &sb, d).Mm(map[string]int{"a": 1}, mp, nil, nil)
		<-d
	}()
	return join(sb)
}

func u0267() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mb()
		e.id = 2
	}()
	return join(sb)
}

func u0268() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		g.M(Sec, 2*Sec, 2*Sec)
		g.id = 2
	}()
	return join(sb)
}

func u0269() string {
	var sb []string
	func() {
		xb := B(true)
		defer mkT(1, &sb, nil).Many(xb, Sec, xb)
		xb = !xb
	}()
	return join(sb)
}

func u0270() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mb
		go f('a' + 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0271() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mbool(false, false, !cb)
		t.id = 2
	}()
	return join(sb)
}

func u0272() string {
	var sb []string
	func() {
		xr := 'x'
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mrune('a'+1, xr)
		h.t.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0273() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Mb(1<<3, ci, x8, byte(xi))
		p.id = 2
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0274() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf(cf, 1<<3, ci)
		e.id = 2
	}()
	return join(sb)
}

func u0275() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Ms(cs)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0276() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "lit", Str("c"), "a"+"b")
	}()
	return join(sb)
}

func u0277() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Mst(P{})
		e.T.id = 2
	}()
	return join(sb)
}

func u0278() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0279() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Marr(t, [...]byte{3, 4}, [2]byte{1, 2})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0280() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Merr(xe)
		e.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0281() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(0x7f)
		t.id = 2
	}()
	return join(sb)
}

func u0282() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Ms(cst, "a"+"b")
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0283() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M(1 < 2, true)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0284() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		x32 := float32(0.5)
		xs := Str("xs")
		xb := B(true)
		xr := 'x'
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go (*p).M17(ci, 9, ci, ci, xr, ci, 'r', 1<<63, x32, xf, xs, cb, cr, 7.0, ci, xb, pn)
		p.id = 2
		xf = 99
		x32 = 99
		xs = "changed"
		xb = !xb
		xr = 'y'
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0285() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		defer T{id: 1, log: &sb, d: nil}.Mfix('a', Str("c"), 1 < 2, float64(x32), 2.5)
		x32 = 99
	}()
	return join(sb)
}

func u0286() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: d}
		go t.Many(xp)
		t.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0287() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Marr([...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
	}()
	return join(sb)
}

func u0288() string {
	var sb []string
	func() {
		x8 := byte(8)
		xf := 2.25
		xb := B(true)
		xr := 'x'
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.M17(1, x8, 'q', ci, xr, 3, 1<<40, ci, 1, xf, "", xb, xr, c8, Sec, Sec, &n)
		e.id = 2
		x8 = 99
		xf = 99
		xb = !xb
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0289() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfn(nil, fn, fn, func() int { return xi })
		p.id = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0290() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mfn(nil, func() int { return 3 })
	}()
	return join(sb)
}

func u0291() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(5, Sec, ci, 5)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0292() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mfn(fn, fn, func() int { return 3 })
		ts[0].id = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0293() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		xs := Str("xs")
		xb := B(true)
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(cr, Str("c"), xb, xf, xs)
		t.id = 2
		xf = 99
		xs = "changed"
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0294() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mrune(65, 'r', cr)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0295() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(nil...)
		t.id = 2
	}()
	return join(sb)
}

func u0296() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		defer t.Many(2i, 'a'+1, xs, P{1, 2})
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0297() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: nil}
		for i := 0; i < 2; i++ {
			defer g.M(cb, B(xi > 3), xb, xb)
		}
		g.id = 2
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0298() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Mst(P{X: 1})
		e.T.id = 2
	}()
	return join(sb)
}

func u0299() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Msl(sl, sl[:1], []int{1, 2}, nil)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0300() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mcx(1, 2i)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0301() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.M16v(ci, 9, 'q', 1<<15, ci, 3, 'r', 1<<63, x32, 1<<3, Str("c"), cb, 65, c8, 2*Sec, 9, 'z')
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0302() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, xs, cs+"!")
		xs = "changed"
	}()
	return join(sb)
}

func u0303() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Merr(xe, errors.New("e"), xe, nil)
		ts[0].id = 2
		xe = nil
	}()
	return join(sb)
}

func u0304() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mstr("lit", xstr)
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0305() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(x8, "a"+"b", false, 2.5, 2i)
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0306() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mp(nil)
		e.id = 2
	}()
	return join(sb)
}

func u0307() string {
	var sb []string
	func() {
		xi := 11
		x64 := int64(64)
		defer mkT(1, &sb, nil).Mi(xi, x64, -3, ci, -3)
		xi = 99
		x64 = 99
	}()
	return join(sb)
}

func u0308() string {
	var sb []string
	func() {
		xn := N(4)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(xn, xn, N(1))
		p.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0309() string {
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

func u0310() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Merr(xe, errors.New("e"))
		m["k"] = T{id: 2, log: &sb, d: nil}
		xe = nil
	}()
	return join(sb)
}

func u0311() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(c8, Str("c"), xb, 1e3, 7)
		t.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0312() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(cst, c8, cf)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0313() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Marr([2]byte{1, 2})
		h.t.id = 2
	}()
	return join(sb)
}

func u0314() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M(xb, !cb, !cb)
		g.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0315() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		n := 5
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).M17(-2, c8, -300, 9, xr, 1<<31, ci, ci, 1, cf, "", B(xi > 3), cr, 'a', ci, Sec, &n)
		p.id = 2
		xi = 99
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0316() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(ci, "lit", true)
		e.id = 2
	}()
	return join(sb)
}

func u0317() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mi(two())
		e.id = 2
	}()
	return join(sb)
}

func u0318() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Many(t, ci)
		t.id = 2
	}()
	return join(sb)
}

func u0319() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Many(true)
		t.id = 2
	}()
	return join(sb)
}

func u0320() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Ms(cs+"!", cst, cst)
		e.id = 2
	}()
	return join(sb)
}

func u0321() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mst(t, P{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0322() string {
	var sb []string
	func() {
		xs := Str("xs")
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mstr(t, xs, cs, string(rune(65)), xstr)
		t.id = 2
		xs = "changed"
		xstr = "changed"
	}()
	return join(sb)
}

func u0323() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: d}
		go g.M(false, xb)
		g.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0324() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mi(two())
		t.id = 2
	}()
	return join(sb)
}

func u0325() string {
	var sb []string
	func() {
		xstr := "xstr"
		defer mkT(1, &sb, nil).Mi(len(xstr))
		xstr = "changed"
	}()
	return join(sb)
}

func u0326() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mstr("", cs, cs)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0327() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mif(nil, nil)
		h.t.id = 2
	}()
	return join(sb)
}

func u0328() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		xr := 'x'
		p := &T{id: 1, log: &sb, d: d}
		go (*p).M17(ci, ci, -300, 1<<15, xr, ci, 'r', 1<<63, ci, ci, xs, false, 65, 'a', 2*Sec, cb, nil)
		p.id = 2
		xs = "changed"
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0329() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1, 'a', cf, cf)
		g.id = 2
	}()
	return join(sb)
}

func u0330() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Many(pn, pn)
		ts[0].id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0331() string {
	var sb []string
	func() {
		xn := N(4)
		defer T{id: 1, log: &sb, d: nil}.Mif(N(1), N(1), xn)
		xn = 99
	}()
	return join(sb)
}

func u0332() string {
	var sb []string
	func() {
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mbool(false, B(xi > 3), true)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
	}()
	return join(sb)
}

func u0333() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Msl(sl[:1])
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0334() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		x32 := float32(0.5)
		xr := 'x'
		xd := Dur(3)
		n := 5
		pn := &n
		defer mkT(1, &sb, nil).M17(ci, c8, 3, 1<<15, xr, 1<<31, int64(xi), 1<<63, x32, xf, cs, !cb, xr, byte(xi), xd, pn, nil)
		xi = 99
		xf = 99
		x32 = 99
		xr = 'y'
		xd = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0335() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mi(two())
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0336() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mmix(x8, cs, true, cf, pn, ci, 9, 9, 'z')
		ts[0].id = 2
		x8 = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0337() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(cr, 7, 'a'+1)
		g.id = 2
	}()
	return join(sb)
}

func u0338() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfn(fn, fn)
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0339() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Many(cb)
		<-d
	}()
	return join(sb)
}

func u0340() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl(nil)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0341() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Ms(t, "", Str("c"), "", cs+"!")
		t.id = 2
	}()
	return join(sb)
}

func u0342() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0343() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		fn := func() int { return 9 }
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mfn(func() int { return xi }, fn)
		p.id = 2
		xi = 99
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0344() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mst(P{})
		p.id = 2
	}()
	return join(sb)
}

func u0345() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mp(pn, nil, nil, &n)
		h.t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0346() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mbool(1 < 2, B(xi > 3), true, false)
		h.t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0347() string {
	var sb []string
	func() {
		x8 := byte(8)
		x64 := int64(64)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.M17(-2, 9, 'q', 1<<15, ci, 1<<31, x64, ci, 0.5, ci, "a"+"b", cb, 'r', x8, 5, 2i, nil)
		h.t.id = 2
		x8 = 99
		x64 = 99
	}()
	return join(sb)
}

func u0348() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mi(5, -3, 'r')
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0349() string {
	var sb []string
	func() {
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f(65, 65, cr, cr, xr)
		t.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0350() string {
	var sb []string
	func() {
		xi := 11
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(byte(xi), 7, 7.0)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0351() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Marr(t, [...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0352() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfix
		defer f(x8, "", B(xi > 3), ci, struct{}{})
		t.id = 2
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0353() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Merr(xe)
		h.t.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0354() string {
	var sb []string
	func() {
		x64 := int64(64)
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(x64, 'r', 1<<40)
		g.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0355() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mb(c8, ci, byte(xi))
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0356() string {
	var sb []string
	func() {
		xr := 'x'
		defer T{id: 1, log: &sb, d: nil}.Mrune('r', 'r', xr)
		xr = 'y'
	}()
	return join(sb)
}

func u0357() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl(sl)
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0358() string {
	var sb []string
	func() {
		xi := 11
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn(nil, func() int { return xi })
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0359() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Many(true)
		<-d
	}()
	return join(sb)
}

func u0360() string {
	var sb []string
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(0x7f, cst, 1 < 2, cf, xb)
		t.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0361() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(5, 2.0, 2.0)
		g.id = 2
	}()
	return join(sb)
}

func u0362() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0363() string {
	var sb []string
	func() {
		x64 := int64(64)
		x32 := float32(0.5)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.M16v('a', 9, 3, 'z', ci, 3, x64, ci, x32, ci, "", false, 'r', 'a'+1, ci)
		e.id = 2
		x64 = 99
		x32 = 99
	}()
	return join(sb)
}

func u0364() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfix(c8, "", false, 2.5, pn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0365() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Marr([2]byte{1, 2})
	}()
	return join(sb)
}

func u0366() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mmix3(mix3())
		t.id = 2
	}()
	return join(sb)
}

func u0367() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfix(c8, "", 1 < 2, 2.5, ci)
		e.id = 2
	}()
	return join(sb)
}

func u0368() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Msl(sl[:1])
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0369() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mbool(false, false)
		e.id = 2
	}()
	return join(sb)
}

func u0370() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: d}
		f := t.Mm
		go f(nil, mp)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0371() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mi
		go f(5, -3, ci, -3)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0372() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(cr)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0373() string {
	var sb []string
	func() {
		xi := 11
		x32 := float32(0.5)
		xr := 'x'
		n := 5
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.M17('a', c8, 'q', 9, xr, 3, int64(xi), 3, ci, float64(x32), "", false, xr, 'a'+1, ci, 2.5, &n)
		e.id = 2
		xi = 99
		x32 = 99
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0374() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mbool(false, !cb, cb)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0375() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mb(bytes3())
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0376() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cs, "")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0377() string {
	var sb []string
	func() {
		x8 := byte(8)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		m["k"].Many(x8, 2.5)
		m["k"] = T{id: 2, log: &sb, d: nil}
		x8 = 99
	}()
	return join(sb)
}

func u0378() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mi(-1, 'r', 5, int64(xi), 'r')
		h.t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0379() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mfix(cr, "", 1 < 2, cf, c8)
		p.id = 2
	}()
	return join(sb)
}

func u0380() string {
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

func u0381() string {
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

func u0382() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mbool(false, 1 < 2, true, xb, 1 < 2)
		e.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0383() string {
	var sb []string
	func() {
		x8 := byte(8)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mb('a'+1, 7.0, x8)
		p.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0384() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mmix(t, 9, Str("c"), !cb, cf, nil, "s", 'z', 1<<15, 'z')
		t.id = 2
	}()
	return join(sb)
}

func u0385() string {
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

func u0386() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: d}
		f := t.Mcx
		go f(1, xc)
		t.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0387() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mm(mp, map[string]int{"a": 1})
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0388() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Mm(map[string]int{"a": 1})
		p.id = 2
	}()
	return join(sb)
}

func u0389() string {
	var sb []string
	func() {
		x8 := byte(8)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix3(x8, cs+"!", true)
		p.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0390() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(bytes3())
		p.id = 2
	}()
	return join(sb)
}

func u0391() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		g.M(&n, pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0392() string {
	var sb []string
	func() {
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mrune
		defer f('r', xr, cr)
		t.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0393() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mif()
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0394() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Ms(cs+"!", Str("c"), "", cs+"!")
	}()
	return join(sb)
}

func u0395() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(nil)
		e.id = 2
	}()
	return join(sb)
}

func u0396() string {
	var sb []string
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mif(t, nil, xn, xn)
		t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0397() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Merr(errors.New("e"), nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0398() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Ms("a"+"b", "lit")
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0399() string {
	var sb []string
	func() {
		x64 := int64(64)
		g := G[int64]{id: 1, log: &sb, d: nil}
		g.M('r', x64, -3)
		g.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0400() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: d}
		go t.Mf(x32, 2.5, 2.5)
		t.id = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0401() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mp(nil, nil)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0402() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(7, 'a')
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0403() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mm(nil, mp)
		e.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0404() string {
	var sb []string
	func() {
		xb := B(true)
		mkT(1, &sb, nil).Mfix(1<<3, Str("c"), xb, cf, int64(5))
		xb = !xb
	}()
	return join(sb)
}

func u0405() string {
	var sb []string
	func() {
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.M16v('a', ci, ci, 9, 'q', 1<<31, -3, ci, cf, 1e3, "lit", xb, cr, 7, ci, 9, 9, 9)
		e.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0406() string {
	var sb []string
	func() {
		xs := Str("xs")
		p := &T{id: 1, log: &sb, d: nil}
		p.Ms(xs)
		p.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0407() string {
	var sb []string
	func() {
		xi := 11
		x64 := int64(64)
		n := 5
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].M17(-2, ci, -300, 9, ci, 3, x64, 3, ci, 'a', Str("c"), B(xi > 3), 'r', 7, Sec, cb, &n)
		ts[0].id = 2
		xi = 99
		x64 = 99
		n = 99
	}()
	return join(sb)
}

func u0408() string {
	var sb []string
	func() {
		xi := 11
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(7, byte(xi), c8)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0409() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix3(mix3())
		h.t.id = 2
	}()
	return join(sb)
}

func u0410() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mcx(1+2i, 1, xc)
		t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0411() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(5)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0412() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Marr([2]byte{1, 2}, [...]byte{3, 4})
		e.id = 2
	}()
	return join(sb)
}

func u0413() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 1<<3, ci, 7)
		xs = "changed"
	}()
	return join(sb)
}

func u0414() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M('a'+1, 'a'+1, "s")
		g.id = 2
	}()
	return join(sb)
}

func u0415() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		g.M(ci, nil)
		g.id = 2
	}()
	return join(sb)
}

func u0416() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl(nil, []int{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0417() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(Sec, 2*Sec, xd, xd)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0418() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfn(fn, func() int { return xi })
		t.id = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0419() string {
	var sb []string
	func() {
		x64 := int64(64)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi('r', x64)
		p.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0420() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('a'+1, 65)
		e.T.id = 2
	}()
	return join(sb)
}

func u0421() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mm(nil, map[string]int{"a": 1}, nil, mp)
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0422() string {
	var sb []string
	func() {
		xi := 11
		xd := Dur(3)
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(ci, ci, 'q', 'z', ci, 1<<31, int64(xi), ci, ci, ci, "", true, 65, ci, xd, cst, pn)
		ts[1].id = 2
		k = 0
		xi = 99
		xd = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0423() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Ms
		f(cs + "!")
		t.id = 2
	}()
	return join(sb)
}

func u0424() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mfn(nil, nil, func() int { return xi })
		h.t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0425() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix3(mix3())
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0426() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mcx(1)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0427() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mb(c8, 1<<3)
		<-d
	}()
	return join(sb)
}

func u0428() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Merr(errors.New("e"), errors.New("e"))
		h.t.id = 2
	}()
	return join(sb)
}

func u0429() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.M17(1, 9, ci, 'z', 3, 3, 2.0, 3, x32, 1e3, cs, true, 65, 7, Sec, 2.5, nil)
		e.T.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0430() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mfix(7, cs+"!", !cb, 1, cr)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0431() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		f := t.M16v
		defer f(-2, x8, ci, 'z', ci, ci, ci, 3, cf, ci, xs, 1 < 2, 65, c8, 2*Sec, 9)
		t.id = 2
		x8 = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0432() string {
	var sb []string
	func() {
		xs := Str("xs")
		xstr := "xstr"
		defer T{id: 1, log: &sb, d: nil}.Mstr(xs, string(rune(65)), "lit", "lit", xstr)
		xs = "changed"
		xstr = "changed"
	}()
	return join(sb)
}

func u0433() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cst, Str("c"))
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0434() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M('a' + 1)
		g.id = 2
	}()
	return join(sb)
}

func u0435() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mst()
		p.id = 2
	}()
	return join(sb)
}

func u0436() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xi := 11
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mmix3(x8, "lit", B(xi > 3))
		p.id = 2
		x8 = 99
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0437() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mmix3(t, x8, Str("c"), cb)
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0438() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0439() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Merr(errors.New("e"))
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0440() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		go T.Mb(t, x8)
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0441() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, c8, ci)
		<-d
	}()
	return join(sb)
}

func u0442() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mdur(5, xd, 5, 5)
		m["k"] = T{id: 2, log: &sb, d: d}
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0443() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(xc, 1, xc)
		e.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0444() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mf(x32, cf, 1<<3, 1e3, ci)
		e.T.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0445() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		T.Mfix(t, 7, cst, false, 2.5, xs)
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0446() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mrune(cr, 65)
		e.id = 2
	}()
	return join(sb)
}

func u0447() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Ms("lit")
	}()
	return join(sb)
}

func u0448() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(ci, 5, xd, xd)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0449() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(ci)
		t.id = 2
	}()
	return join(sb)
}

func u0450() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Merr(xe, xe, errors.New("e"))
		ts[1].id = 2
		k = 0
		xe = nil
	}()
	return join(sb)
}

func u0451() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mbool(xb, xb, B(xi > 3), 1 < 2)
		e.id = 2
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0452() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Msl()
		e.T.id = 2
	}()
	return join(sb)
}

func u0453() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(nil, mp)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0454() string {
	var sb []string
	func() {
		xi := 11
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(byte(xi), cst, cb, float64(x32), cf)
		t.id = 2
		xi = 99
		x32 = 99
	}()
	return join(sb)
}

func u0455() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms("a" + "b")
		t.id = 2
	}()
	return join(sb)
}

func u0456() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Msl(sl, sl[:1], nil)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0457() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl([]int{1, 2})
		h.t.id = 2
	}()
	return join(sb)
}

func u0458() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		defer xs.Rec(&sb, nil, x8)
		x8 = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0459() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M("a"+"b", xs, cs)
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0460() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M16v(1, 'b', ci, ci, 'q', 3, 1<<40, 1<<63, 1, 2.5, "", 1 < 2, 'a'+1, 'a'+1, ci, 9, ci)
		e.T.id = 2
	}()
	return join(sb)
}

func u0461() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mst(t, P{X: 1}, P{})
		t.id = 2
	}()
	return join(sb)
}

func u0462() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, "a"+"b", cs+"!")
		<-d
	}()
	return join(sb)
}

func u0463() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 'a', ci)
	}()
	return join(sb)
}

func u0464() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Many()
	}()
	return join(sb)
}

func u0465() string {
	var sb []string
	func() {
		x8 := byte(8)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Many(ci, x8, 1.0, Sec)
		ts[1].id = 2
		k = 0
		x8 = 99
	}()
	return join(sb)
}

func u0466() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Many(cb)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0467() string {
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

func u0468() string {
	var sb []string
	func() {
		xs := Str("xs")
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mmix3(ci, xs, !cb)
		h.t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0469() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mrune('r', 65, cr)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0470() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		x64 := int64(64)
		x32 := float32(0.5)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M17(-2, x8, ci, 9, 'q', 1<<31, x64, ci, 0.5, float64(x32), "lit", true, 'r', 0x7f, Sec, cr, nil)
		m["k"] = T{id: 2, log: &sb, d: d}
		x8 = 99
		x64 = 99
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0471() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0472() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(0x7f, 'a'+1, 1<<3, cr)
		g.id = 2
	}()
	return join(sb)
}

func u0473() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Many(cr, int64(5), 2i, int64(5))
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0474() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf(ci, 1, 2.5)
		p.id = 2
	}()
	return join(sb)
}

func u0475() string {
	var sb []string
	func() {
		T{id: 1, log: &sb, d: nil}.Mb(bytes3())
	}()
	return join(sb)
}

func u0476() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Msl([]int{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0477() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Marr()
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0478() string {
	var sb []string
	func() {
		x64 := int64(64)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mi(t, ci, x64)
		t.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0479() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(&n, pn, pn, pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0480() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xr := 'x'
		xd := Dur(3)
		n := 5
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.M17(ci, 'b', ci, 'z', 3, 3, int64(xi), 1<<63, 0.5, 1e3, "", false, xr, 7.0, xd, 'a'+1, &n)
		e.T.id = 2
		xi = 99
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0481() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		xs := Str("xs")
		xb := B(true)
		xr := 'x'
		xd := Dur(3)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M16v(1, x8, 'q', 'z', xr, 3, 2.0, 1<<63, x32, 2.5, xs, xb, xr, cr, xd, 9, 'z', ci, 'z')
		m["k"] = T{id: 2, log: &sb, d: d}
		x8 = 99
		x32 = 99
		xs = "changed"
		xb = !xb
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0482() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(1, xc, 1)
		e.T.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0483() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(cr, cs+"!", cb, 1<<3, cb)
		t.id = 2
	}()
	return join(sb)
}

func u0484() string {
	var sb []string
	func() {
		xstr := "xstr"
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mstr(cst, cs, "lit", "lit", cs, xstr)
		ts[0].id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0485() string {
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

func u0486() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, cs+"!", cst)
		<-d
	}()
	return join(sb)
}

func u0487() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "", xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0488() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, "lit")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0489() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mbool(!cb)
	}()
	return join(sb)
}

func u0490() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mrune(65, 'r', cr)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0491() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mrune('a'+1, 65, cr)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0492() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(nil, fn)
		e.T.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0493() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		g.M(cs+"!", xs, cs+"!", "a"+"b")
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0494() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Many(P{1, 2})
		<-d
	}()
	return join(sb)
}

func u0495() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mp(nil)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0496() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mp(nil)
		p.id = 2
	}()
	return join(sb)
}

func u0497() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(float64(x32), 1e3)
		g.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0498() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(xs, Str("c"))
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0499() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(xd, 2*Sec, xd)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0500() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(fn)
		e.T.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0501() string {
	var sb []string
	func() {
		xd := Dur(3)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mdur(Sec, 2*Sec, xd, 2*Sec)
		ts[1].id = 2
		k = 0
		xd = 99
	}()
	return join(sb)
}

func u0502() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mstr
		go f("lit", cs+"?", cs+"?", cs)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0503() string {
	var sb []string
	func() {
		xb := B(true)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(ci, "a"+"b", xb)
		e.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0504() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mrune(t, 'a'+1, 'a'+1)
		t.id = 2
	}()
	return join(sb)
}

func u0505() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mi(ci, 2.0, 2.0)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0506() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mst()
		e.id = 2
	}()
	return join(sb)
}

func u0507() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		defer f(ci, 2*Sec, 5, ci, ci)
		t.id = 2
	}()
	return join(sb)
}

func u0508() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(cb, ci)
		g.id = 2
	}()
	return join(sb)
}

func u0509() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Many('r', 2i, 1<<3)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0510() string {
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

func u0511() string {
	var sb []string
	func() {
		xs := Str("xs")
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Many(xs, nil)
		e.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0512() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		for i := 0; i < 2; i++ {
			defer e.Mi(i, 5)
		}
		e.id = 2
	}()
	return join(sb)
}

func u0513() string {
	var sb []string
	func() {
		bs := []byte{1, 2}
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(bs...)
		t.id = 2
		bs[0] = 99
	}()
	return join(sb)
}

func u0514() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mp(pn)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0515() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 7)
	}()
	return join(sb)
}

func u0516() string {
	var sb []string
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: nil}
		g.M(1 < 2, xb)
		g.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0517() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mcx(2i, 1+2i)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0518() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, "", xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0519() string {
	var sb []string
	func() {
		T{id: 1, log: &sb, d: nil}.Mi(5, 'r', -3)
	}()
	return join(sb)
}

func u0520() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mstr(Str("c"), cs, string(rune(65)), cs+"?")
		<-d
	}()
	return join(sb)
}

func u0521() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Ms()
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0522() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mfn(func() int { return xi }, nil)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0523() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mstr("lit", "lit")
	}()
	return join(sb)
}

func u0524() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0525() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf(0.5, 1<<3)
		p.id = 2
	}()
	return join(sb)
}

func u0526() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Msl(sl, nil, nil, sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0527() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mcx(2i)
		e.id = 2
	}()
	return join(sb)
}

func u0528() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mi(5, 'r')
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0529() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		defer mkT(1, &sb, nil).Mm(map[string]int{"a": 1}, nil, mp)
		mp["k"] = 99
	}()
	return join(sb)
}

func u0530() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Marr([...]byte{3, 4})
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0531() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(1 < 2, 1 < 2)
		g.id = 2
	}()
	return join(sb)
}

func u0532() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Marr([2]byte{1, 2}, [2]byte{1, 2})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0533() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms()
		t.id = 2
	}()
	return join(sb)
}

func u0534() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0535() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		defer cst.Rec(&sb, nil, 'a', x8, byte(xi))
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0536() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mstr(Str("c"), "lit", string(rune(65)), cs+"?")
		e.T.id = 2
	}()
	return join(sb)
}

func u0537() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mmix3(ci, "a"+"b", cb)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0538() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		p := &T{id: 1, log: &sb, d: d}
		go p.Mst(xp, P{X: 1}, P{1, 2})
		p.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0539() string {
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

func u0540() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mi(two())
		e.id = 2
	}()
	return join(sb)
}

func u0541() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mmix3(mix3())
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0542() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mmix3(mix3())
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0543() string {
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

func u0544() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		xr := 'x'
		xd := Dur(3)
		n := 5
		pn := &n
		defer T{id: 1, log: &sb, d: nil}.M17(-2, x8, 'q', 1<<15, xr, 3, int64(xi), ci, cf, ci, "", 1 < 2, xr, byte(xi), xd, nil, pn)
		x8 = 99
		xi = 99
		xr = 'y'
		xd = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0545() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(7)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0546() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(fn, func() int { return 3 })
		m["k"] = T{id: 2, log: &sb, d: nil}
		fn = nil
	}()
	return join(sb)
}

func u0547() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(xd, Sec)
		g.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0548() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mf(1, 1<<3, ci)
	}()
	return join(sb)
}

func u0549() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Many(2.5)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0550() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(map[string]int{"a": 1})
		t.id = 2
	}()
	return join(sb)
}

func u0551() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.M16v(-2, x8, -300, 1<<15, ci, ci, -3, ci, x32, 2.5, cs, !cb, 'r', ci, ci, 'z')
		e.T.id = 2
		x8 = 99
		x32 = 99
	}()
	return join(sb)
}

func u0552() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl(nil)
		h.t.id = 2
	}()
	return join(sb)
}

func u0553() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl(sl, sl)
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0554() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfn
		defer f(func() int { return xi }, fn, nil, nil)
		t.id = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0555() string {
	var sb []string
	func() {
		xstr := "xstr"
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr(Str("c"), cs+"?", cs+"?", xstr, "lit")
		p.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0556() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mstr
		go f("a"+"b", string(rune(65)), cs)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0557() string {
	var sb []string
	func() {
		xi := 11
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(false, B(xi > 3), B(xi > 3), true)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0558() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mif
		go f()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0559() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Merr(t, nil, errors.New("e"))
		t.id = 2
	}()
	return join(sb)
}

func u0560() string {
	var sb []string
	func() {
		x8 := byte(8)
		xp := P{3, 4}
		defer mkT(1, &sb, nil).M17(-2, x8, 'q', ci, 'q', 1<<31, 2.0, ci, 0.5, 1<<3, "lit", 1 < 2, 'r', 7, Sec, xp, nil)
		x8 = 99
		xp.X = 99
	}()
	return join(sb)
}

func u0561() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(fn, fn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		fn = nil
	}()
	return join(sb)
}

func u0562() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").Rec(&sb, d, 'a')
		<-d
	}()
	return join(sb)
}

func u0563() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mp()
		p.id = 2
	}()
	return join(sb)
}

func u0564() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mif(nil, nil, nil, N(1))
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0565() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(c8, cst, B(xi > 3), xf, "s")
		t.id = 2
		xi = 99
		xf = 99
	}()
	return join(sb)
}

func u0566() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mrune
		go f(cr, 65, 'r', 'r', 'a'+1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0567() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Merr(errors.New("e"))
		t.id = 2
	}()
	return join(sb)
}

func u0568() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mif(N(1))
		e.T.id = 2
	}()
	return join(sb)
}

func u0569() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Many(true, pn, cr)
		ts[1].id = 2
		k = 0
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0570() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		g.M(2i, 'a'+1, cs)
		g.id = 2
	}()
	return join(sb)
}

func u0571() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 7, 'a'+1, 1<<3)
		<-d
	}()
	return join(sb)
}

func u0572() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0573() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix(x8, cst, B(xi > 3), 1, nil, Sec, 9)
		m["k"] = T{id: 2, log: &sb, d: nil}
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0574() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mf(0.5)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0575() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mcx(2i)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0576() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cst, cs, "lit")
	}()
	return join(sb)
}

func u0577() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mf(x32)
		ts[0].id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0578() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, "a"+"b")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0579() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xstr := "xstr"
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mi(len(xstr), int64(xi))
		h.t.id = 2
		xi = 99
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0580() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(1 << 40)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0581() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many([]int{1}, P{1, 2}, nil)
		p.id = 2
	}()
	return join(sb)
}

func u0582() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0583() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix(ci, cst, false, x32, nil, 'a'+1, 9, 9)
		ts[0].id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0584() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mfn(func() int { return 3 }, fn)
		e.id = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0585() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mcx(1 + 2i)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0586() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mm(nil)
		<-d
	}()
	return join(sb)
}

func u0587() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Ms("")
		<-d
	}()
	return join(sb)
}

func u0588() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many(pn, Str("s"))
		t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0589() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mdur(ci)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0590() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Ms
		go f("a"+"b", "", Str("c"))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0591() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(ci)
		p.id = 2
	}()
	return join(sb)
}

func u0592() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Msl(nil, nil)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0593() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Ms(cst, "lit")
		ts[0].id = 2
	}()
	return join(sb)
}

func u0594() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mfix(7.0, cs, !cb, 1e3, cb)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0595() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: d}
		go g.M(2.5, xf, 1, 2.5)
		g.id = 2
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0596() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: d}
		go T.Msl(t, sl, sl[:1], sl, []int{1, 2})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0597() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(nil, func() int { return 3 })
		e.T.id = 2
	}()
	return join(sb)
}

func u0598() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mmix3(c8, cs+"!", !cb)
	}()
	return join(sb)
}

func u0599() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.M17('a', 9, 'q', 'z', ci, 1<<31, 2.0, 1<<63, cf, ci, Str("c"), 1 < 2, cr, 0x7f, 2*Sec, int64(5), nil)
		p.id = 2
	}()
	return join(sb)
}

func u0600() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cst, cs, cs+"!")
	}()
	return join(sb)
}

func u0601() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		n := 5
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mmix(x8, Str("c"), B(xi > 3), 1, &n, []int{1}, ci)
		e.id = 2
		x8 = 99
		xi = 99
		n = 99
	}()
	return join(sb)
}

func u0602() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "")
		xs = "changed"
	}()
	return join(sb)
}

func u0603() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mi(5, -3)
		e.id = 2
	}()
	return join(sb)
}

func u0604() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mm(map[string]int{"a": 1}, nil)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0605() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mp()
	}()
	return join(sb)
}

func u0606() string {
	var sb []string
	func() {
		xd := Dur(3)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(Sec, 5, 2*Sec, 2*Sec, xd)
		h.t.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0607() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mb(t, cr, ci, byte(xi))
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0608() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mf(t, 1, 'a', 'a', 'a')
		t.id = 2
	}()
	return join(sb)
}

func u0609() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(ci, 5, 2*Sec, xd)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0610() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mmix(c8, xs, !cb, 1, nil, int64(5), 9)
		ts[1].id = 2
		k = 0
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0611() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cst)
	}()
	return join(sb)
}

func u0612() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M('a')
		g.id = 2
	}()
	return join(sb)
}

func u0613() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 'a'+1, ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0614() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mm(mp, map[string]int{"a": 1}, map[string]int{"a": 1})
		h.t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0615() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(byte(xi), "lit", !cb, 1, cf)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0616() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, "lit", Str("c"), Str("c"))
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0617() string {
	var sb []string
	func() {
		x8 := byte(8)
		x64 := int64(64)
		xs := Str("xs")
		xr := 'x'
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		f := t.M17
		defer f(ci, x8, ci, ci, xr, ci, x64, 1<<63, 0.5, 2.5, xs, false, 65, 7, 5, 'r', &n)
		t.id = 2
		x8 = 99
		x64 = 99
		xs = "changed"
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0618() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Marr()
		e.id = 2
	}()
	return join(sb)
}

func u0619() string {
	var sb []string
	func() {
		xs := Str("xs")
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mstr(xs, cs+"?", string(rune(65)))
		e.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0620() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Ms(cs, cs+"!", xs, cs)
		ts[0].id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0621() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xb := B(true)
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mbool(B(xi > 3), xb, xb)
		e.T.id = 2
		xi = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0622() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Mst()
		p.id = 2
	}()
	return join(sb)
}

func u0623() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mb(bytes3())
		ts[0].id = 2
	}()
	return join(sb)
}

func u0624() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mp(pn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0625() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, pn, pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0626() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mcx(xc)
		ts[1].id = 2
		k = 0
		xc = 9
	}()
	return join(sb)
}

func u0627() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+"!")
	}()
	return join(sb)
}

func u0628() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mrune('a'+1, 'r', xr)
		e.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0629() string {
	var sb []string
	func() {
		anys := []any{1, "a", nil}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Many(anys...)
		p.id = 2
		anys[0] = 99
	}()
	return join(sb)
}

func u0630() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		xb := B(true)
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(xs, x8, xb, x8)
		g.id = 2
		x8 = 99
		xs = "changed"
		xb = !xb
	}()
	return join(sb)
}

func u0631() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mm(mp)
		ts[0].id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0632() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(ci, Sec, ci, 5)
		g.id = 2
	}()
	return join(sb)
}

func u0633() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mstr(xs, "lit", string(rune(65)))
		e.T.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0634() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: d}
		f := t.Mcx
		go f(xc, xc)
		t.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0635() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mstr(cs, cs, cs+"?", string(rune(65)))
		e.id = 2
	}()
	return join(sb)
}

func u0636() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Ms(Str("c"))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0637() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mrune(cr, cr, cr)
		<-d
	}()
	return join(sb)
}

func u0638() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil)
	}()
	return join(sb)
}

func u0639() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mst(t)
		t.id = 2
	}()
	return join(sb)
}

func u0640() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Msl(sl[:1])
		ts[1].id = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0641() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0642() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		g.M(Sec, 2*Sec, 5)
		g.id = 2
	}()
	return join(sb)
}

func u0644() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Ms(cs+"!", Str("c"))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0645() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(byte(xi))
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0646() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0647() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mi(ci, 'r')
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0648() string {
	var sb []string
	func() {
		xi := 11
		defer mkT(1, &sb, nil).Mfn(func() int { return xi }, func() int { return 3 })
		xi = 99
	}()
	return join(sb)
}

func u0649() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(nil, pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0650() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Msl(sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0651() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mp()
		p.id = 2
	}()
	return join(sb)
}

func u0652() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Merr(nil, errors.New("e"), nil, errors.New("e"))
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0653() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mf
		defer f(x32, 1<<3)
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0654() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfn(nil, fn, func() int { return 3 })
		e.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0655() string {
	var sb []string
	func() {
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mrune('r', xr, 'a'+1, 'r')
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0656() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mb(0x7f, cr, 1<<3)
		e.id = 2
	}()
	return join(sb)
}

func u0657() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cs+"!", cs+"!")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0658() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(5)
		g.id = 2
	}()
	return join(sb)
}

func u0659() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		go mkT(1, &sb, d).Merr(xe, xe, errors.New("e"), xe)
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0660() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(byte(xi), c8)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0661() string {
	var sb []string
	func() {
		xr := 'x'
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mrune(xr, cr, xr)
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0662() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Msl()
		e.id = 2
	}()
	return join(sb)
}

func u0663() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		go T.Mmix3(t, c8, "lit", B(xi > 3))
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0664() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mfix(0x7f, "lit", false, 1e3, cs)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0665() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		fn := func() int { return 9 }
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mfn(fn, func() int { return xi }, nil, fn)
		ts[0].id = 2
		xi = 99
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0666() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mst(P{})
		h.t.id = 2
	}()
	return join(sb)
}

func u0667() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(7, cr, 7)
		p.id = 2
	}()
	return join(sb)
}

func u0668() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0669() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Marr
		defer f([...]byte{3, 4})
		t.id = 2
	}()
	return join(sb)
}

func u0670() string {
	var sb []string
	func() {
		xstr := "xstr"
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mstr("a"+"b", xstr, "lit", cs+"?")
		p.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0671() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix(ci, "lit", true, 0.5, nil, 2i, 'z', 'z')
		p.id = 2
	}()
	return join(sb)
}

func u0672() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix3(mix3())
		ts[0].id = 2
	}()
	return join(sb)
}

func u0673() string {
	var sb []string
	func() {
		cst.Rec(&sb, nil, c8)
	}()
	return join(sb)
}

func u0674() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M("a"+"b", "a"+"b")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0675() string {
	var sb []string
	func() {
		xi := 11
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(byte(xi), 7.0, cr, 7)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0676() string {
	var sb []string
	func() {
		n := 5
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(&n)
		g.id = 2
		n = 99
	}()
	return join(sb)
}

func u0677() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mstr("a"+"b", "lit", string(rune(65)), string(rune(65)))
		e.id = 2
	}()
	return join(sb)
}

func u0678() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, "", Str("c"), cs+"!")
	}()
	return join(sb)
}

func u0679() string {
	var sb []string
	func() {
		x64 := int64(64)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mi(ci, x64, 'r')
		p.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0680() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, Str("c"), Str("c"))
	}()
	return join(sb)
}

func u0681() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(P{X: 1}, P{}, P{})
		e.id = 2
	}()
	return join(sb)
}

func u0682() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix(ci, cst, cb, 1, pn, Str("s"), 1<<15, ci)
		ts[0].id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0683() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mif(N(1))
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0684() string {
	var sb []string
	func() {
		xi := 11
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mb(byte(xi))
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0685() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Merr(errors.New("e"), nil, errors.New("e"), xe)
		e.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0686() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mrune(cr)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0687() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		p := &T{id: 1, log: &sb, d: d}
		go p.Mst(P{X: 1}, xp, P{1, 2})
		p.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0688() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mf
		go f(0.5, 'a', ci, ci, ci)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0689() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mcx(2i, xc, 1+2i, 1+2i)
		m["k"] = T{id: 2, log: &sb, d: d}
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0690() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(ci, 1<<3, 'a'+1, 0x7f)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0691() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mstr("a"+"b", string(rune(65)), cs+"?")
		e.id = 2
	}()
	return join(sb)
}

func u0692() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.M16v('a', c8, 3, 'z', ci, 3, 1<<40, 1<<63, 1, float64(x32), cs, cb, 'a'+1, 'a', 5, 1<<15, 'z')
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0693() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mmix('b', Str("c"), true, ci, pn, struct{}{}, 9, 1<<15, 1<<15, 1<<15)
		ts[1].id = 2
		k = 0
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0694() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		g.M(nil, &n, pn, &n)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0695() string {
	var sb []string
	func() {
		xb := B(true)
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(xb, "s")
		g.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0696() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		<-d
	}()
	return join(sb)
}

func u0697() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mfn()
	}()
	return join(sb)
}

func u0698() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		T.Mf(t, x32, 2.5, 'a')
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0699() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Marr(t, [...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0700() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		defer T.M16v(t, ci, ci, ci, 'z', xr, 3, -3, 3, 1, cf, cs, false, 65, byte(xi), 2*Sec)
		t.id = 2
		xi = 99
		xr = 'y'
	}()
	return join(sb)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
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
	show(156, u0156)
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
	show(171, u0171)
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
	show(223, u0223)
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
	show(235, u0235)
	show(236, u0236)
	show(237, u0237)
	show(238, u0238)
	show(239, u0239)
	show(240, u0240)
	show(241, u0241)
	show(242, u0242)
	show(243, u0243)
	show(245, u0245)
	show(246, u0246)
	show(247, u0247)
	show(248, u0248)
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
	show(268, u0268)
	show(269, u0269)
	show(270, u0270)
	show(271, u0271)
	show(272, u0272)
	show(273, u0273)
	show(274, u0274)
	show(275, u0275)
	show(276, u0276)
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
	show(294, u0294)
	show(295, u0295)
	show(296, u0296)
	show(297, u0297)
	show(298, u0298)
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
	show(337, u0337)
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
	show(479, u0479)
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
	show(546, u0546)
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
	show(597, u0597)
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
	show(658, u0658)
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
	show(672, u0672)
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
	show(692, u0692)
	show(693, u0693)
	show(694, u0694)
	show(695, u0695)
	show(696, u0696)
	show(697, u0697)
	show(698, u0698)
	show(699, u0699)
	show(700, u0700)
}
