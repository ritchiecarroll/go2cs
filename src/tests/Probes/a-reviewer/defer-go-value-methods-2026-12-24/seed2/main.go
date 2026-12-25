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
		xn := N(4)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mif(nil, xn)
		ts[0].id = 2
		xn = 99
	}()
	return join(sb)
}

func u0002() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: d}
		f := t.Mstr
		go f(Str("c"), string(rune(65)), xstr, xstr, cs, cs+"?")
		t.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0003() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mrune(65, 65, 'a'+1, cr)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0004() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mi(two())
		e.id = 2
	}()
	return join(sb)
}

func u0005() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Ms(cs)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0006() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Many(nil, cf)
	}()
	return join(sb)
}

func u0007() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer Str("lit").RecS(&sb, nil, Str("c"), xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0008() string {
	var sb []string
	func() {
		T{id: 1, log: &sb, d: nil}.Msl(nil, nil)
	}()
	return join(sb)
}

func u0009() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(xf, xf, 1)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0010() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(2i)
		t.id = 2
	}()
	return join(sb)
}

func u0011() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0012() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		t.Mmix(ci, "a"+"b", false, x32, &n, Sec, 1<<15)
		t.id = 2
		x32 = 99
		n = 99
	}()
	return join(sb)
}

func u0013() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		f := t.M17
		defer f('a', x8, -300, ci, ci, ci, -3, ci, cf, 1e3, "", !cb, 'a'+1, byte(xi), 2*Sec, nil, nil)
		t.id = 2
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0014() string {
	var sb []string
	func() {
		n := 5
		g := G[*int]{id: 1, log: &sb, d: nil}
		g.M(nil, nil, &n)
		g.id = 2
		n = 99
	}()
	return join(sb)
}

func u0015() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Marr([...]byte{3, 4}, [...]byte{3, 4})
	}()
	return join(sb)
}

func u0016() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(1<<3, Str("c"), !cb, 1e3, 'r')
		t.id = 2
	}()
	return join(sb)
}

func u0017() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mdur(ci, 2*Sec)
		h.t.id = 2
	}()
	return join(sb)
}

func u0018() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mfn
		f(func() int { return 3 }, fn, nil)
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0019() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mb(byte(xi))
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0020() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Msl()
	}()
	return join(sb)
}

func u0021() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		defer T{id: 1, log: &sb, d: nil}.Merr(xe, nil, xe)
		xe = nil
	}()
	return join(sb)
}

func u0022() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cst, "lit", xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0023() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		go mkT(1, &sb, d).Mrune(65, xr, cr, 'r', 'a'+1)
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0024() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(x8, cst)
		g.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0025() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Marr([...]byte{3, 4}, [...]byte{3, 4})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0026() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mstr(cst, xstr)
		h.t.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0027() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Ms(Str("c"), Str("c"))
		<-d
	}()
	return join(sb)
}

func u0028() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Merr(xe)
		ts[1].id = 2
		k = 0
		xe = nil
	}()
	return join(sb)
}

func u0029() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		x64 := int64(64)
		xr := 'x'
		n := 5
		pn := &n
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.M17(ci, ci, -300, 'z', ci, ci, x64, ci, ci, ci, "a"+"b", B(xi > 3), xr, 'a', ci, cb, pn)
		e.id = 2
		xi = 99
		x64 = 99
		xr = 'y'
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0030() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mmix(ci, Str("c"), cb, x32, pn, 'r', 9, 9)
		ts[0].id = 2
		x32 = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0031() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Ms("a"+"b", cst, cst)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0032() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mm(nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0033() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mdur(Sec, Sec, 5)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0034() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mcx(xc, 1+2i, 2i)
		h.t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0035() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mstr("", "lit", cs, string(rune(65)), cs, cs+"?")
		ts[0].id = 2
	}()
	return join(sb)
}

func u0036() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: d}
		f := t.Mfix
		go f(x8, "", 1 < 2, ci, P{1, 2})
		t.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0037() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mbool(B(xi > 3), 1 < 2, xb, true)
		ts[1].id = 2
		k = 0
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0038() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(c8, cs, !cb, float64(x32), x8)
		t.id = 2
		x8 = 99
		x32 = 99
	}()
	return join(sb)
}

func u0039() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 7.0)
		xs = "changed"
	}()
	return join(sb)
}

func u0040() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mdur(2*Sec, ci, 5)
	}()
	return join(sb)
}

func u0041() string {
	var sb []string
	func() {
		x64 := int64(64)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mi(5, x64)
		h.t.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0042() string {
	var sb []string
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mif(xn)
		t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0043() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mst(P{X: 1}, P{}, P{X: 1})
	}()
	return join(sb)
}

func u0044() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Ms("a"+"b", cs+"!", "", cst)
		t.id = 2
	}()
	return join(sb)
}

func u0045() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Merr(nil, errors.New("e"), xe)
		e.T.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0046() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mi(two())
		ts[0].id = 2
	}()
	return join(sb)
}

func u0047() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Mcx(2i, 1+2i)
		<-d
	}()
	return join(sb)
}

func u0048() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mfn(func() int { return 3 })
		ts[0].id = 2
	}()
	return join(sb)
}

func u0049() string {
	var sb []string
	func() {
		x64 := int64(64)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mi(t, 5, ci, 5, x64)
		t.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0050() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		xr := 'x'
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).M17('a', ci, ci, 9, 'q', ci, int64(xi), 1<<63, 0.5, xf, "a"+"b", !cb, xr, 'a'+1, ci, pn, &n)
		p.id = 2
		xi = 99
		xf = 99
		xr = 'y'
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0051() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mi(-1, 5, 2.0)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0052() string {
	var sb []string
	func() {
		xn := N(4)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mif(nil, xn, xn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xn = 99
	}()
	return join(sb)
}

func u0053() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mfix('a', cs, false, cf, 1<<3)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0054() string {
	var sb []string
	func() {
		xs := Str("xs")
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Ms(xs)
		e.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0055() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mrune('r', cr, cr)
		e.id = 2
	}()
	return join(sb)
}

func u0056() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mm(mp)
		ts[0].id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0057() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Many('a' + 1)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0058() string {
	var sb []string
	func() {
		xi := 11
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mbool(B(xi > 3), cb, 1 < 2)
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0059() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go cst.Rec(&sb, d, byte(xi), 0x7f, ci)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0060() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		go cst.Rec(&sb, d, 0x7f, x8)
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0061() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mbool(B(xi > 3), false, true)
		e.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0062() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Ms()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0063() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		xb := B(true)
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].M16v('a', x8, ci, ci, 3, 1<<31, 1<<40, ci, ci, float64(x32), cs+"!", xb, cr, 0x7f, xd)
		ts[0].id = 2
		x8 = 99
		x32 = 99
		xb = !xb
		xd = 99
	}()
	return join(sb)
}

func u0064() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Msl(sl[:1], []int{1, 2}, sl[:1])
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0065() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(N(2), cb, cr, nil)
		t.id = 2
	}()
	return join(sb)
}

func u0066() string {
	var sb []string
	func() {
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mbool(cb, true, 1 < 2, xb)
		e.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0067() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn()
		e.id = 2
	}()
	return join(sb)
}

func u0068() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Ms("a"+"b", cst, cst)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0069() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mi(two())
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0070() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(bytes3())
		p.id = 2
	}()
	return join(sb)
}

func u0071() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mi(two())
		p.id = 2
	}()
	return join(sb)
}

func u0072() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfix(0x7f, cst, cb, 'a', 2i)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0073() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mm(map[string]int{"a": 1}, nil)
		e.T.id = 2
	}()
	return join(sb)
}

func u0074() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Merr()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0075() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mfn(func() int { return 3 })
		p.id = 2
	}()
	return join(sb)
}

func u0076() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mif(N(1))
		e.id = 2
	}()
	return join(sb)
}

func u0077() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mif(nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0078() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		defer mkT(1, &sb, nil).Msl(nil, nil, sl)
		sl[0] = 99
	}()
	return join(sb)
}

func u0079() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		t := T{id: 1, log: &sb, d: nil}
		f := t.Merr
		defer f(nil, xe, nil, xe)
		t.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0080() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(byte(xi), x8, cr)
		t.id = 2
		x8 = 99
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0081() string {
	var sb []string
	func() {
		xi := 11
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mbool(cb, B(xi > 3))
		ts[0].id = 2
		xi = 99
	}()
	return join(sb)
}

func u0082() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mstr(cs, cs, string(rune(65)), cs)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0083() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Many()
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0084() string {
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

func u0085() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, Str("c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0086() string {
	var sb []string
	func() {
		xs := Str("xs")
		xb := B(true)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mfix(c8, xs, xb, ci, N(2))
		e.T.id = 2
		xs = "changed"
		xb = !xb
	}()
	return join(sb)
}

func u0087() string {
	var sb []string
	func() {
		xi := 11
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 'a', 'a'+1, byte(xi))
		xi = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0088() string {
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

func u0089() string {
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

func u0090() string {
	var sb []string
	func() {
		xp := P{3, 4}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mst(P{1, 2}, xp, P{1, 2}, P{})
		h.t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0091() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mst(P{}, P{1, 2}, P{X: 1}, P{})
		p.id = 2
	}()
	return join(sb)
}

func u0092() string {
	var sb []string
	func() {
		n := 5
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mp(nil, &n)
		e.T.id = 2
		n = 99
	}()
	return join(sb)
}

func u0093() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		i.Ms("lit")
		t.id = 2
	}()
	return join(sb)
}

func u0094() string {
	var sb []string
	func() {
		xstr := "xstr"
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mstr(cst, xstr, string(rune(65)))
		p.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0095() string {
	var sb []string
	func() {
		xb := B(true)
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mmix(9, "lit", xb, 0.5, pn, 'a'+1, 1<<15, 'z', 1<<15)
		ts[1].id = 2
		k = 0
		xb = !xb
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0096() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Ms(cs, "lit")
		t.id = 2
	}()
	return join(sb)
}

func u0097() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mmix(9, cs+"!", true, 0.5, nil, c8, 9, ci, 9)
		t.id = 2
	}()
	return join(sb)
}

func u0098() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, Str("c"), "")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0099() string {
	var sb []string
	func() {
		anys := []any{1, "a", nil}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Many(anys...)
		e.id = 2
		anys[0] = 99
	}()
	return join(sb)
}

func u0100() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		g.M(true, false, 1 < 2, cb)
		g.id = 2
	}()
	return join(sb)
}

func u0101() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Many([]int{1}, x8, ci)
		ts[0].id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0102() string {
	var sb []string
	func() {
		xs := Str("xs")
		xs.RecS(&sb, nil, xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0103() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mmix3(x8, cs+"!", !cb)
		p.id = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0104() string {
	var sb []string
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mbool(cb, true, B(xi > 3))
		p.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0105() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer T.M16v(t, 'a', 9, 'q', ci, 3, 3, 'r', ci, 0.5, 1<<3, "lit", B(xi > 3), 65, 1<<3, ci, 9, ci)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0106() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(1<<3, Str("c"), !cb, 2.5, struct{}{})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0107() string {
	var sb []string
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mstr(t, Str("c"), cs+"?", xstr)
		t.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0108() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M("", "lit", "lit")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0109() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer Str("lit").RecS(&sb, nil, cs+"!", xs, "")
		xs = "changed"
	}()
	return join(sb)
}

func u0110() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Many(1 << 3)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0111() string {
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

func u0112() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mcx(1+2i, 2i)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0113() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn()
		e.id = 2
	}()
	return join(sb)
}

func u0114() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Marr([2]byte{1, 2})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0115() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mm
		go f()
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0116() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mcx(1 + 2i)
		p.id = 2
	}()
	return join(sb)
}

func u0117() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb()
		t.id = 2
	}()
	return join(sb)
}

func u0118() string {
	var sb []string
	func() {
		xn := N(4)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mif(xn, nil)
		e.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0119() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M('r', P{1, 2}, int64(5), xs)
		g.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0120() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Marr([2]byte{1, 2})
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0121() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mif(nil)
	}()
	return join(sb)
}

func u0122() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Merr(errors.New("e"), nil, nil, errors.New("e"))
		ts[0].id = 2
	}()
	return join(sb)
}

func u0123() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(2i, Sec)
		t.id = 2
	}()
	return join(sb)
}

func u0124() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mm(nil, map[string]int{"a": 1}, nil)
		<-d
	}()
	return join(sb)
}

func u0125() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mp()
		e.id = 2
	}()
	return join(sb)
}

func u0126() string {
	var sb []string
	func() {
		xs := Str("xs")
		xstr := "xstr"
		defer mkT(1, &sb, nil).Mstr(xs, xstr, string(rune(65)), "lit")
		xs = "changed"
		xstr = "changed"
	}()
	return join(sb)
}

func u0127() string {
	var sb []string
	func() {
		xf := 2.25
		x32 := float32(0.5)
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf(ci, float64(x32), xf, 1e3)
		p.id = 2
		xf = 99
		x32 = 99
	}()
	return join(sb)
}

func u0128() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('r', 65, 'a'+1)
		e.T.id = 2
	}()
	return join(sb)
}

func u0129() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mfix(cr, "", cb, ci, true)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0130() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mf(ci, 'a', float64(x32))
		ts[0].id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0131() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mst()
		p.id = 2
	}()
	return join(sb)
}

func u0132() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go mkT(1, &sb, d).Mfn(func() int { return xi }, func() int { return 3 }, nil, nil)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0133() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(xc, xc)
		p.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0134() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mmix3(ci, cs+"!", B(xi > 3))
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0135() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, cr, cr, ci)
	}()
	return join(sb)
}

func u0136() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		anys := []any{1, "a", nil}
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Many(anys...)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0137() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, &n)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0138() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Marr([2]byte{1, 2}, [...]byte{3, 4}, [2]byte{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0139() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mf(1, 1<<3, 2.5, 1e3, 2.5)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0140() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(ci)
		g.id = 2
	}()
	return join(sb)
}

func u0141() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		anys := []any{1, "a", nil}
		t := T{id: 1, log: &sb, d: d}
		f := t.Many
		go f(anys...)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0142() string {
	var sb []string
	func() {
		xi := 11
		defer cst.Rec(&sb, nil, c8, byte(xi), 'a'+1)
		xi = 99
	}()
	return join(sb)
}

func u0143() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, xs, cst)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0144() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Ms("lit", cs, "a"+"b", "a"+"b")
		e.id = 2
	}()
	return join(sb)
}

func u0145() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mp(pn, &n)
		p.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0146() string {
	var sb []string
	func() {
		xi := 11
		ts := []T{T{id: 1, log: &sb, d: nil}}
		ts[0].Mbool(false, !cb, !cb, true, B(xi > 3))
		ts[0].id = 2
		xi = 99
	}()
	return join(sb)
}

func u0147() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xf := 2.25
		xr := 'x'
		n := 5
		pn := &n
		go T{id: 1, log: &sb, d: d}.M17('a', x8, ci, ci, xr, ci, 5, 1<<63, 0.5, xf, "", false, xr, 0x7f, 2*Sec, Str("s"), pn)
		x8 = 99
		xf = 99
		xr = 'y'
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0148() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mif(nil)
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0149() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		f := t.Mbool
		go f(B(xi > 3))
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0150() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf(x32, 1, 1e3, 'a', 2.5)
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0151() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 1<<3, cr)
	}()
	return join(sb)
}

func u0152() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Many(N(2))
		e.id = 2
	}()
	return join(sb)
}

func u0153() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(pn, ci, x8, 1<<3)
		g.id = 2
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0154() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Merr()
		p.id = 2
	}()
	return join(sb)
}

func u0155() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[float64]{id: 1, log: &sb, d: d}
		go g.M(1e3, 1, 1e3)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0156() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M(cs+"!", "", "lit", "")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0157() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0158() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mstr(cs, cs+"?", string(rune(65)), string(rune(65)), string(rune(65)), string(rune(65)))
		e.id = 2
	}()
	return join(sb)
}

func u0159() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr([...]byte{3, 4})
		p.id = 2
	}()
	return join(sb)
}

func u0160() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mb
		f(7)
		t.id = 2
	}()
	return join(sb)
}

func u0161() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Msl(sl, sl, sl, nil)
		h.t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0162() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(2.0)
		g.id = 2
	}()
	return join(sb)
}

func u0163() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mst()
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0164() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M('a', 1e3)
		g.id = 2
	}()
	return join(sb)
}

func u0165() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Mstr(cs+"!", string(rune(65)))
		p.id = 2
	}()
	return join(sb)
}

func u0166() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		go T{id: 1, log: &sb, d: d}.Mfn(fn)
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0167() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(fn, nil, func() int { return xi })
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0168() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mi(two())
	}()
	return join(sb)
}

func u0169() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: d}
		f := t.Ms
		go f(cs, xs, xs)
		t.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0170() string {
	var sb []string
	func() {
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfix('a'+1, cst, B(xi > 3), 1<<3, 'r')
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
	}()
	return join(sb)
}

func u0171() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mb
		defer f(x8)
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0172() string {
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

func u0173() string {
	var sb []string
	func() {
		xr := 'x'
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mrune('a'+1, 65, xr)
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0174() string {
	var sb []string
	func() {
		xf := 2.25
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(1, 1, xf, 1<<3)
		p.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0175() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.Rec(&sb, d, 7.0, 0x7f)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0176() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		defer f(ci, Sec, 2*Sec, 2*Sec, 5)
		t.id = 2
	}()
	return join(sb)
}

func u0177() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(1<<3, ci, Sec, 1.0)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0178() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mstr(cs, cs+"?", cs+"?", "lit")
		e.T.id = 2
	}()
	return join(sb)
}

func u0179() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		defer f(sl[:1], sl)
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0180() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mi('r', 1<<40)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0181() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer cst.Rec(&sb, nil, c8, x8)
		x8 = 99
	}()
	return join(sb)
}

func u0182() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr()
		p.id = 2
	}()
	return join(sb)
}

func u0183() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go Str("lit").RecS(&sb, d, xs, "lit", cst)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0184() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(byte(xi), "", false, cf, true)
		t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0185() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		p := &T{id: 1, log: &sb, d: d}
		go p.Mst(P{}, xp)
		p.id = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0186() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mstr(t, Str("c"), cs, cs+"?", cs+"?")
		t.id = 2
	}()
	return join(sb)
}

func u0187() string {
	var sb []string
	func() {
		xs := Str("xs")
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Ms(xs, cst)
		e.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0188() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mst(P{1, 2}, P{X: 1}, xp)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0189() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 'a'+1, ci, cr)
		xs = "changed"
	}()
	return join(sb)
}

func u0190() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mi(two())
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0191() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mstr
		defer f(cs+"!", cs, cs+"?", cs+"?")
		t.id = 2
	}()
	return join(sb)
}

func u0192() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		defer f([]int{1, 2}, sl)
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0193() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mm(map[string]int{"a": 1})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0194() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		defer T{id: 1, log: &sb, d: nil}.Merr(xe)
		xe = nil
	}()
	return join(sb)
}

func u0195() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		defer mkT(1, &sb, nil).Mcx(xc)
		xc = 9
	}()
	return join(sb)
}

func u0196() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, Str("c"), "", "a"+"b")
	}()
	return join(sb)
}

func u0197() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		t := T{id: 1, log: &sb, d: d}
		go T.Mbool(t, xb, !cb, xb, cb)
		t.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0198() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(fn)
		m["k"] = T{id: 2, log: &sb, d: nil}
		fn = nil
	}()
	return join(sb)
}

func u0199() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		m["k"].Mb(bytes3())
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0200() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mf(ci, cf)
		p.id = 2
	}()
	return join(sb)
}

func u0201() string {
	var sb []string
	func() {
		bs := []byte{1, 2}
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mb(bs...)
		e.id = 2
		bs[0] = 99
	}()
	return join(sb)
}

func u0202() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(Str("c"), xs, Str("c"))
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0203() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 7.0, ci, c8)
		xs = "changed"
	}()
	return join(sb)
}

func u0204() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mmix(9, cst, B(xi > 3), ci, &n, cs, 9, 9)
		e.T.id = 2
		xi = 99
		n = 99
	}()
	return join(sb)
}

func u0205() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mb(bytes3())
		e.id = 2
	}()
	return join(sb)
}

func u0206() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(cst, 7)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0207() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		x64 := int64(64)
		xr := 'x'
		t := T{id: 1, log: &sb, d: d}
		go T.M16v(t, 1, 9, ci, ci, xr, 3, x64, 1<<63, cf, ci, cs+"!", B(xi > 3), 65, 7.0, Sec, 'z', 1<<15, 'z')
		t.id = 2
		xi = 99
		x64 = 99
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0208() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(map[string]int{"a": 1})
		t.id = 2
	}()
	return join(sb)
}

func u0209() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mfix(7.0, Str("c"), B(xi > 3), 'a', 'a'+1)
		e.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0210() string {
	var sb []string
	func() {
		xb := B(true)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mbool(cb, xb, !cb)
		e.T.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0211() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(ci, cs+"!", 1 < 2)
		e.id = 2
	}()
	return join(sb)
}

func u0212() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		g := G[float64]{id: 1, log: &sb, d: nil}
		g.M(float64(x32), float64(x32), 2.5)
		g.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0213() string {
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

func u0214() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mstr(cs+"!", cs, string(rune(65)), cs+"?")
		h.t.id = 2
	}()
	return join(sb)
}

func u0215() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Many(2i)
		e.id = 2
	}()
	return join(sb)
}

func u0216() string {
	var sb []string
	func() {
		xi := 11
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mb('a', byte(xi))
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0217() string {
	var sb []string
	func() {
		xp := P{3, 4}
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mst(xp, xp)
		e.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0218() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mcx(1)
		e.id = 2
	}()
	return join(sb)
}

func u0219() string {
	var sb []string
	func() {
		n := 5
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.M17(1, ci, 3, 'z', ci, 1<<31, -3, 1<<63, 0.5, 'a', Str("c"), 1 < 2, 'a'+1, 0x7f, Sec, cr, &n)
		h.t.id = 2
		n = 99
	}()
	return join(sb)
}

func u0220() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Mm(map[string]int{"a": 1})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0221() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Marr([...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0222() string {
	var sb []string
	func() {
		xs := Str("xs")
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Ms(xs)
		e.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0223() string {
	var sb []string
	func() {
		xi := 11
		x32 := float32(0.5)
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfix(byte(xi), "lit", cb, float64(x32), "s")
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
		x32 = 99
	}()
	return join(sb)
}

func u0224() string {
	var sb []string
	func() {
		xp := P{3, 4}
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mst(P{X: 1}, xp, xp, xp)
		h.t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0225() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mstr(cst, "lit", cs)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0226() string {
	var sb []string
	func() {
		x64 := int64(64)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.M16v(ci, 'b', -300, 'z', ci, 3, x64, 1<<63, ci, 1<<3, cst, cb, 'r', cr, Sec, 9)
		h.t.id = 2
		x64 = 99
	}()
	return join(sb)
}

func u0227() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mbool(B(xi > 3), cb, cb)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0228() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mrune(65, cr)
		p.id = 2
	}()
	return join(sb)
}

func u0229() string {
	var sb []string
	func() {
		x8 := byte(8)
		xr := 'x'
		defer mkT(1, &sb, nil).M16v(ci, 9, ci, 9, xr, 3, 'r', 1<<63, cf, 1, "lit", 1 < 2, 'a'+1, x8, ci, 9)
		x8 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0230() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mm(mp, nil, map[string]int{"a": 1})
		ts[0].id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0231() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mcx
		go f(2i, 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0232() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Marr([...]byte{3, 4}, [...]byte{3, 4})
		h.t.id = 2
	}()
	return join(sb)
}

func u0233() string {
	var sb []string
	func() {
		xb := B(true)
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(xb, 1 < 2, 1 < 2)
		g.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0234() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Many(7)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0235() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Msl([]int{1, 2})
		e.T.id = 2
	}()
	return join(sb)
}

func u0236() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(Sec, Sec, Sec, 2*Sec)
		g.id = 2
	}()
	return join(sb)
}

func u0237() string {
	var sb []string
	func() {
		xstr := "xstr"
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mstr(Str("c"), cs+"?", xstr)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xstr = "changed"
	}()
	return join(sb)
}

func u0238() string {
	var sb []string
	func() {
		cst.Rec(&sb, nil)
	}()
	return join(sb)
}

func u0239() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mdur(5, ci, xd, 5, ci)
		m["k"] = T{id: 2, log: &sb, d: d}
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0240() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mb([]byte{5, 6}...)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0241() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(cf, 1e3)
		g.id = 2
	}()
	return join(sb)
}

func u0242() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(xs, cst, cs, "")
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0243() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mb(0x7f, cr)
		ts[1].id = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0244() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(Sec, 5, ci)
		g.id = 2
	}()
	return join(sb)
}

func u0245() string {
	var sb []string
	func() {
		x8 := byte(8)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mb(x8, 7)
		h.t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0246() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mf(0.5, cf, 1<<3, 'a', 1e3)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0247() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cst)
	}()
	return join(sb)
}

func u0248() string {
	var sb []string
	func() {
		xb := B(true)
		defer T{id: 1, log: &sb, d: nil}.Mmix3('b', "", xb)
		xb = !xb
	}()
	return join(sb)
}

func u0249() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(&n, pn)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0250() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mdur(Sec, 5)
		p.id = 2
	}()
	return join(sb)
}

func u0251() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Msl([]int{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0252() string {
	var sb []string
	func() {
		xi := 11
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mbool(cb, B(xi > 3), true)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xi = 99
	}()
	return join(sb)
}

func u0253() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "a"+"b", Str("c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0254() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn(fn, fn)
		e.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0255() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(xb, 1 < 2, xb, cb, B(xi > 3))
		p.id = 2
		xi = 99
		xb = !xb
	}()
	return join(sb)
}

func u0256() string {
	var sb []string
	func() {
		xi := 11
		xd := Dur(3)
		n := 5
		pn := &n
		xp := P{3, 4}
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(1, ci, 'q', 1<<15, 'q', 1<<31, 2.0, ci, 1, 'a', cst, B(xi > 3), cr, ci, xd, xp, pn)
		ts[1].id = 2
		k = 0
		xi = 99
		xd = 99
		n = 99
		pn = nil
		xp.X = 99
	}()
	return join(sb)
}

func u0257() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Many(nil...)
		e.id = 2
	}()
	return join(sb)
}

func u0258() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := N(4)
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mif(xn, N(1))
		e.id = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0259() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('a'+1, 65)
		e.T.id = 2
	}()
	return join(sb)
}

func u0260() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Many(cst, true, c8, struct{}{})
		e.id = 2
	}()
	return join(sb)
}

func u0261() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Marr([2]byte{1, 2}, [2]byte{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0262() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mf(x32)
		ts[1].id = 2
		k = 0
		x32 = 99
	}()
	return join(sb)
}

func u0263() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Many(t, nil)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0264() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mstr(t, cst, string(rune(65)), cs+"?", "lit", string(rune(65)), cs)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0265() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Ms(cs + "!")
		e.id = 2
	}()
	return join(sb)
}

func u0266() string {
	var sb []string
	func() {
		n := 5
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(nil, &n, nil, nil)
		g.id = 2
		n = 99
	}()
	return join(sb)
}

func u0267() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mdur(5, 2*Sec, 5)
		e.id = 2
	}()
	return join(sb)
}

func u0268() string {
	var sb []string
	func() {
		xd := Dur(3)
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(xd, 2*Sec, xd, 5)
		g.id = 2
		xd = 99
	}()
	return join(sb)
}

func u0269() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfix(t, 'a'+1, cs, 1 < 2, float64(x32), P{1, 2})
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0270() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Many('r', x8)
		e.T.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0271() string {
	var sb []string
	func() {
		xb := B(true)
		defer mkT(1, &sb, nil).Mbool(xb)
		xb = !xb
	}()
	return join(sb)
}

func u0272() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Marr([...]byte{3, 4}, [...]byte{3, 4}, [...]byte{3, 4})
		p.id = 2
	}()
	return join(sb)
}

func u0273() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Msl()
		t.id = 2
	}()
	return join(sb)
}

func u0274() string {
	var sb []string
	func() {
		xp := P{3, 4}
		defer T{id: 1, log: &sb, d: nil}.Mst(P{1, 2}, P{X: 1}, xp)
		xp.X = 99
	}()
	return join(sb)
}

func u0275() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mst(P{}, P{X: 1})
	}()
	return join(sb)
}

func u0276() string {
	var sb []string
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(false, B(xi > 3))
		p.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0277() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Ms(cs)
		<-d
	}()
	return join(sb)
}

func u0278() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mrune(xr, xr)
		e.T.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0279() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Marr()
	}()
	return join(sb)
}

func u0280() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mif()
		<-d
	}()
	return join(sb)
}

func u0281() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mb([]byte("hi")...)
		t.id = 2
	}()
	return join(sb)
}

func u0282() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Ms()
		e.id = 2
	}()
	return join(sb)
}

func u0283() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0284() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix(c8, "", true, x32, &n, nil, 'z', 9)
		m["k"] = T{id: 2, log: &sb, d: nil}
		x32 = 99
		n = 99
	}()
	return join(sb)
}

func u0285() string {
	var sb []string
	func() {
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M(ci, ci)
		g.id = 2
	}()
	return join(sb)
}

func u0286() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Msl(nil, nil)
	}()
	return join(sb)
}

func u0287() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mdur(xd, ci, 5, 5)
		e.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0288() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Marr([2]byte{1, 2})
		<-d
	}()
	return join(sb)
}

func u0289() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mfn(func() int { return 3 })
		e.id = 2
	}()
	return join(sb)
}

func u0290() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(Sec, Sec)
		g.id = 2
	}()
	return join(sb)
}

func u0291() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Mif(nil)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0292() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		f := t.Mfix
		go f(cr, cs, 1 < 2, 'a', cb)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0293() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mf(1, 2.5, 1<<3, float64(x32))
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0294() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mif(nil)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0295() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		go mkT(1, &sb, d).Merr(xe, nil, xe, nil)
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0296() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mbool(true)
		p.id = 2
	}()
	return join(sb)
}

func u0297() string {
	var sb []string
	func() {
		xf := 2.25
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfix(cr, cs, true, xf, Str("s"))
		e.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0298() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Merr()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0299() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		e.id = 2
	}()
	return join(sb)
}

func u0300() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		t := T{id: 1, log: &sb, d: d}
		go T.Merr(t, xe)
		t.id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0301() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn(func() int { return 3 })
		e.id = 2
	}()
	return join(sb)
}

func u0302() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(1, ci, -300, 1<<15, 3, ci, ci, 3, x32, 1, Str("c"), !cb, cr, c8, 2*Sec, cr, nil)
		ts[1].id = 2
		k = 0
		x32 = 99
	}()
	return join(sb)
}

func u0303() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mm(mp, nil, map[string]int{"a": 1}, nil)
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0304() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mcx(1)
		e.id = 2
	}()
	return join(sb)
}

func u0305() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mbool(1 < 2, false, false, B(xi > 3), false)
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0306() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xr := 'x'
		xd := Dur(3)
		p := &T{id: 1, log: &sb, d: d}
		go p.M16v(1, 'b', -300, 'z', xr, ci, int64(xi), 1<<63, 0.5, 1<<3, Str("c"), B(xi > 3), 'a'+1, 1<<3, xd, ci)
		p.id = 2
		xi = 99
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0307() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mf(cf, 1, 2.5, 1, cf)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0308() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Ms(cst, cs+"!", "")
		e.id = 2
	}()
	return join(sb)
}

func u0309() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mcx(1+2i, xc)
		e.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0310() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, 'a'+1, c8)
	}()
	return join(sb)
}

func u0311() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 7.0, c8)
	}()
	return join(sb)
}

func u0312() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(2i, 1+2i, 1+2i)
		e.T.id = 2
	}()
	return join(sb)
}

func u0313() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mrune(65, 'r')
		p.id = 2
	}()
	return join(sb)
}

func u0314() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Ms("", "a"+"b", "", "a"+"b")
		e.id = 2
	}()
	return join(sb)
}

func u0315() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil)
	}()
	return join(sb)
}

func u0316() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		f := t.M17
		defer f(ci, x8, -300, ci, ci, ci, ci, ci, ci, 2.5, Str("c"), 1 < 2, cr, 'a', Sec, Str("s"), &n)
		t.id = 2
		x8 = 99
		n = 99
	}()
	return join(sb)
}

func u0317() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: d}
		go t.Mcx(xc, 2i, xc, 2i)
		t.id = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0318() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mi(ci, 2.0)
		p.id = 2
	}()
	return join(sb)
}

func u0319() string {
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

func u0320() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mmix3(c8, Str("c"), 1 < 2)
		p.id = 2
	}()
	return join(sb)
}

func u0321() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mp(t)
		t.id = 2
	}()
	return join(sb)
}

func u0322() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs)
		g.id = 2
	}()
	return join(sb)
}

func u0323() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mst()
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0324() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mcx
		defer f(2i)
		t.id = 2
	}()
	return join(sb)
}

func u0325() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		p := &T{id: 1, log: &sb, d: d}
		go p.Mrune(xr, xr, xr, 65, xr)
		p.id = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0326() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		g.M("lit", cs+"!", cst)
		g.id = 2
	}()
	return join(sb)
}

func u0327() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mi(5, 'r', 2.0)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0328() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		anys := []any{1, "a", nil}
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Many(anys...)
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0329() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mp()
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0330() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Marr([2]byte{1, 2})
		p.id = 2
	}()
	return join(sb)
}

func u0331() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Merr(t, nil, nil)
		t.id = 2
	}()
	return join(sb)
}

func u0332() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M16v(ci, 9, 'q', 'z', 'q', 3, 1<<40, 1<<63, 0.5, cf, "", 1 < 2, xr, byte(xi), ci, 1<<15, ci, 1<<15, 'z')
		e.T.id = 2
		xi = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0333() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(Str("c"), "a"+"b", "lit")
		t.id = 2
	}()
	return join(sb)
}

func u0334() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mstr(cs, cs, xstr)
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0335() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0336() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 1<<3)
		<-d
	}()
	return join(sb)
}

func u0337() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs+"!", "lit", "a"+"b")
	}()
	return join(sb)
}

func u0338() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xb := B(true)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix(9, Str("c"), xb, x32, nil, []int{1}, 1<<15)
		e.id = 2
		x32 = 99
		xb = !xb
	}()
	return join(sb)
}

func u0339() string {
	var sb []string
	func() {
		xb := B(true)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mbool(!cb, xb, true)
		e.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0340() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mfix(ci, cs, xb, 2.5, 1<<3)
		e.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0341() string {
	var sb []string
	func() {
		xr := 'x'
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].M16v('a', 9, ci, 1<<15, xr, ci, -3, ci, 1, 1e3, cst, false, 65, 0x7f, 2*Sec, ci, 9)
		m["k"] = T{id: 2, log: &sb, d: nil}
		xr = 'y'
	}()
	return join(sb)
}

func u0342() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		defer T{id: 1, log: &sb, d: nil}.Msl(nil, nil, sl[:1], []int{1, 2})
		sl[0] = 99
	}()
	return join(sb)
}

func u0343() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M("", cst)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0344() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0345() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Ms("a"+"b", "a"+"b")
		p.id = 2
	}()
	return join(sb)
}

func u0346() string {
	var sb []string
	func() {
		Str("lit").RecS(&sb, nil, cs+"!")
	}()
	return join(sb)
}

func u0347() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(nil)
		t.id = 2
	}()
	return join(sb)
}

func u0348() string {
	var sb []string
	func() {
		xb := B(true)
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.M17(1, 9, 'q', 9, 'q', 3, 'r', 3, cf, ci, "lit", xb, 'r', cr, Sec, struct{}{}, nil)
		e.id = 2
		xb = !xb
	}()
	return join(sb)
}

func u0349() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, pn, pn, &n)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0350() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mm(nil, map[string]int{"a": 1})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0351() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mrune(cr, 'r', cr)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0352() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mfn(fn, nil, fn)
		ts[1].id = 2
		k = 0
		fn = nil
	}()
	return join(sb)
}

func u0353() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many('a'+1, xs, Sec, xs)
		t.id = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0354() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mm(nil)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0355() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		xb := B(true)
		n := 5
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mmix(t, x8, xs, xb, cf, &n, "s", 1<<15)
		t.id = 2
		x8 = 99
		xs = "changed"
		xb = !xb
		n = 99
	}()
	return join(sb)
}

func u0356() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(xs, cs+"!", Str("c"))
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0357() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Merr(nil, xe, nil, xe)
		ts[0].id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0358() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xs := Str("xs")
		go xs.Rec(&sb, d, x8, 7, x8)
		x8 = 99
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0359() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		(*p).Ms("lit", "lit")
		p.id = 2
	}()
	return join(sb)
}

func u0360() string {
	var sb []string
	func() {
		xf := 2.25
		x32 := float32(0.5)
		xr := 'x'
		defer mkT(1, &sb, nil).M16v(ci, ci, ci, 1<<15, xr, 1<<31, 5, 3, x32, xf, "", 1 < 2, 'r', 'a'+1, ci, ci, 1<<15)
		xf = 99
		x32 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0361() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mbool(cb, 1 < 2)
		e.T.id = 2
	}()
	return join(sb)
}

func u0362() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, ci, 7.0)
	}()
	return join(sb)
}

func u0363() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		defer Str("lit").Rec(&sb, nil, x8, ci, byte(xi))
		x8 = 99
		xi = 99
	}()
	return join(sb)
}

func u0364() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mf(ci, 1, cf, float64(x32))
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0365() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		m["k"].Msl()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0366() string {
	var sb []string
	func() {
		x8 := byte(8)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mmix(x8, "lit", true, 1, nil, "s", 1<<15, 9)
		ts[1].id = 2
		k = 0
		x8 = 99
	}()
	return join(sb)
}

func u0367() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(byte(xi), c8, cr)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0368() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mdur(t, 2*Sec)
		t.id = 2
	}()
	return join(sb)
}

func u0369() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, cs, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0370() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Msl()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0371() string {
	var sb []string
	func() {
		xi := 11
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(cb, B(xi > 3))
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0372() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mif(nil, nil, nil)
		e.id = 2
	}()
	return join(sb)
}

func u0373() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mm(mp, nil)
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0374() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(1<<3, Str("c"), cb, 'a', 2.5)
		t.id = 2
	}()
	return join(sb)
}

func u0375() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfn(t, func() int { return 3 }, fn)
		t.id = 2
		fn = nil
	}()
	return join(sb)
}

func u0376() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mdur(2*Sec, Sec, 5)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0377() string {
	var sb []string
	func() {
		xi := 11
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(cb, B(xi > 3))
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0378() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mp(pn, &n, pn, &n)
		ts[0].id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0379() string {
	var sb []string
	func() {
		xf := 2.25
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mf(1, xf)
		e.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0380() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xi := 11
		go cst.Rec(&sb, d, x8, 'a'+1, byte(xi))
		x8 = 99
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0381() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		t := T{id: 1, log: &sb, d: d}
		f := t.Mp
		go f(&n)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0382() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs, "a"+"b", cst, "")
		g.id = 2
	}()
	return join(sb)
}

func u0383() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mmix(x8, cs, 1 < 2, 1, &n, N(2))
		e.id = 2
		x8 = 99
		n = 99
	}()
	return join(sb)
}

func u0384() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl(nil)
		e.id = 2
	}()
	return join(sb)
}

func u0385() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, cr, 'a'+1, 'a')
	}()
	return join(sb)
}

func u0386() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mrune(t, cr, 'a'+1, cr, 'r', 65)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0387() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		g := G[int64]{id: 1, log: &sb, d: d}
		go g.M(-3, int64(xi))
		g.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0388() string {
	var sb []string
	func() {
		xd := Dur(3)
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mdur(xd, 2*Sec, xd)
		ts[1].id = 2
		k = 0
		xd = 99
	}()
	return join(sb)
}

func u0389() string {
	var sb []string
	func() {
		xstr := "xstr"
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mstr(Str("c"), cs+"?", xstr)
		ts[1].id = 2
		k = 0
		xstr = "changed"
	}()
	return join(sb)
}

func u0390() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mfn(func() int { return 3 })
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0391() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Msl(sl, nil, sl)
		e.T.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0392() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		p.Mcx(1, 1+2i, 1)
		p.id = 2
	}()
	return join(sb)
}

func u0393() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mf(0.5)
		<-d
	}()
	return join(sb)
}

func u0394() string {
	var sb []string
	func() {
		mkT(1, &sb, nil).Marr([2]byte{1, 2})
	}()
	return join(sb)
}

func u0395() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Many(true)
		e.T.id = 2
	}()
	return join(sb)
}

func u0396() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xstr := "xstr"
		p := &T{id: 1, log: &sb, d: d}
		go p.Mi(len(xstr), int64(xi))
		p.id = 2
		xi = 99
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0397() string {
	var sb []string
	func() {
		xr := 'x'
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mrune(xr, xr, 65)
		e.T.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0398() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mp(pn)
		t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0399() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Merr(errors.New("e"), errors.New("e"))
		e.id = 2
	}()
	return join(sb)
}

func u0400() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mdur(Sec, 5, 2*Sec)
		p.id = 2
	}()
	return join(sb)
}

func u0401() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(true, cb)
		g.id = 2
	}()
	return join(sb)
}

func u0402() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mmix('b', "a"+"b", false, ci, pn, x8, ci, 9, ci)
		e.id = 2
		x8 = 99
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0403() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Ms(cst)
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0404() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M(Str("c"), "a"+"b")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0405() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mp(&n, pn, pn)
		h.t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0406() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, 1<<3, ci, 'a')
	}()
	return join(sb)
}

func u0407() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(pn, nil)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0408() string {
	var sb []string
	func() {
		xf := 2.25
		x32 := float32(0.5)
		defer mkT(1, &sb, nil).Mf(x32, xf, float64(x32), 'a', 1<<3)
		xf = 99
		x32 = 99
	}()
	return join(sb)
}

func u0409() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mmix3(ci, cs, !cb)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0410() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xb := B(true)
		xr := 'x'
		xd := Dur(3)
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].M16v(-2, x8, ci, ci, xr, 1<<31, 1<<40, ci, ci, 1e3, cs+"!", xb, 65, 7, xd, 1<<15)
		ts[1].id = 2
		k = 0
		x8 = 99
		xb = !xb
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0411() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(0x7f, 7.0)
		t.id = 2
	}()
	return join(sb)
}

func u0412() string {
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

func u0413() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Marr()
		ts[0].id = 2
	}()
	return join(sb)
}

func u0414() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mfn(nil, func() int { return 3 })
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0415() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Many(nil)
		<-d
	}()
	return join(sb)
}

func u0416() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Marr(t, [...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0417() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfn(t, func() int { return xi })
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0418() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Many()
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0419() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mb(0x7f, 'a'+1, 7, 7.0)
		e.id = 2
	}()
	return join(sb)
}

func u0420() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := P{3, 4}
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mst(P{1, 2}, P{1, 2}, P{X: 1}, xp)
		m["k"] = T{id: 2, log: &sb, d: d}
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0421() string {
	var sb []string
	func() {
		x8 := byte(8)
		xi := 11
		x32 := float32(0.5)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mfix(byte(xi), cst, true, float64(x32), x8)
		e.id = 2
		x8 = 99
		xi = 99
		x32 = 99
	}()
	return join(sb)
}

func u0422() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mfn(func() int { return 3 })
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0423() string {
	var sb []string
	func() {
		xi := 11
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mi(xi, ci, 2.0, ci)
		e.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0424() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, nil, nil, pn)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0425() string {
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

func u0426() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mp()
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0427() string {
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

func u0428() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mbool(B(xi > 3), cb, !cb, 1 < 2)
		ts[1].id = 2
		k = 0
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0429() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(Str("s"), N(2), 'r')
		t.id = 2
	}()
	return join(sb)
}

func u0430() string {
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

func u0431() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mi(two())
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0432() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xf := 2.25
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mfix(byte(xi), cst, cb, xf, Sec)
		t.id = 2
		xi = 99
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0433() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mrune('a' + 1)
	}()
	return join(sb)
}

func u0434() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mst
		defer f()
		t.id = 2
	}()
	return join(sb)
}

func u0435() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 'a', 0x7f)
		<-d
	}()
	return join(sb)
}

func u0436() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mmix3(mix3())
		<-d
	}()
	return join(sb)
}

func u0437() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mstr(cs, cs, cs, xstr, cs)
		e.id = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0438() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mdur(5, 2*Sec)
	}()
	return join(sb)
}

func u0439() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(1, 1+2i)
		p.id = 2
	}()
	return join(sb)
}

func u0440() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		g.M(2*Sec, ci)
		g.id = 2
	}()
	return join(sb)
}

func u0441() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xb := B(true)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfix(t, cr, cs, 1 < 2, float64(x32), xb)
		t.id = 2
		x32 = 99
		xb = !xb
	}()
	return join(sb)
}

func u0442() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		p := &T{id: 1, log: &sb, d: d}
		go p.Merr(xe, nil)
		p.id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0443() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs, cs, cs)
	}()
	return join(sb)
}

func u0444() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(xc, 2i, 2i)
		e.T.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0445() string {
	var sb []string
	func() {
		xi := 11
		xb := B(true)
		xr := 'x'
		p := &T{id: 1, log: &sb, d: nil}
		defer p.M16v(ci, c8, -300, 'z', ci, ci, int64(xi), ci, ci, 2.5, Str("c"), xb, xr, byte(xi), 5, 1<<15, ci, 'z', ci)
		p.id = 2
		xi = 99
		xb = !xb
		xr = 'y'
	}()
	return join(sb)
}

func u0446() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(2.5, nil)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0447() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mstr("a"+"b", "lit", "lit")
		e.id = 2
	}()
	return join(sb)
}

func u0448() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := B(true)
		e := &E{T: T{id: 1, log: &sb, d: d}}
		go e.Mbool(xb, !cb, xb, 1 < 2, xb)
		e.id = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0449() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go Str("lit").RecS(&sb, d, xs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0450() string {
	var sb []string
	func() {
		xf := 2.25
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(xf, 2.5)
		g.id = 2
		xf = 99
	}()
	return join(sb)
}

func u0451() string {
	var sb []string
	func() {
		x64 := int64(64)
		x32 := float32(0.5)
		xd := Dur(3)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M16v(ci, ci, ci, 1<<15, 3, 3, x64, 3, x32, 2.5, "lit", !cb, 'r', 'a', xd, 9, 9, 1<<15)
		e.T.id = 2
		x64 = 99
		x32 = 99
		xd = 99
	}()
	return join(sb)
}

func u0452() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mi(two())
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0453() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Ms("lit", cs+"!", cst, Str("c"))
		ts[0].id = 2
	}()
	return join(sb)
}

func u0454() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Ms(cs+"!", cs)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0455() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mrune('r', cr, cr)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0456() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(pn, cs, cs)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0457() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Msl([]int{1, 2}, []int{1, 2})
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0458() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mstr(cst, string(rune(65)))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0459() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0460() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(false, cb)
		g.id = 2
	}()
	return join(sb)
}

func u0461() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mmix3(mix3())
	}()
	return join(sb)
}

func u0462() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		e.Mdur(5)
		e.id = 2
	}()
	return join(sb)
}

func u0463() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0464() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(&n, nil, pn, nil)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0465() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mrune(t, 65)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0466() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mfix(cr, cs+"!", !cb, 'a', 1.0)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0467() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mp(pn, &n, pn)
		e.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0468() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Marr([2]byte{1, 2}, [2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0469() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := Str("xs")
		go xs.RecS(&sb, d, xs, Str("c"))
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0470() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mst(P{1, 2})
		ts[0].id = 2
	}()
	return join(sb)
}

func u0471() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Many(nil...)
		t.id = 2
	}()
	return join(sb)
}

func u0472() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		T.Mfn(t, func() int { return 3 }, func() int { return 3 })
		t.id = 2
	}()
	return join(sb)
}

func u0473() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms("lit", cs+"!")
		t.id = 2
	}()
	return join(sb)
}

func u0474() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		go mkT(1, &sb, d).Msl(sl[:1], sl)
		<-d
	}()
	return join(sb)
}

func u0475() string {
	var sb []string
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Many
		defer f(xp, cs, 2i)
		t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0476() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mfix(t, 0x7f, "lit", B(xi > 3), 1, 'a'+1)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0477() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Marr([2]byte{1, 2}, [2]byte{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0478() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mdur(ci, 5, ci)
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0479() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := Str("xs")
		xb := B(true)
		n := 5
		pn := &n
		defer mkT(1, &sb, nil).M17(-2, x8, -300, 9, ci, 3, 5, 3, ci, ci, xs, xb, cr, 'a'+1, 5, cr, pn)
		x8 = 99
		xs = "changed"
		xb = !xb
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0480() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mmix('b', Str("c"), true, cf, pn, N(2), 9, 'z')
		h.t.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0481() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mmix(x8, cs+"!", cb, 1, pn, Sec, 1<<15)
		ts[0].id = 2
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0482() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mrune(cr)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0483() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mbool(1 < 2, 1 < 2, false)
		p.id = 2
	}()
	return join(sb)
}

func u0484() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mi(two())
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0485() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		e.Mf(0.5, ci, float64(x32), 1)
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0486() string {
	var sb []string
	func() {
		xf := 2.25
		xs := Str("xs")
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mfix(ci, xs, true, xf, nil)
		ts[1].id = 2
		k = 0
		xf = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0487() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Marr(t, [2]byte{1, 2}, [...]byte{3, 4}, [2]byte{1, 2})
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0488() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix('a'+1, Str("c"), !cb, float64(x32), []int{1})
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0489() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Msl()
		p.id = 2
	}()
	return join(sb)
}

func u0490() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: nil}
		p.Mm(mp, map[string]int{"a": 1})
		p.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0491() string {
	var sb []string
	func() {
		xi := 11
		g := G[byte]{id: 1, log: &sb, d: nil}
		defer g.M('a', byte(xi), c8)
		g.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0492() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go T{id: 1, log: &sb, d: d}.Mfn(func() int { return xi }, nil, nil)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0493() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, Str("c"))
		<-d
	}()
	return join(sb)
}

func u0494() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl([]int{1, 2}, sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0495() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(pn, pn, pn, pn)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0496() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[float64]{id: 1, log: &sb, d: d}
		go g.M(1<<3, 2.5, 2.5)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0497() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mif(N(1), nil)
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0498() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		h.t.Mp(pn, nil)
		h.t.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0499() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mmix3(c8, Str("c"), true)
	}()
	return join(sb)
}

func u0500() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mcx(xc, 1+2i)
		t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0501() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms("")
		t.id = 2
	}()
	return join(sb)
}

func u0502() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs)
	}()
	return join(sb)
}

func u0503() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		e.Mcx(xc)
		e.T.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0504() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Marr([2]byte{1, 2})
		e.id = 2
	}()
	return join(sb)
}

func u0505() string {
	var sb []string
	func() {
		xs := Str("xs")
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Ms(xs, cs)
		p.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0506() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mf(x32, 'a', 1, 2.5, 'a')
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0507() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mif()
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0508() string {
	var sb []string
	func() {
		xi := 11
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mb(byte(xi), 0x7f)
		t.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0509() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d, 7.0, 7.0, 7.0)
		<-d
	}()
	return join(sb)
}

func u0510() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mb(bytes3())
		t.id = 2
	}()
	return join(sb)
}

func u0511() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Merr(nil, errors.New("e"), xe)
		e.T.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0512() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mdur(Sec, 2*Sec, 5, xd)
		e.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0513() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		xr := 'x'
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(ci, ci, 3, 'z', xr, 1<<31, 1<<40, 3, x32, ci, cst, 1 < 2, xr, 7.0, 2*Sec, []int{1}, &n)
		ts[1].id = 2
		k = 0
		x32 = 99
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0514() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mstr("lit", xstr, xstr, string(rune(65)))
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0515() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: d}}
		go e.Mcx()
		e.T.id = 2
		<-d
	}()
	return join(sb)
}

func u0516() string {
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

func u0517() string {
	var sb []string
	func() {
		xstr := "xstr"
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mstr(Str("c"), "lit", "lit", xstr, "lit")
		e.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0518() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mmix3(9, "lit", cb)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0519() string {
	var sb []string
	func() {
		xr := 'x'
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mrune(xr, xr, 65)
		p.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0520() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Merr(nil, nil, errors.New("e"), xe)
		e.id = 2
		xe = nil
	}()
	return join(sb)
}

func u0521() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Merr(errors.New("e"))
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0522() string {
	var sb []string
	func() {
		xstr := "xstr"
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mstr(Str("c"), string(rune(65)), cs+"?", cs+"?", string(rune(65)), xstr)
		t.id = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0523() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mm(nil, mp, nil, map[string]int{"a": 1})
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0524() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		ts[k].Mm(map[string]int{"a": 1})
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0525() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mp(nil, nil, &n, pn)
		e.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0526() string {
	var sb []string
	func() {
		n := 5
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mmix(9, cs+"!", false, ci, &n, "s", 'z', 'z')
		m["k"] = T{id: 2, log: &sb, d: nil}
		n = 99
	}()
	return join(sb)
}

func u0527() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 0x7f)
	}()
	return join(sb)
}

func u0528() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		t := T{id: 1, log: &sb, d: nil}
		f := t.M16v
		defer f(ci, c8, 'q', 1<<15, 3, ci, ci, 3, 1, xf, cs, B(xi > 3), 'r', c8, 2*Sec)
		t.id = 2
		xi = 99
		xf = 99
	}()
	return join(sb)
}

func u0529() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mf(cf, float64(x32))
		e.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0530() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: d}
		go T.Msl(t, sl, sl)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0531() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		t.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0532() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mm()
		e.id = 2
	}()
	return join(sb)
}

func u0533() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, 7, 7.0, 0x7f)
		xs = "changed"
	}()
	return join(sb)
}

func u0534() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, "", "lit")
	}()
	return join(sb)
}

func u0535() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		defer g.M(pn, &n)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0536() string {
	var sb []string
	func() {
		xr := 'x'
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mrune('a'+1, xr, 'r')
		e.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0537() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mb(0x7f, 'a'+1, 7.0, 0x7f)
		e.id = 2
	}()
	return join(sb)
}

func u0538() string {
	var sb []string
	func() {
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M("", cs, cst, cs+"!")
		g.id = 2
	}()
	return join(sb)
}

func u0539() string {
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

func u0540() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: d}, T{id: 1, log: &sb, d: d}}
		k := 1
		go ts[k].Mp(pn, &n)
		ts[1].id = 2
		k = 0
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0541() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0542() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Msl([]int{1, 2}, []int{1, 2}, sl[:1])
		e.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0543() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mdur(2*Sec, xd)
		e.id = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0544() string {
	var sb []string
	func() {
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mstr("a"+"b", "lit", "lit", cs+"?")
		ts[1].id = 2
		k = 0
	}()
	return join(sb)
}

func u0545() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Msl
		defer f(sl[:1])
		t.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0546() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		defer T.M16v(t, -2, x8, ci, 9, ci, 1<<31, 'r', 1<<63, x32, ci, cs, 1 < 2, xr, 0x7f, ci, 1<<15)
		t.id = 2
		x8 = 99
		x32 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0547() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mdur(ci)
		h.t.id = 2
	}()
	return join(sb)
}

func u0548() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mstr("", "lit", cs, string(rune(65)))
		h.t.id = 2
	}()
	return join(sb)
}

func u0549() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: nil}
		g.M(pn, &n, nil, nil)
		g.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0550() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, 1<<3)
	}()
	return join(sb)
}

func u0551() string {
	var sb []string
	func() {
		xn := N(4)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mif(xn)
		h.t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0552() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mst(P{X: 1})
	}()
	return join(sb)
}

func u0553() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mb(7, 'a', 7.0, c8)
		e.id = 2
	}()
	return join(sb)
}

func u0554() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Many(7, cf, ci)
		h.t.id = 2
	}()
	return join(sb)
}

func u0555() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mfix(7.0, cs, B(xi > 3), 'a', Str("s"))
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0556() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mm(nil)
		t.id = 2
	}()
	return join(sb)
}

func u0557() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, Str("c"), cs+"!")
	}()
	return join(sb)
}

func u0558() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(2.0, ci, -3)
		g.id = 2
	}()
	return join(sb)
}

func u0559() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0560() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.M16v(t, -2, ci, ci, ci, ci, 3, 5, 1<<63, cf, 1e3, "lit", false, 'r', 'a'+1, ci, 1<<15, 'z', 1<<15, 'z')
		t.id = 2
	}()
	return join(sb)
}

func u0561() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Ms()
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0562() string {
	var sb []string
	func() {
		xr := 'x'
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mrune('a'+1, 'r', 65, xr, 'a'+1)
		t.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0563() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Marr([...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0564() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Merr(nil)
		h.t.id = 2
		<-d
	}()
	return join(sb)
}

func u0565() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mstr("", cs, cs, cs)
		e.id = 2
	}()
	return join(sb)
}

func u0566() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].Ms(Str("c"), "lit")
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0567() string {
	var sb []string
	func() {
		xstr := "xstr"
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mstr("a"+"b", cs, xstr, "lit")
		m["k"] = T{id: 2, log: &sb, d: nil}
		xstr = "changed"
	}()
	return join(sb)
}

func u0568() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "")
		xs = "changed"
	}()
	return join(sb)
}

func u0569() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E{T: T{id: 1, log: &sb, d: d}, extra: 5}
		go e.Mdur(Sec, Sec)
		e.id = 2
		<-d
	}()
	return join(sb)
}

func u0570() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mb(x8, c8, 1<<3, cr)
		t.id = 2
		x8 = 99
	}()
	return join(sb)
}

func u0571() string {
	var sb []string
	func() {
		x64 := int64(64)
		x32 := float32(0.5)
		xr := 'x'
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17(-2, c8, 3, ci, xr, 1<<31, x64, ci, x32, 2.5, "lit", 1 < 2, 'r', c8, Sec, struct{}{}, &n)
		ts[1].id = 2
		k = 0
		x64 = 99
		x32 = 99
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0572() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mm(map[string]int{"a": 1})
		p.id = 2
	}()
	return join(sb)
}

func u0573() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Mb(bytes3())
		e.id = 2
	}()
	return join(sb)
}

func u0574() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(cf, 1e3, 1e3)
		g.id = 2
	}()
	return join(sb)
}

func u0575() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mrune(cr, 'a'+1, 'r')
		p.id = 2
	}()
	return join(sb)
}

func u0576() string {
	var sb []string
	func() {
		cst.Rec(&sb, nil, 'a'+1, 'a', 7)
	}()
	return join(sb)
}

func u0577() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cs+"!", "a"+"b", cs+"!")
		xs = "changed"
	}()
	return join(sb)
}

func u0578() string {
	var sb []string
	func() {
		x8 := byte(8)
		xf := 2.25
		x32 := float32(0.5)
		xb := B(true)
		xr := 'x'
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.M16v(1, 9, 3, 9, xr, 3, 5, 1<<63, x32, xf, cs+"!", xb, 'r', x8, ci)
		e.T.id = 2
		x8 = 99
		xf = 99
		x32 = 99
		xb = !xb
		xr = 'y'
	}()
	return join(sb)
}

func u0579() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Ms(cs+"!", "")
		t.id = 2
	}()
	return join(sb)
}

func u0580() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Marr([...]byte{3, 4})
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0581() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(P{1, 2}, cr)
		g.id = 2
	}()
	return join(sb)
}

func u0582() string {
	var sb []string
	func() {
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Ms(cs)
		ts[0].id = 2
	}()
	return join(sb)
}

func u0583() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Ms(Str("c"), cs)
		p.id = 2
	}()
	return join(sb)
}

func u0584() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Marr([2]byte{1, 2}, [...]byte{3, 4})
		p.id = 2
	}()
	return join(sb)
}

func u0585() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mf
		defer f(x32, 2.5, 'a')
		t.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0586() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		xf := 2.25
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].M16v(-2, 9, -300, ci, ci, 3, x64, 1<<63, 0.5, xf, "a"+"b", cb, 'a'+1, 7, xd, ci)
		ts[0].id = 2
		x64 = 99
		xf = 99
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0587() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mdur(2*Sec, Sec, Sec, Sec, 5)
		e.id = 2
	}()
	return join(sb)
}

func u0588() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0589() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mst(t, P{}, P{})
		t.id = 2
	}()
	return join(sb)
}

func u0590() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mfix('a'+1, Str("c"), B(xi > 3), 2.5, cs)
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0591() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mm()
		p.id = 2
	}()
	return join(sb)
}

func u0592() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		p := &T{id: 1, log: &sb, d: nil}
		p.Mcx(xc, 1+2i)
		p.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0593() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mdur
		defer f(5, Sec)
		t.id = 2
	}()
	return join(sb)
}

func u0594() string {
	var sb []string
	func() {
		xr := 'x'
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].M17('a', c8, ci, ci, xr, 1<<31, 1<<40, 1<<63, cf, cf, cs+"!", 1 < 2, 'a'+1, ci, Sec, 'r', nil)
		ts[1].id = 2
		k = 0
		xr = 'y'
	}()
	return join(sb)
}

func u0595() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mm(t, nil, nil, mp)
		t.id = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0596() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mi(two())
		e.T.id = 2
	}()
	return join(sb)
}

func u0597() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mb()
		e.id = 2
	}()
	return join(sb)
}

func u0598() string {
	var sb []string
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: nil}}}
		defer e.Merr(errors.New("e"), nil)
		e.id = 2
	}()
	return join(sb)
}

func u0599() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xs := Str("xs")
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.M16v('a', x8, ci, ci, ci, 3, 1<<40, 1<<63, 1, 1e3, xs, false, 'r', 1<<3, 2*Sec)
		h.t.id = 2
		x8 = 99
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0600() string {
	var sb []string
	func() {
		xn := N(4)
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Mif(nil, N(1), xn, nil)
		h.t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0601() string {
	var sb []string
	func() {
		xn := N(4)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mif(N(1), xn, xn, nil)
		ts[0].id = 2
		xn = 99
	}()
	return join(sb)
}

func u0602() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		t := T{id: 1, log: &sb, d: d}
		go t.Merr(xe)
		t.id = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0603() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Merr()
		e.id = 2
	}()
	return join(sb)
}

func u0604() string {
	var sb []string
	func() {
		g := G[B]{id: 1, log: &sb, d: nil}
		defer g.M(1 < 2)
		g.id = 2
	}()
	return join(sb)
}

func u0605() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mb(bytes3())
		p.id = 2
	}()
	return join(sb)
}

func u0606() string {
	var sb []string
	func() {
		n := 5
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mp(&n)
		ts[1].id = 2
		k = 0
		n = 99
	}()
	return join(sb)
}

func u0607() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Many(nil, []int{1}, cst, N(2))
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0608() string {
	var sb []string
	func() {
		xi := 11
		defer T{id: 1, log: &sb, d: nil}.Mb(7, byte(xi))
		xi = 99
	}()
	return join(sb)
}

func u0609() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Many('a' + 1)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0610() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil, ci)
	}()
	return join(sb)
}

func u0611() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Str]{id: 1, log: &sb, d: d}
		go g.M("a"+"b", cs+"!")
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0612() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, cr)
		xs = "changed"
	}()
	return join(sb)
}

func u0613() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, cr)
	}()
	return join(sb)
}

func u0614() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mfn(nil, func() int { return 3 }, nil, func() int { return 3 })
		t.id = 2
	}()
	return join(sb)
}

func u0615() string {
	var sb []string
	func() {
		defer Str("lit").RecS(&sb, nil, cs, "a"+"b")
	}()
	return join(sb)
}

func u0616() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Ms("", "lit", "a"+"b")
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0617() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).M17('a', ci, -300, 1<<15, 3, 3, -3, ci, 1, 'a', "a"+"b", !cb, 65, 'a', Sec, true, pn)
		p.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0618() string {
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

func u0619() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(nil, nil)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0620() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Msl(nil)
	}()
	return join(sb)
}

func u0621() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Msl(nil, sl[:1], nil)
		p.id = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0622() string {
	var sb []string
	func() {
		xn := N(4)
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mif(t, N(1), xn)
		t.id = 2
		xn = 99
	}()
	return join(sb)
}

func u0623() string {
	var sb []string
	func() {
		x8 := byte(8)
		n := 5
		pn := &n
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mmix('b', "", false, 1, pn, x8)
		ts[1].id = 2
		k = 0
		x8 = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0624() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer Str("lit").Rec(&sb, nil, 0x7f, x8, ci)
		x8 = 99
	}()
	return join(sb)
}

func u0625() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		g := G[*int]{id: 1, log: &sb, d: d}
		go g.M(pn, pn, &n, nil)
		g.id = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0626() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Msl(t, nil)
		t.id = 2
	}()
	return join(sb)
}

func u0627() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go mkT(1, &sb, d).Mmix3(mix3())
		<-d
	}()
	return join(sb)
}

func u0628() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go p.Mstr("a"+"b", cs, "lit", cs+"?")
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0629() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mcx(1 + 2i)
	}()
	return join(sb)
}

func u0630() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, cs, "lit", "")
		xs = "changed"
	}()
	return join(sb)
}

func u0631() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[Dur]{id: 1, log: &sb, d: d}
		go g.M(5, 5, Sec)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0632() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mi(ci, 1<<40)
	}()
	return join(sb)
}

func u0633() string {
	var sb []string
	func() {
		defer cst.Rec(&sb, nil)
	}()
	return join(sb)
}

func u0634() string {
	var sb []string
	func() {
		defer mkT(1, &sb, nil).Mbool(1 < 2, 1 < 2, !cb)
	}()
	return join(sb)
}

func u0635() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		defer e.Mcx()
		e.id = 2
	}()
	return join(sb)
}

func u0636() string {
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

func u0637() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		var i IM = t
		defer i.Mfix(7.0, "", cb, 1e3, nil)
		t.id = 2
	}()
	return join(sb)
}

func u0638() string {
	var sb []string
	func() {
		xp := P{3, 4}
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mst
		defer f(P{1, 2}, P{X: 1}, P{}, xp)
		t.id = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0639() string {
	var sb []string
	func() {
		xr := 'x'
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mrune('r', xr, xr, 'r', 65)
		p.id = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0640() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer T.Mst(t, P{X: 1}, P{1, 2})
		t.id = 2
	}()
	return join(sb)
}

func u0641() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go t.Many(ci, N(2))
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0642() string {
	var sb []string
	func() {
		xi := 11
		ts := [2]T{T{id: 1, log: &sb, d: nil}, T{id: 1, log: &sb, d: nil}}
		k := 1
		defer ts[k].Mbool(B(xi > 3), !cb, true)
		ts[1].id = 2
		k = 0
		xi = 99
	}()
	return join(sb)
}

func u0643() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb('a', 'a'+1, 7, 1<<3)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0644() string {
	var sb []string
	func() {
		xs := Str("xs")
		t := T{id: 1, log: &sb, d: nil}
		defer T.Many(t, xs)
		t.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0645() string {
	var sb []string
	func() {
		xd := Dur(3)
		ts := []T{T{id: 1, log: &sb, d: nil}}
		defer ts[0].Mdur(2*Sec, xd, ci, Sec)
		ts[0].id = 2
		xd = 99
	}()
	return join(sb)
}

func u0646() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, xs)
		xs = "changed"
	}()
	return join(sb)
}

func u0647() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []T{T{id: 1, log: &sb, d: d}}
		go ts[0].M16v(-2, ci, ci, 'z', ci, 3, 2.0, 3, 1, 1, cs, 1 < 2, 65, 1<<3, 2*Sec, 'z')
		ts[0].id = 2
		<-d
	}()
	return join(sb)
}

func u0648() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].Mst(P{}, P{X: 1}, P{})
		m["k"] = T{id: 2, log: &sb, d: d}
		<-d
	}()
	return join(sb)
}

func u0649() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mbool(cb, !cb, true)
	}()
	return join(sb)
}

func u0650() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mfn(func() int { return xi }, nil)
		h.t.id = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0651() string {
	var sb []string
	func() {
		xp := P{3, 4}
		defer mkT(1, &sb, nil).Mst(xp)
		xp.X = 99
	}()
	return join(sb)
}

func u0652() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		h := struct{ t T }{T{id: 1, log: &sb, d: d}}
		go h.t.Mfn(fn)
		h.t.id = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0653() string {
	var sb []string
	func() {
		e := &E{T: T{id: 1, log: &sb, d: nil}}
		e.Mmix3(mix3())
		e.id = 2
	}()
	return join(sb)
}

func u0654() string {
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

func u0655() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mcx(1)
		e.T.id = 2
	}()
	return join(sb)
}

func u0656() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(Str("s"))
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0657() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.Rec(&sb, nil, c8, cr, 0x7f)
		xs = "changed"
	}()
	return join(sb)
}

func u0658() string {
	var sb []string
	func() {
		xs := Str("xs")
		g := G[Str]{id: 1, log: &sb, d: nil}
		defer g.M(cs, xs, cs, cst)
		g.id = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0659() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		f := t.Mf
		defer f(cf, ci, ci, 1)
		t.id = 2
	}()
	return join(sb)
}

func u0660() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := Dur(3)
		m := map[string]T{"k": T{id: 1, log: &sb, d: d}}
		go m["k"].M17(1, 'b', -300, 9, 3, 1<<31, 5, 3, 1, 1<<3, cs+"!", cb, 'a'+1, 'a', xd, cst, nil)
		m["k"] = T{id: 2, log: &sb, d: d}
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0661() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &T{id: 1, log: &sb, d: d}
		go (*p).Mmix3(mix3())
		p.id = 2
		<-d
	}()
	return join(sb)
}

func u0662() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Ms("a" + "b")
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0663() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mfn()
		e.id = 2
	}()
	return join(sb)
}

func u0664() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		var i IM = t
		go i.Mb(1 << 3)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0665() string {
	var sb []string
	func() {
		n := 5
		defer mkT(1, &sb, nil).Mp(&n)
		n = 99
	}()
	return join(sb)
}

func u0666() string {
	var sb []string
	func() {
		g := G[int64]{id: 1, log: &sb, d: nil}
		defer g.M(2.0)
		g.id = 2
	}()
	return join(sb)
}

func u0667() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go cst.Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0668() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mif(N(1))
		p.id = 2
	}()
	return join(sb)
}

func u0669() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Mp(pn, pn, pn)
		e.T.id = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0670() string {
	var sb []string
	func() {
		g := G[Dur]{id: 1, log: &sb, d: nil}
		defer g.M(5, 5)
		g.id = 2
	}()
	return join(sb)
}

func u0671() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		g.M(1)
		g.id = 2
	}()
	return join(sb)
}

func u0672() string {
	var sb []string
	func() {
		g := G[any]{id: 1, log: &sb, d: nil}
		defer g.M(Sec, 2i)
		g.id = 2
	}()
	return join(sb)
}

func u0673() string {
	var sb []string
	func() {
		xi := 11
		p := &T{id: 1, log: &sb, d: nil}
		defer p.Mbool(false, B(xi > 3), cb, !cb)
		p.id = 2
		xi = 99
	}()
	return join(sb)
}

func u0674() string {
	var sb []string
	func() {
		anys := []any{1, "a", nil}
		t := T{id: 1, log: &sb, d: nil}
		defer T.Many(t, anys...)
		t.id = 2
		anys[0] = 99
	}()
	return join(sb)
}

func u0675() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mrune('r', cr, 'a'+1, cr, 'a'+1)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0676() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go T{id: 1, log: &sb, d: d}.Marr([2]byte{1, 2})
		<-d
	}()
	return join(sb)
}

func u0677() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		p := &T{id: 1, log: &sb, d: d}
		go p.Mf(x32, 1e3, 1, ci, float64(x32))
		p.id = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0678() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Msl()
	}()
	return join(sb)
}

func u0679() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mstr("a"+"b", string(rune(65)), cs)
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0680() string {
	var sb []string
	func() {
		xs := Str("xs")
		defer xs.RecS(&sb, nil, "lit", cs+"!", "a"+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0681() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mf(0.5, 2.5, float64(x32), 2.5, cf)
		p.id = 2
		x32 = 99
	}()
	return join(sb)
}

func u0682() string {
	var sb []string
	func() {
		Str("lit").Rec(&sb, nil, 1<<3)
	}()
	return join(sb)
}

func u0683() string {
	var sb []string
	func() {
		e := E{T: T{id: 1, log: &sb, d: nil}, extra: 5}
		defer e.Mbool(!cb)
		e.id = 2
	}()
	return join(sb)
}

func u0684() string {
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

func u0685() string {
	var sb []string
	func() {
		defer Str("lit").Rec(&sb, nil, c8, 7.0)
	}()
	return join(sb)
}

func u0686() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := T{id: 1, log: &sb, d: d}
		go T.Mdur(t, Sec, 5)
		t.id = 2
		<-d
	}()
	return join(sb)
}

func u0687() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mcx(1, xc)
		t.id = 2
		xc = 9
	}()
	return join(sb)
}

func u0688() string {
	var sb []string
	func() {
		g := G[float64]{id: 1, log: &sb, d: nil}
		defer g.M(1, 'a', ci, cf)
		g.id = 2
	}()
	return join(sb)
}

func u0689() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[any]{id: 1, log: &sb, d: d}
		go g.M(cs)
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0690() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Ms()
		e.T.id = 2
	}()
	return join(sb)
}

func u0691() string {
	var sb []string
	func() {
		t := T{id: 1, log: &sb, d: nil}
		defer t.Mb(bytes3())
		t.id = 2
	}()
	return join(sb)
}

func u0692() string {
	var sb []string
	func() {
		e := EP{T: &T{id: 1, log: &sb, d: nil}}
		defer e.Msl([]int{1, 2}, []int{1, 2}, nil)
		e.T.id = 2
	}()
	return join(sb)
}

func u0693() string {
	var sb []string
	func() {
		m := map[string]T{"k": T{id: 1, log: &sb, d: nil}}
		defer m["k"].Mi(two())
		m["k"] = T{id: 2, log: &sb, d: nil}
	}()
	return join(sb)
}

func u0694() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := G[byte]{id: 1, log: &sb, d: d}
		go g.M(7.0, ci, 'a')
		g.id = 2
		<-d
	}()
	return join(sb)
}

func u0695() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go Str("lit").RecS(&sb, d, "a"+"b", "")
		<-d
	}()
	return join(sb)
}

func u0696() string {
	var sb []string
	func() {
		defer T{id: 1, log: &sb, d: nil}.Mm()
	}()
	return join(sb)
}

func u0697() string {
	var sb []string
	func() {
		h := struct{ t T }{T{id: 1, log: &sb, d: nil}}
		defer h.t.Ms()
		h.t.id = 2
	}()
	return join(sb)
}

func u0698() string {
	var sb []string
	func() {
		p := &T{id: 1, log: &sb, d: nil}
		defer (*p).Mcx(1+2i, 1+2i, 1, 1+2i)
		p.id = 2
	}()
	return join(sb)
}

func u0699() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		go T{id: 1, log: &sb, d: d}.Mstr(cs+"!", "lit", string(rune(65)), string(rune(65)), xstr, string(rune(65)))
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0700() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := E2{E{T: T{id: 1, log: &sb, d: d}}}
		go e.Mdur(Sec, 2*Sec, 2*Sec, 5, ci)
		e.id = 2
		<-d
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
	show(244, u0244)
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
