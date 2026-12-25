// Generated: one conversion site a unit (return, send, composite literal, comparison).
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

type Rec struct {
	F8   byte
	FI   int
	F64  int64
	FF32 float32
	FF   float64
	FS   Str
	Fstr string
	FB   B
	FR   rune
	FU16 uint16
	FD   Dur
	FC   complex64
	FA   any
	FP   *int
	FSl  []int
	FM   map[string]int
	FFn  func() int
	FSt  fmt.Stringer
	FE   error
}

type P2 struct {
	A byte
	S Str
	D Dur
	X any
	F float32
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

func show(id int, f func() string) { fmt.Printf("%04d %s\n", id, f()) }

func u0001() string {
	xb := B(true)
	var i any = xb
	s := "other"
	switch i {
	case -2:
		s = "first"
	case int8('a' + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0002() string {
	m := map[float64]rune{ci + cf: ci + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0003() string {
	var v string
	v = ("lit")
	w := []string{v, "a" + "b" + "c"}
	w = append(w, cs, ("lit"))
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0004() string {
	xstr := "xstr"
	c := make(chan int)
	go func() {
		c <- len(xstr)
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0005() string {
	n := 5
	pn := &n
	var i any = pn
	s := fmt.Sprint(i == nil, i != N(2), 7 == i)
	return s
}

func u0006() string {
	x64 := int64(64)
	sl := []int{1, 2, 3}
	f := func() (a []int, b int64, err error) {
		return sl[:1], x64, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0007() string {
	c := make(chan string, 3)
	c <- cs
	c <- cs
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0008() string {
	m := map[B]byte{ci > 3: 7.5 - 0.5}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0009() string {
	n := 5
	pn := &n
	var i any = int('r')
	s := fmt.Sprint(i == ci, i == int(-1), i != pn)
	return s
}

func u0010() string {
	f := func(v int8, w ...uint32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci+1, 3, 3)
	return s
}

func u0011() string {
	c := make(chan int8, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a':
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0012() string {
	xi := 11
	f := func() (a func() int, b int64, err error) {
		return func() int { return xi }, 5, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0013() string {
	xb := B(true)
	xd := Dur(3)
	rs := []P2{{-(-1), cs, xd, xb, 0.5}, {A: 'a' + 'b' - 'a', X: 7}, {S: "", D: xd}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0014() string {
	c := make(chan uint8)
	go func() {
		c <- 1 << 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0015() string {
	rs := []P2{{1 << 3, "a" + "b", -Sec, cs, 0.5}, {A: 7.5 - 0.5, X: nil}, {S: "x" + cst, D: -Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0016() string {
	m := map[uint16]uint16{cr * 2: 1<<15 + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0017() string {
	xe := errors.New("xe")
	f := func() (a int, b uint16, err error) {
		return ci + 1, 9, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0018() string {
	x32 := float32(0.5)
	var v float32 = cf * 2
	s := fmt.Sprint(v == x32, v != 1<<3, v < 1<<3, cf*2 >= v)
	return s
}

func u0020() string {
	c := make(chan int16)
	go func() {
		c <- 1 << 9
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0021() string {
	xi := 11
	m := map[string][]int64{"k": {int64(xi), ci + 1}}
	a := [2][2]uint64{{ci + 1, 3}, {1: ci}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0022() string {
	m := map[string]uint64{"a": 3, "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0023() string {
	m := map[rune]int32{cr + 1: 'a' + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0024() string {
	x8 := byte(8)
	var v byte = ci * 2
	var i any = x8
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr)
	return s
}

func u0025() string {
	xi := 11
	r := Rec{FB: false, FFn: func() int { return xi }}
	s := sh(r.FB) + " " + sh(r.FFn)
	return s
}

func u0026() string {
	f := func(k bool) int32 {
		if k {
			return ci + 1
		}
		return ci
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0027() string {
	c := make(chan map[string]int)
	go func() {
		c <- map[string]int{"a": 1}
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0028() string {
	m := map[string]int8{"a": ci + 1, "b": 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0029() string {
	xc := complex64(1 + 1i)
	m := map[string][]complex64{"k": {'a' + 1, xc}}
	a := [2][2]float32{{ci / 5, ci + 1}, {1: ci}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0030() string {
	c := make(chan []int, 2)
	var out chan<- []int = c
	out <- nil
	go func() { out <- []int{1, 2} }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0031() string {
	c := make(chan int32)
	go func() {
		c <- cr + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0032() string {
	var v int = cr - 'a'
	var i any = 'a' + 1.0
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0033() string {
	n := 5
	pn := &n
	r := Rec{FI: 1 << 3, FU16: 1 << 15, Fstr: "a" + cs, FP: pn}
	s := sh(r.FI) + " " + sh(r.FU16) + " " + sh(r.Fstr) + " " + sh(r.FP)
	return s
}

func u0034() string {
	xn := N(4)
	a := [3]fmt.Stringer{N(1), N(1), xn}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0035() string {
	m := map[int32]rune{'q': cr}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0036() string {
	r := Rec{FU16: cr * 2, F64: 1<<40 + 1, FE: nil}
	s := sh(r.FU16) + " " + sh(r.F64) + " " + sh(r.FE)
	return s
}

func u0037() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ci*2, cs, 1<<3, cb
	p.FF32 = (0.5)
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0038() string {
	x32 := float32(0.5)
	rs := []P2{{'a' + 1, `raw` + "b", ci, 7 / 2, x32}, {A: 7.5 - 0.5, X: -(1)}, {S: "", D: 5}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0039() string {
	var i any = Dur(Sec)
	s := fmt.Sprint(i == 'a'+1, i == Dur(ci*1000), i != ci)
	return s
}

func u0040() string {
	xr := 'x'
	var v int32 = xr
	var i any = true
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0041() string {
	m := map[string]int8{"a": -2, "b": 'a' + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0042() string {
	var v string = "a" + "b" + "c"
	var i any = cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cs)
	return s
}

func u0043() string {
	a := [...]int64{2: 1<<40 + 1, ci + 1, 0: ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0044() string {
	f := func() (int16, Str) { return -300, cs }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0045() string {
	m := map[string]float32{"a": 1 / 2.0, "b": 'a' + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0046() string {
	var i any = ci + cf
	s := fmt.Sprint(i == !cb, i != "a"+cs, 'a'+1 == i)
	return s
}

func u0047() string {
	n := 5
	f := func(k bool) *int {
		if k {
			return nil
		}
		return &n
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0048() string {
	var i any = int64(4.0 / 2)
	s := fmt.Sprint(i == 1<<40, i == int64(ci), i != 1<<3+0.5)
	return s
}

func u0049() string {
	var i any = uint16(cr * 2)
	s := fmt.Sprint(i == 1<<15, i == uint16(cr*2), i != cb && true)
	return s
}

func u0050() string {
	xr := 'x'
	f := func(k bool) rune {
		if k {
			return xr
		}
		return ('r')
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0051() string {
	c := make(chan uint8, 2)
	var out chan<- uint8 = c
	out <- ci + 1
	go func() { out <- ci }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0052() string {
	rs := []P2{{1 + c8, "", ci * 1000, 7 / 2, cf}, {A: cf * 2, X: 2.5}, {S: cs, D: ci + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0053() string {
	m := map[string]float32{"a": cf * 2, "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0054() string {
	xe := errors.New("xe")
	f := func() (a map[string]int, b int8, err error) {
		return map[string]int{"a": 1}, 'a' + 1, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0056() string {
	c := make(chan int8)
	go func() {
		c <- 'a'
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0057() string {
	xc := complex64(1 + 1i)
	var i any = complex64(1 + 2i)
	s := fmt.Sprint(i == ci+1, i == complex64(xc), i != 1.0)
	return s
}

func u0058() string {
	r := Rec{F8: cr, F64: 2.0, FD: Sec}
	s := sh(r.F8) + " " + sh(r.F64) + " " + sh(r.FD)
	return s
}

func u0059() string {
	m := map[string][]uint16{"k": {ci + 1, cr * 2}}
	a := [2][2]byte{{7.0, 'z' - 1}, {1: c8}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0060() string {
	mp := map[string]int{"k": 1}
	c := make(chan map[string]int, 2)
	var out chan<- map[string]int = c
	out <- mp
	go func() { out <- mp }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0062() string {
	x32 := float32(0.5)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+ci, "", 5, (7)
	p.FF32 = x32
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0063() string {
	xb := B(true)
	n := 5
	pn := &n
	var i any = xb
	s := fmt.Sprint(i == pn, i != c8, N(2) == i)
	return s
}

func u0064() string {
	r := P2{cf * 2, cst, Sec, "s", cf * 2}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0065() string {
	x8 := byte(8)
	r := Rec{FU16: ci, FA: x8}
	s := sh(r.FU16) + " " + sh(r.FA)
	return s
}

func u0066() string {
	var i any = !cb
	s := fmt.Sprint(i == -(1), i != nil, 7 == i)
	return s
}

func u0067() string {
	x8 := byte(8)
	rs := []P2{{7.0, ("a" + "b"), 5, len(cs), -cf}, {A: ci + 1, X: x8}, {S: cs + cs, D: 1 << 3}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0068() string {
	var v uint16
	v = ci + 1
	w := []uint16{v, 1<<15 + 1}
	w = append(w, ci, 'a'+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0069() string {
	xr := 'x'
	var v int32
	v = ci
	w := []int32{v, ci + 1}
	w = append(w, cr+1, xr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0070() string {
	m := map[string]byte{"a" + "b": 7.0}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0071() string {
	m := map[string]B{"a": true, "b": cs == "cs"}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0072() string {
	xr := 'x'
	var v rune
	v = 65
	w := []rune{v, 'a' + 1}
	w = append(w, xr, 1<<3)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0073() string {
	rs := []P2{{'z' - 1, "a" + cs, Sec, cf, 1}, {A: -(-1), X: -(1)}, {S: cs, D: ci * 1000}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0074() string {
	var i any = Sec * 2
	s := fmt.Sprint(i == c8, i != ci+1, 'r' == i)
	return s
}

func u0075() string {
	xp := P{3, 4}
	c := make(chan any, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xp:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0076() string {
	f := func() (uint16, string) { return ci, cs + "?" }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0077() string {
	a := []Dur{ci + 1, ci * 1000, ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0078() string {
	var i any = cst + "x"
	s := fmt.Sprint(i == 7/2.0, i != struct{}{}, c8+1 == i)
	return s
}

func u0079() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- ci + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0080() string {
	n := 5
	xe := errors.New("xe")
	f := func() (a *int, b string, err error) {
		return &n, string(rune(65)), xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0081() string {
	xr := 'x'
	var i any = int32(1 << 3)
	s := fmt.Sprint(i == xr, i == int32(cr+1), i != 1+2i)
	return s
}

func u0082() string {
	m := map[Dur]uint8{ci * 1000: ci + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0083() string {
	f := func(k bool) Str {
		if k {
			return ""
		}
		return "x" + cst
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0084() string {
	fn := func() int { return 9 }
	m := map[int32]func() int{ci + 1: fn}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0085() string {
	c := make(chan int, 2)
	var out chan<- int = c
	out <- ci + 1
	go func() { out <- ci }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0086() string {
	r := P2{0x7f, cst + "x", Sec + 1, 2.5, cf * 2}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0087() string {
	var v int64 = 5
	s := fmt.Sprint(v == -(ci), v != 'a'+1, v < 'r', cf*2 >= v)
	return s
}

func u0088() string {
	f := func() (uint32, Str) { return 1 << 31, `raw` + "b" }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0089() string {
	n := 5
	pn := &n
	f := func(v *int, w ...complex64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(pn, ci+1, 1)
	return s
}

func u0090() string {
	sl := []int{1, 2, 3}
	f := func() ([]int, int64) { return sl[:1], 1 << 40 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0091() string {
	var i any = uint32(ci + 1)
	s := fmt.Sprint(i == ci+1, i == uint32(ci+1), i != 1<<3+0.5)
	return s
}

func u0092() string {
	xc := complex64(1 + 1i)
	n := 5
	r := Rec{FFn: func() int { return 3 }, FM: nil, FC: xc, FP: &n, F8: c8 + 1}
	s := sh(r.FFn) + " " + sh(r.FM) + " " + sh(r.FC) + " " + sh(r.FP) + " " + sh(r.F8)
	return s
}

func u0093() string {
	x64 := int64(64)
	f := func() int64 { return x64 }
	s := sh(f())
	return s
}

func u0094() string {
	r := Rec{FM: nil, F8: c8 + 1}
	s := sh(r.FM) + " " + sh(r.F8)
	return s
}

func u0095() string {
	a := [...]uint16{2: 'a' + 1, 9, 0: ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0096() string {
	rs := []P2{{7 / 2, ("lit"), 2 * Sec, nil, 1 / 2.0}, {A: 7.0, X: cb}, {S: cs + cs, D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0097() string {
	n := 5
	pn := &n
	var i any = pn
	s := "other"
	switch i {
	case ci % 5:
		s = "first"
	case byte(1 << ci >> 10):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0098() string {
	f := func() B { return 1 < 2 }
	s := sh(f())
	return s
}

func u0099() string {
	xi := 11
	rs := []P2{{byte(xi), "", 2*Sec + ci, ci, ci + 1}, {A: ('a' + 1), X: cs}, {S: "x" + cst, D: ci * 1000}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0100() string {
	f := func() (error, uint8) { return errors.New("e"), 1 << 3 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0101() string {
	f := func() Dur { return ci + 1 }
	s := sh(f())
	return s
}

func u0102() string {
	x32 := float32(0.5)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+ci, "", 'a'+1, cst+"x"
	p.FF32 = x32
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0103() string {
	f := func() (r float64) {
		r = (2.5)
		return
	}
	s := sh(f())
	return s
}

func u0104() string {
	m := map[int]int64{ci: cf * 2}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0105() string {
	f := func() any { return 3 }
	g := func() uint64 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0106() string {
	r := Rec{FSt: N(1), FI: len(cs) + 1, FE: errors.New("e"), FM: nil}
	s := sh(r.FSt) + " " + sh(r.FI) + " " + sh(r.FE) + " " + sh(r.FM)
	return s
}

func u0107() string {
	f := func() float32 { return 'a' + 1 }
	s := sh(f())
	return s
}

func u0108() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = cf*2, Str("c"), Sec, cst
	p.FF32 = 'a' + 1
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0109() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'|1, Str("c"), ci, int64(5)
	p.FF32 = 1 / 2.0
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0110() string {
	c := make(chan int8)
	go func() {
		c <- 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0111() string {
	f := func() (a float64, b int8, err error) {
		return 1 / 2.0, 'a' + 1, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0112() string {
	c := make(chan uint32, 3)
	c <- ci
	c <- cr * 2
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0114() string {
	f := func() (uint64, rune) { return 1 << 63, 'a' + ci }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0116() string {
	xb := B(true)
	var v B
	v = ci > 3
	w := []B{v, cs == "cs"}
	w = append(w, xb, false)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0117() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0118() string {
	m := map[Dur]error{-Sec: nil}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0119() string {
	f := func(k bool) int64 {
		if k {
			return -(ci)
		}
		return ci
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0120() string {
	m := map[string]int8{"a": 'a' + 1, "b": 1 << 3}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0121() string {
	var v Str = Str("c")
	s := fmt.Sprint(v == `raw`, v != `raw`, v < `raw`, Str("c") >= v)
	return s
}

func u0122() string {
	xi := 11
	a := []int64{int64(xi), 4.0 / 2, int64(xi)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0123() string {
	f := func(v int, w ...float32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(cr-'a', cf)
	return s
}

func u0124() string {
	r := P2{7 / 2, "lit", 'a' + 1, 7 / 2, cf * 2}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0125() string {
	var v rune = 65
	var i any = "s"
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci+1)
	return s
}

func u0126() string {
	x32 := float32(0.5)
	m := map[float64]string{float64(x32): "a" + "b" + "c"}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0127() string {
	m := map[string][]float32{"k": {ci + 1, (0.5)}}
	a := [2][2]byte{{cr, 'a' | 1}, {1: ^0 & 0x7f}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0128() string {
	f := func() any { return ci }
	g := func() int64 { return -(ci) }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0129() string {
	a := [3]uint32{1 << 31, 'a' + 1, ci + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0130() string {
	x8 := byte(8)
	c := make(chan byte)
	go func() {
		c <- x8
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0131() string {
	a := []B{true, !true}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0132() string {
	f := func() any { return ci }
	g := func() uint32 { return 1 << 31 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0133() string {
	c := make(chan func() int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- nil:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0134() string {
	var v int32 = 'q'
	var i any = !cb
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr+1)
	return s
}

func u0135() string {
	c := make(chan int16)
	go func() {
		c <- 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0136() string {
	a := [3]int8{1, 1, ci}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0137() string {
	f := func(k bool) byte {
		if k {
			return 'a' | 1
		}
		return c8 + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0138() string {
	a := []int16{cr * 2, 3, ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0139() string {
	a := [3]uint8{'b', 'b', 'a' + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0140() string {
	var i any = complex64(1 << 3)
	s := fmt.Sprint(i == cf*2, i == complex64(1), i != cst)
	return s
}

func u0141() string {
	xs := Str("xs")
	r := P2{ci, xs, -Sec, "a" + cs, 0.5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0142() string {
	f := func() (r complex64) {
		r = 2i
		return
	}
	s := sh(f())
	return s
}

func u0143() string {
	xp := P{3, 4}
	var v uint16 = 'z'
	var i any = xp
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'z')
	return s
}

func u0144() string {
	m := map[uint16]int{1<<15 + 1: 1 << 3}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0145() string {
	f := func() (r uint64) {
		r = ci
		return
	}
	s := sh(f())
	return s
}

func u0146() string {
	r := Rec{FFn: nil, F8: 1 + c8}
	s := sh(r.FFn) + " " + sh(r.F8)
	return s
}

func u0147() string {
	f := func() (any, uint64) { return c8, 3 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0148() string {
	var i any = 1.0
	s := fmt.Sprint(i == cs, i != !cb, 1<<3 == i)
	return s
}

func u0149() string {
	c := make(chan uint8, 3)
	c <- ci
	c <- 'b'
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0150() string {
	var v uint32 = ci + 1
	s := fmt.Sprint(v == cr*2, v != 3, v < ci, 1<<31+1 >= v)
	return s
}

func u0151() string {
	xn := N(4)
	f := func(k bool) fmt.Stringer {
		if k {
			return nil
		}
		return xn
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0152() string {
	c := make(chan uint32, 3)
	c <- 'a' + 1
	c <- cr * 2
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0153() string {
	c := make(chan uint64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0154() string {
	a := []Dur{-Sec, Sec}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0155() string {
	c := make(chan string, 3)
	c <- "a" + "b" + "c"
	c <- "lit"
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0156() string {
	f := func() (string, uint32) { return "a" + cs, 1 << 31 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0158() string {
	a := []int8{ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0159() string {
	r := &Rec{FP: nil, FFn: func() int { return 3 }}
	s := sh(r.FP) + " " + sh(r.FFn)
	return s
}

func u0160() string {
	a := [3]float32{cf, ci, 1 / 2.0}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0161() string {
	x8 := byte(8)
	a := [3]byte{7.0, x8, 0x7f}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0162() string {
	r := P2{('a' + 1), cs + cs, ci, 7, cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0163() string {
	xs := Str("xs")
	f := func() (r any) {
		r = xs
		return
	}
	s := sh(f())
	return s
}

func u0164() string {
	xs := Str("xs")
	xd := Dur(3)
	m := map[string][]Str{"k": {("lit"), xs}}
	a := [2][2]Dur{{ci, ci * 1000}, {1: xd}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0165() string {
	c := make(chan Str, 2)
	var out chan<- Str = c
	out <- `raw`
	go func() { out <- cs + cs }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0166() string {
	var v int64 = -(ci)
	var i any = 2.5 * 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr*2)
	return s
}

func u0167() string {
	f := func() (B, uint64) { return cb && true, 1 << 63 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0168() string {
	var v int32
	v = 'a' + 1
	w := []int32{v, cr + 1}
	w = append(w, ci, ci)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0169() string {
	x32 := float32(0.5)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7/2, cs+"!", 'a'+1, 1.0
	p.FF32 = x32
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0170() string {
	f := func(v B, w ...string) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(cb && true, cs+"?", cs, cs)
	return s
}

func u0171() string {
	a := [3]any{2.5, cs, true}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0172() string {
	rs := []P2{{'z' - 1, `raw` + "b", 2*Sec + ci, 1 << 3, 1 << 3}, {A: 7.5 - 0.5, X: 1<<3 + 0.5}, {S: Str("c"), D: ci + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0173() string {
	f := func() (r Str) {
		r = ("lit")
		return
	}
	s := sh(f())
	return s
}

func u0174() string {
	xb := B(true)
	xd := Dur(3)
	rs := []P2{{ci, `raw` + "b", ci * 1000, xb, ci}, {A: 'a' + ci, X: 2.5 * 2}, {S: cs, D: xd}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0175() string {
	x8 := byte(8)
	f := func() (uint8, uint8) { return x8, 1 << 3 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0176() string {
	xs := Str("xs")
	var i any = xs
	s := "other"
	switch i {
	case 1 << 3:
		s = "first"
	case int(5):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0177() string {
	a := []Str{("lit"), "a" + "b", "a" + "b" + "c"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0178() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0179() string {
	r := P2{ci * 2, "", -Sec, P{1, 2}, 1 / 2.0}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0180() string {
	var i any = 1.0
	s := "other"
	switch i {
	case 2i:
		s = "first"
	case any(len(cs)):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0181() string {
	f := func(v int32, w ...string) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(3)
	return s
}

func u0182() string {
	f := func() any { return 1 << 3 }
	g := func() int { return 'r' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0183() string {
	f := func(v error, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(nil, cs, cs)
	return s
}

func u0184() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1+c8, "a"+"b", Sec, 'a'+1
	p.FF32 = 1 << 3
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0185() string {
	xi := 11
	f := func(k bool) func() int {
		if k {
			return func() int { return xi }
		}
		return func() int { return xi }
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0186() string {
	xb := B(true)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8, "lit", ci*1000, xb
	p.FF32 = 'a' + 1
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0187() string {
	a := [3]Str{"a" + cs, cs + cs, ""}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0189() string {
	c := make(chan error, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- errors.New("e"):
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0190() string {
	f := func() any { return ci }
	g := func() uint32 { return ci }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0191() string {
	m := map[string][]rune{"k": {1 << 3, cr + 1}}
	a := [2][2]int64{{-(ci), cr * 2}, {1: 1 << 40}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0192() string {
	rs := []P2{{'a', cs + cs, Sec + 1, 'a' + 1, 0.5}, {A: 7, X: 1 << 3}, {S: cs + cs, D: (5)}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0193() string {
	a := [...]float64{2: ci, 1 << 3, 0: (2.5)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0194() string {
	var v Dur = (5)
	var i any = c8 + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 2*Sec+ci)
	return s
}

func u0195() string {
	var v byte
	v = cr + 1
	w := []byte{v, ci + 1}
	w = append(w, ('a' + 1), 'a'+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0196() string {
	var i any = cb && true
	s := "other"
	switch i {
	case Str("c"):
		s = "first"
	case Str("a" + "b"):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0197() string {
	a := []float32{'a' + 1, cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0198() string {
	xd := Dur(3)
	xe := errors.New("xe")
	m := map[string][]error{"k": {xe, nil}}
	a := [2][2]Dur{{Sec, xd}, {1: ci + 1}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0199() string {
	f := func(v int32, w ...uint32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(3, 1<<31+1, 1<<31, 3)
	return s
}

func u0200() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0201() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0202() string {
	c := make(chan int16, 3)
	c <- 'a' + 1
	c <- -300
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0203() string {
	fn := func() int { return 9 }
	m := map[string]func() int{"a": nil, "b": fn}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0204() string {
	m := map[string][]Dur{"k": {Sec + 1, 2 * Sec}}
	a := [2][2]uint64{{3, cr * 2}, {1: 1 << 63}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0205() string {
	a := [3]byte{'a', ('a' + 1), cr + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0206() string {
	f := func() (a string, b int32, err error) {
		return string(rune(65)), 'a' + 1, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0207() string {
	xe := errors.New("xe")
	f := func() (a byte, b complex64, err error) {
		return 7 / 2, 1 + 2i, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0208() string {
	xs := Str("xs")
	var i any = int64('a' + 1)
	s := fmt.Sprint(i == 'r', i == int64(cr*2), i != xs)
	return s
}

func u0209() string {
	var v uint32 = cr * 2
	s := fmt.Sprint(v == ci, v != 1<<31, v < ci, cr*2 >= v)
	return s
}

func u0210() string {
	var v rune
	v = 'a' + ci
	w := []rune{v, 'r'}
	w = append(w, cr, ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0211() string {
	f := func() uint64 { return 'a' + 1 }
	s := sh(f())
	return s
}

func u0212() string {
	xs := Str("xs")
	var i any = Str("s")
	s := fmt.Sprint(i == xs, i != ci+1, 'a'+1 == i)
	return s
}

func u0213() string {
	f := func() (string, int32) { return "a" + cs, ci }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0214() string {
	var i any = ci
	s := fmt.Sprint(i == c8, i != 1+2i, c8+1 == i)
	return s
}

func u0215() string {
	var i any = 1 < 2
	s := "other"
	switch i {
	case cb:
		s = "first"
	case B(true):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0216() string {
	n := 5
	pn := &n
	a := [...]any{2: Str("s"), true, 0: pn}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0217() string {
	f := func(v Str, w ...uint32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f("a"+("b"+"c"), 'a'+1, 'a'+1, 'a'+1)
	return s
}

func u0218() string {
	m := map[int]uint32{'r': ci}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0219() string {
	xc := complex64(1 + 1i)
	m := map[string][]error{"k": {nil, errors.New("e")}}
	a := [2][2]complex64{{xc, 1}, {1: 1 + 2i}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0220() string {
	f := func() (Str, uint64) { return "lit", cr * 2 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0221() string {
	var i any = byte(c8)
	s := fmt.Sprint(i == ^0&0x7f, i == byte(7), i != 'a'+1)
	return s
}

func u0222() string {
	xc := complex64(1 + 1i)
	sl := []int{1, 2, 3}
	fn := func() int { return 9 }
	r := Rec{FU16: 1<<15 + 1, FSl: sl, FC: xc, FFn: fn, FF32: ci}
	s := sh(r.FU16) + " " + sh(r.FSl) + " " + sh(r.FC) + " " + sh(r.FFn) + " " + sh(r.FF32)
	return s
}

func u0223() string {
	mp := map[string]int{"k": 1}
	f := func() map[string]int { return mp }
	s := sh(f())
	return s
}

func u0224() string {
	var v int8 = 1
	var i any = Str("s")
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'a'+1)
	return s
}

func u0225() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0226() string {
	mp := map[string]int{"k": 1}
	m := map[string][]map[string]int{"k": {mp, mp}}
	a := [2][2]uint16{{'a' + 1, ci + 1}, {1: 9}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0227() string {
	x32 := float32(0.5)
	var v float64 = 1e3
	s := fmt.Sprint(v == ci+1, v != 2.5, v < 'a', float64(x32) >= v)
	return s
}

func u0228() string {
	m := map[string]int16{"a": ci, "b": 1 << 9}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0229() string {
	c := make(chan int16, 3)
	c <- cr * 2
	c <- ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0230() string {
	rs := []P2{{0x7f, "a" + ("b" + "c"), 1 << 3, 1 < 2, (0.5)}, {A: +7, X: struct{}{}}, {S: "a" + "b" + "c", D: ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0231() string {
	f := func() any { return 1 << 3 }
	g := func() Dur { return Sec + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0232() string {
	var i any = ci + 1
	s := "other"
	switch i {
	case 1 << 40:
		s = "first"
	case int64(1 << 40):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0233() string {
	c := make(chan uint64, 3)
	c <- 1<<63 + 1
	c <- ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0234() string {
	var i any = 'a' + 1.0
	s := fmt.Sprint(i == cst+"x", i != int64(5), cf == i)
	return s
}

func u0235() string {
	var v rune = 'a' + 1
	var i any = cr
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr+1)
	return s
}

func u0236() string {
	a := [3]uint64{ci, 1<<63 + 1, 3}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0237() string {
	a := []any{Sec, Str("s"), cst, c8}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0238() string {
	m := map[int64]B{-3: !true}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0239() string {
	sl := []int{1, 2, 3}
	r := Rec{FSl: sl[:1], FF: 1<<3 + 0.5, Fstr: "lit", F64: 1<<40 + 1, FA: c8}
	s := sh(r.FSl) + " " + sh(r.FF) + " " + sh(r.Fstr) + " " + sh(r.F64) + " " + sh(r.FA)
	return s
}

func u0240() string {
	c := make(chan int16, 3)
	c <- -300
	c <- 'a' + 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0241() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = cr+1, `raw`+"b", 2*Sec, 1 < 2
	p.FF32 = 0.5
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0242() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+'b'-'a', `raw`, 5, int64(5)
	p.FF32 = ci / 5
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0244() string {
	a := [3]uint64{'a' + 1, 1<<63 + 1, cr * 2}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0245() string {
	f := func() int8 { return ci }
	s := sh(f())
	return s
}

func u0246() string {
	r := &Rec{F64: 'a' + 1, Fstr: ("lit")}
	s := sh(r.F64) + " " + sh(r.Fstr)
	return s
}

func u0248() string {
	var i any = Str(`raw` + "b")
	s := fmt.Sprint(i == "", i == Str("lit"), i != ci+cf)
	return s
}

func u0249() string {
	var i any = cb
	s := fmt.Sprint(i == nil, i != "a"+cs, 1+2i == i)
	return s
}

func u0250() string {
	c := make(chan int32, 3)
	c <- 1 << 3
	c <- ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0251() string {
	var i any = int(len(cs) + 1)
	s := fmt.Sprint(i == 'a'+1, i == int(ci+1), i != int64(5))
	return s
}

func u0252() string {
	m := map[string]int8{"a": 1 << 3, "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0253() string {
	r := Rec{FE: errors.New("e"), FU16: 'a' + 1, FM: map[string]int{"a": 1}, FS: cs + "!"}
	s := sh(r.FE) + " " + sh(r.FU16) + " " + sh(r.FM) + " " + sh(r.FS)
	return s
}

func u0254() string {
	f := func(v rune, w ...int8) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(65, ci+1, 'a', -(ci))
	return s
}

func u0255() string {
	var i any = any((7))
	s := fmt.Sprint(i == Sec*2, i == any("a"+cs), i != -(1))
	return s
}

func u0256() string {
	var v rune
	v = ci + 1
	w := []rune{v, 'r'}
	w = append(w, 'a'*1, cr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0257() string {
	xd := Dur(3)
	var v Dur = -Sec
	s := fmt.Sprint(v == 2*Sec+ci, v != xd, v < ci+1, ci*1000 >= v)
	return s
}

func u0258() string {
	var v Dur = (5)
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0259() string {
	c := make(chan int8, 2)
	var out chan<- int8 = c
	out <- -2
	go func() { out <- ci + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0260() string {
	xstr := "xstr"
	r := Rec{Fstr: xstr, FB: cs == "cs"}
	s := sh(r.Fstr) + " " + sh(r.FB)
	return s
}

func u0261() string {
	r := P2{7, "a" + "b", 2*Sec + ci, 7 / 2.0, -cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0262() string {
	m := map[string][]rune{"k": {'a' * 1, cr}}
	a := [2][2]int{{cr - 'a', ci + 1}, {1: ci + 1}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0263() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0264() string {
	m := map[string][]int8{"k": {-2, 'a'}}
	a := [2][2]float32{{1 / 2.0, ci}, {1: 1 << 3}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0265() string {
	f := func(v Dur, w ...float32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(2*Sec+ci, 1)
	return s
}

func u0266() string {
	xr := 'x'
	mp := map[string]int{"k": 1}
	r := Rec{FR: xr, FM: mp}
	s := sh(r.FR) + " " + sh(r.FM)
	return s
}

func u0267() string {
	f := func() any { return 1 }
	g := func() float64 { return 'a' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0268() string {
	xs := Str("xs")
	rs := []P2{{7 / 2, cs, -Sec, ci, cf * 2}, {A: 1 << ci >> 10, X: nil}, {S: xs, D: 'a' + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0269() string {
	c := make(chan uint64, 2)
	var out chan<- uint64 = c
	out <- 1 << 63
	go func() { out <- 1<<63 + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0270() string {
	xs := Str("xs")
	f := func() (uint64, any) { return ci, xs }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0271() string {
	var v string
	v = cs
	w := []string{v, cs}
	w = append(w, string(rune(65)), "a"+cs)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0272() string {
	f := func(k bool) int8 {
		if k {
			return 1 << 3
		}
		return 'a' + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0273() string {
	c := make(chan int64, 3)
	c <- -3
	c <- 5
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0274() string {
	c := make(chan float64)
	go func() {
		c <- 1 << 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0275() string {
	f := func() float64 { return 'a' + 1.5 }
	s := sh(f())
	return s
}

func u0276() string {
	m := map[string][]int16{"k": {'a' + 1, -300}}
	a := [2][2]int16{{ci, 'q'}, {1: -300}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0277() string {
	a := [...]int{2: 'a' + 1, 5, 0: 5}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0278() string {
	f := func() any { return cr + 1 }
	g := func() int32 { return 'q' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0279() string {
	r := P2{1 + c8, "a" + ("b" + "c"), (5), 1 << 3, 1 << 3}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0280() string {
	var i any = cr + 1
	s := fmt.Sprint(i == ci, i != ci+cf, N(2) == i)
	return s
}

func u0281() string {
	f := func() uint16 { return 1 << 15 }
	s := sh(f())
	return s
}

func u0282() string {
	xstr := "xstr"
	r := Rec{FC: ci + 1, Fstr: xstr, FE: errors.New("e")}
	s := sh(r.FC) + " " + sh(r.Fstr) + " " + sh(r.FE)
	return s
}

func u0283() string {
	c := make(chan uint8, 3)
	c <- 'a' + 1
	c <- ci + 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0284() string {
	var v int8 = -(ci)
	s := fmt.Sprint(v == -(ci), v != ci+1, v < 1, 1<<3 >= v)
	return s
}

func u0285() string {
	var i any = Str("a" + "b")
	s := fmt.Sprint(i == `raw`+"b", i == Str(""), i != ci+cf)
	return s
}

func u0286() string {
	xs := Str("xs")
	var i any = Sec * 2
	s := "other"
	switch i {
	case "":
		s = "first"
	case Str(xs):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0287() string {
	f := func(k bool) B {
		if k {
			return cs == "cs"
		}
		return 1 < 2 || cb
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0288() string {
	c := make(chan int8, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a' + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0289() string {
	f := func(v rune, w ...B) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(65, cb)
	return s
}

func u0290() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == N(1), st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0291() string {
	var i any = len(cs)
	s := "other"
	switch i {
	case 3:
		s = "first"
	case int32('a' + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0292() string {
	xstr := "xstr"
	m := map[string][]float32{"k": {cf * 2, cf}}
	a := [2][2]string{{"a" + cs, xstr}, {1: xstr}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0293() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, cs, 2*Sec, cr+1
	p.FF32 = ci
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0294() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 1 << 31:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0295() string {
	c := make(chan int)
	go func() {
		c <- 'r'
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0296() string {
	var i any = ci + 1
	s := fmt.Sprint(i == 7, i != ci+cf, (7) == i)
	return s
}

func u0298() string {
	xstr := "xstr"
	var v string = ("lit")
	var i any = cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == xstr)
	return s
}

func u0299() string {
	r := P2{ci * 2, `raw`, 5, cst, -cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0300() string {
	f := func() (any, int) { return 'a' + 1.0, 5 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0301() string {
	sl := []int{1, 2, 3}
	f := func(v []int, w ...complex64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(sl, cf*2, 1<<3)
	return s
}

func u0302() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8, cs+"!", ci, 2i
	p.FF32 = 0.5
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0303() string {
	var i any = ci + cf
	s := fmt.Sprint(i == 1<<3, i != P{1, 2}, int64(5) == i)
	return s
}

func u0304() string {
	xd := Dur(3)
	var i any = cb
	s := "other"
	switch i {
	case xd:
		s = "first"
	case Dur((5)):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0305() string {
	m := map[byte]complex64{0x7f: 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0306() string {
	c := make(chan map[string]int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- map[string]int{"a": 1}:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0307() string {
	xr := 'x'
	c := make(chan int32, 2)
	var out chan<- int32 = c
	out <- xr
	go func() { out <- cr + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0308() string {
	c := make(chan byte, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- cf * 2:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0309() string {
	f := func() any { return 1<<3 + 0.5 }
	s := sh(f())
	return s
}

func u0310() string {
	f := func() any { return +7 }
	g := func() byte { return 7.0 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0311() string {
	m := map[string][]func() int{"k": {nil, nil}}
	a := [2][2]int16{{ci + 1, cr * 2}, {1: -300}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0312() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0313() string {
	f := func() (r uint32) {
		r = 3
		return
	}
	s := sh(f())
	return s
}

func u0314() string {
	a := [...]Dur{2: Sec, (5), 0: 1 << 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0315() string {
	r := Rec{F64: 1<<40 + 1, FA: 1 < 2}
	s := sh(r.F64) + " " + sh(r.FA)
	return s
}

func u0316() string {
	c := make(chan int16)
	go func() {
		c <- 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0317() string {
	f := func() any { return cf }
	g := func() float32 { return cf * 2 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0318() string {
	rs := []P2{{^0 & 0x7f, "x" + cst, ci + 1, int64(5), 1 / 2.0}, {A: 7.0, X: true}, {S: cst + "x", D: 2 * Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0319() string {
	mp := map[string]int{"k": 1}
	f := func() (r map[string]int) {
		r = mp
		return
	}
	s := sh(f())
	return s
}

func u0320() string {
	a := [3]Dur{ci, 2*Sec + ci, 2 * Sec}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0321() string {
	xi := 11
	a := []func() int{func() int { return xi }}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0322() string {
	var i any = ci + cf
	s := fmt.Sprint(i == 1+2i, i != 2.5*2, cst == i)
	return s
}

func u0323() string {
	xe := errors.New("xe")
	r := Rec{FE: xe, FB: 1 < 2 || cb}
	s := sh(r.FE) + " " + sh(r.FB)
	return s
}

func u0324() string {
	a := [3]any{cr + 1, ci, Str("s")}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0325() string {
	xi := 11
	xd := Dur(3)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = byte(xi), cs, xd, 7/2.0
	p.FF32 = (0.5)
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0326() string {
	f := func() (r fmt.Stringer) {
		r = N(1)
		return
	}
	s := sh(f())
	return s
}

func u0327() string {
	c := make(chan int64, 3)
	c <- cf * 2
	c <- 2.0
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0328() string {
	var i any = uint64(1<<63 + 1)
	s := fmt.Sprint(i == ci+1, i == uint64(1<<63), i != "a"+"b")
	return s
}

func u0329() string {
	a := [3]any{ci + cf, 1.0, (7)}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0330() string {
	xn := N(4)
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0331() string {
	var i any = !cb
	s := fmt.Sprint(i == 7/2.0, i != Str("s"), "a"+cs == i)
	return s
}

func u0332() string {
	xstr := "xstr"
	m := map[string][]int{"k": {len(xstr), -1}}
	a := [2][2]int32{{'a' + 1, ci + 1}, {1: 3}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0333() string {
	a := [...]Str{2: "a" + ("b" + "c"), ("lit"), 0: "x" + cst}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0334() string {
	f := func() any { return nil }
	g := func() fmt.Stringer { return nil }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0335() string {
	c := make(chan float64, 2)
	var out chan<- float64 = c
	out <- 2.5
	go func() { out <- ci / 5 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0336() string {
	m := map[string][][]int{"k": {[]int{1, 2}, nil}}
	a := [2][2]B{{ci > 3, (true)}, {1: 1 < 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0337() string {
	r := P2{'z' - 1, cs + cs, Sec, nil, -cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0338() string {
	c := make(chan complex64, 3)
	c <- 1 << 3
	c <- ci + 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0339() string {
	c := make(chan any)
	go func() {
		c <- 7 / 2
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0340() string {
	m := map[string]uint32{"a": 1<<31 + 1, "b": 'a' + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0341() string {
	m := map[uint64]int{ci + 1: ci}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0342() string {
	xn := N(4)
	m := map[byte]fmt.Stringer{cr: xn}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0343() string {
	var i any = int64(5)
	s := fmt.Sprint(i == int64(5), i != cb && true, "a"+cs == i)
	return s
}

func u0344() string {
	c := make(chan uint8, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- c8:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0345() string {
	c := make(chan int32, 3)
	c <- 'a' + 1
	c <- 1 << 3
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0346() string {
	f := func(k bool) byte {
		if k {
			return (7)
		}
		return cr + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0347() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, cs+cs, 1<<3, nil
	p.FF32 = ci
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0348() string {
	f := func(k bool) int32 {
		if k {
			return cr + 1
		}
		return 'a' + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0349() string {
	var i any = N(2)
	s := fmt.Sprint(i == 1<<3, i != 'a'+1, c8+1 == i)
	return s
}

func u0350() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = cr+1, `raw`+"b", Sec, Sec*2
	p.FF32 = 1
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0351() string {
	f := func(v rune, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(1<<3, "a"+("b"+"c"), "a"+cs, cs)
	return s
}

func u0352() string {
	n := 5
	pn := &n
	xe := errors.New("xe")
	r := Rec{FM: nil, FR: 'r', FP: pn, FE: xe, F64: 4.0 / 2}
	s := sh(r.FM) + " " + sh(r.FR) + " " + sh(r.FP) + " " + sh(r.FE) + " " + sh(r.F64)
	return s
}

func u0353() string {
	m := map[uint64]float64{'a' + 1: 1e3}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0354() string {
	r := P2{c8 + 1, cst, Sec, cs, 1 / 2.0}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0355() string {
	f := func(k bool) uint8 {
		if k {
			return ci
		}
		return 'b'
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0356() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 3:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0357() string {
	f := func() (a int16, b int8, err error) {
		return ci, ci, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0358() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ('a' + 1), cs, 2*Sec+ci, "a"+cs
	p.FF32 = 0.5
	p.FU16 += cr * 2
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0359() string {
	f := func() any { return 'a' + 'b' - 'a' }
	g := func() byte { return 'a' | 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0360() string {
	var i any = Sec * 2
	s := fmt.Sprint(i == Sec*2, i != "s", -(1) == i)
	return s
}

func u0361() string {
	c := make(chan any, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- !cb:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0362() string {
	c := make(chan int16)
	go func() {
		c <- 'q'
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0363() string {
	xr := 'x'
	var v int32 = xr
	s := fmt.Sprint(v == ci+1, v != cr+1, v < ci+1, cr+1 >= v)
	return s
}

func u0364() string {
	c := make(chan Dur)
	go func() {
		c <- ci
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0365() string {
	var i any = string("lit")
	s := fmt.Sprint(i == cs, i == string(cs+"?"), i != P{1, 2})
	return s
}

func u0366() string {
	f := func() (r string) {
		r = "a" + "b"
		return
	}
	s := sh(f())
	return s
}

func u0367() string {
	a := []int32{ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0368() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0369() string {
	xs := Str("xs")
	var i any = P{1, 2}
	s := fmt.Sprint(i == xs, i != len(cs), xs == i)
	return s
}

func u0370() string {
	c := make(chan uint8, 2)
	var out chan<- uint8 = c
	out <- ci + 1
	go func() { out <- ci }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0371() string {
	f := func(k bool) complex64 {
		if k {
			return 1 + 2i
		}
		return 1 + 2i
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0372() string {
	x8 := byte(8)
	var i any = true
	s := fmt.Sprint(i == 2i, i != x8, cb == i)
	return s
}

func u0373() string {
	var v int32 = 'q'
	var i any = 7
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr+1)
	return s
}

func u0374() string {
	xstr := "xstr"
	c := make(chan int, 2)
	var out chan<- int = c
	out <- len(xstr)
	go func() { out <- len(cs) + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0375() string {
	m := map[string][]int16{"k": {1 << 9, 'a' + 1}}
	a := [2][2]int64{{ci + 1, 'r'}, {1: cf * 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0376() string {
	a := [...]uint16{2: 1<<15 + 1, 1 << 15, 0: ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0377() string {
	c := make(chan string, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- string(rune(65)):
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0378() string {
	var v int32
	v = ci
	w := []int32{v, ci}
	w = append(w, ci, cr+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0379() string {
	xs := Str("xs")
	r := P2{ci + 1, cs + "!", ci * 1000, xs, ci}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0380() string {
	xstr := "xstr"
	f := func() (a Dur, b int, err error) {
		return (5), len(xstr), errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0381() string {
	a := [3]float64{1, 'a', 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0382() string {
	var v uint64 = 1<<63 + 1
	s := fmt.Sprint(v == 3, v != 3, v < 3, 1<<63+1 >= v)
	return s
}

func u0383() string {
	xstr := "xstr"
	c := make(chan int, 3)
	c <- -1
	c <- len(xstr)
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0384() string {
	f := func() any { return 'a' }
	g := func() float64 { return cf * 2 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0385() string {
	rs := []P2{{ci * 2, ("a" + "b"), (5), (7), 1 << 3}, {A: +7, X: struct{}{}}, {S: "a" + cs, D: Sec + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0386() string {
	xs := Str("xs")
	rs := []P2{{7 / 2, xs, Sec + 1, 7, ci + 1}, {A: 1 + c8, X: 1 + 2i}, {S: "a" + "b", D: Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0387() string {
	xstr := "xstr"
	var v int
	v = 5
	w := []int{v, cr - 'a'}
	w = append(w, -1, len(xstr))
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0388() string {
	r := P2{1 + c8, "lit", 2 * Sec, cr + 1, cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0389() string {
	xe := errors.New("xe")
	f := func() (a int32, b string, err error) {
		return ci, cs + "?", xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0390() string {
	xi := 11
	a := [3]func() int{func() int { return 3 }, func() int { return 3 }, func() int { return xi }}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0391() string {
	x32 := float32(0.5)
	a := [...]float64{2: float64(x32), 1 / 2.0, 0: 1e3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0392() string {
	a := [3]uint32{'a' + 1, 'a' + 1, ci + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0393() string {
	var v Dur = Sec
	var i any = 'r'
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0394() string {
	m := map[string][]int{"k": {ci, ci + 1}}
	a := [2][2]int32{{'q', ci + 1}, {1: 'q'}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0395() string {
	a := []uint8{1 << 3, 'b', c8, (9)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0396() string {
	c := make(chan Dur, 2)
	var out chan<- Dur = c
	out <- Sec
	go func() { out <- ci }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0397() string {
	f := func() uint16 { return 'z' }
	s := sh(f())
	return s
}

func u0398() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0399() string {
	f := func() (r Dur) {
		r = (5)
		return
	}
	s := sh(f())
	return s
}

func u0400() string {
	f := func(k bool) float32 {
		if k {
			return 1 / 2.0
		}
		return -cf
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0401() string {
	xstr := "xstr"
	f := func() (a int, b Dur, err error) {
		return len(xstr), ci, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0402() string {
	xe := errors.New("xe")
	r := Rec{FB: !cb, FC: ci + 1, FE: xe}
	s := sh(r.FB) + " " + sh(r.FC) + " " + sh(r.FE)
	return s
}

func u0403() string {
	xp := P{3, 4}
	var i any = cf
	s := fmt.Sprint(i == 'a'+1.0, i != xp, cf == i)
	return s
}

func u0404() string {
	a := []Str{cs + cs, `raw` + "b"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0405() string {
	xr := 'x'
	f := func() (int64, int32) { return cr * 2, xr }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0406() string {
	f := func() (byte, complex64) { return 'a' + 1, ci + 1 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0407() string {
	f := func() (r uint32) {
		r = cr * 2
		return
	}
	s := sh(f())
	return s
}

func u0408() string {
	c := make(chan int8, 2)
	var out chan<- int8 = c
	out <- -2
	go func() { out <- 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0409() string {
	f := func() (uint16, uint64) { return cr * 2, 'a' + 1 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0410() string {
	xi := 11
	c := make(chan int64, 3)
	c <- 1 << 40
	c <- int64(xi)
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0411() string {
	x64 := int64(64)
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- x64:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0412() string {
	r := &Rec{FA: !cb, FSt: nil, FF: cf * 2}
	s := sh(r.FA) + " " + sh(r.FSt) + " " + sh(r.FF)
	return s
}

func u0413() string {
	xi := 11
	f := func() (byte, byte) { return byte(xi), 7.5 - 0.5 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0414() string {
	xc := complex64(1 + 1i)
	n := 5
	pn := &n
	m := map[string][]*int{"k": {pn, pn}}
	a := [2][2]complex64{{xc, 1 + 2i}, {1: xc}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0415() string {
	var v B
	v = !true
	w := []B{v, 1 < 2}
	w = append(w, (true), true)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0416() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ^0&0x7f, `raw`+"b", 5, cs
	p.FF32 = 1
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0417() string {
	f := func(v func() int, w ...uint32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(nil, 'a'+1, 1<<31+1, cr*2)
	return s
}

func u0418() string {
	f := func() uint64 { return cr * 2 }
	s := sh(f())
	return s
}

func u0419() string {
	a := [3]Str{"lit", "a" + ("b" + "c"), `raw` + "b"}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0420() string {
	var i any = "a" + "b"
	s := fmt.Sprint(i == ci, i != cr+1, cr == i)
	return s
}

func u0421() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0422() string {
	xstr := "xstr"
	var v string
	v = "a" + cs
	w := []string{v, string(rune(65))}
	w = append(w, string(rune(65)), xstr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0423() string {
	r := P2{('a' + 1), cst + "x", 'a' + 1, int64(5), (0.5)}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0424() string {
	c := make(chan complex64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0425() string {
	m := map[string]uint32{"a": ci + 1, "b": cr * 2}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0427() string {
	c := make(chan float64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a':
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0428() string {
	f := func() any { return ci + 1 }
	g := func() any { return 2.5 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0429() string {
	m := map[string]uint16{"a": cr * 2, "b": 'z'}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0430() string {
	m := map[string][]Str{"k": {cs, Str("c")}}
	a := [2][2]uint16{{'z', ci + 1}, {1: cr * 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0431() string {
	f := func(k bool) rune {
		if k {
			return cr
		}
		return cr + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0432() string {
	f := func() any { return Sec * 2 }
	s := sh(f())
	return s
}

func u0433() string {
	xs := Str("xs")
	var i any = uint16(1 << 15)
	s := fmt.Sprint(i == ci, i == uint16(ci+1), i != xs)
	return s
}

func u0434() string {
	var i any = Dur(ci + 1)
	s := fmt.Sprint(i == Sec, i == Dur('a'+1), i != ci+cf)
	return s
}

func u0435() string {
	xf := 2.25
	a := [3]float64{1, 1, xf}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0436() string {
	a := [3]complex64{1 + 2i, ci + 1, 1 + 2i}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0437() string {
	var i any = 'r'
	s := "other"
	switch i {
	case 65:
		s = "first"
	case rune(1 << 3):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0438() string {
	n := 5
	m := map[string]*int{"a": &n, "b": nil}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0439() string {
	f := func() string { return "a" + "b" + "c" }
	s := sh(f())
	return s
}

func u0440() string {
	xstr := "xstr"
	f := func(v uint32, w ...int) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci+1, len(xstr), len(xstr))
	return s
}

func u0441() string {
	f := func() (a int16, b int32, err error) {
		return 3, cr + 1, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0442() string {
	sl := []int{1, 2, 3}
	r := Rec{Fstr: "lit", FR: cr, FE: nil, FSl: sl[:1]}
	s := sh(r.Fstr) + " " + sh(r.FR) + " " + sh(r.FE) + " " + sh(r.FSl)
	return s
}

func u0443() string {
	r := P2{1 << ci >> 10, "a" + "b", ci + 1, "s", (0.5)}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0444() string {
	var i any = nil
	s := fmt.Sprint(i == 2.5, i != 1<<3+0.5, ci+cf == i)
	return s
}

func u0445() string {
	x8 := byte(8)
	var i any = ci + 1
	s := fmt.Sprint(i == c8+1, i != x8, 2.5 == i)
	return s
}

func u0446() string {
	f := func() (r uint64) {
		r = 1 << 63
		return
	}
	s := sh(f())
	return s
}

func u0447() string {
	var v uint32 = 3
	s := fmt.Sprint(v == ci, v != 1<<31+1, v < 1<<31, 3 >= v)
	return s
}

func u0448() string {
	xd := Dur(3)
	f := func(k bool) Dur {
		if k {
			return xd
		}
		return 1 << 3
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0449() string {
	xs := Str("xs")
	f := func() (r any) {
		r = xs
		return
	}
	s := sh(f())
	return s
}

func u0450() string {
	f := func() rune { return 1 << 3 }
	s := sh(f())
	return s
}

func u0451() string {
	xb := B(true)
	m := map[string]B{"a" + "b" + "c": xb}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0452() string {
	xb := B(true)
	var i any = xb
	s := fmt.Sprint(i == Sec*2, i != c8+1, cst == i)
	return s
}

func u0453() string {
	var v rune
	v = cr + 1
	w := []rune{v, ci + 1}
	w = append(w, cr+1, cr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0454() string {
	xn := N(4)
	m := map[string]fmt.Stringer{"a": N(1), "b": xn}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0455() string {
	m := map[any]uint16{cst: ci + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0456() string {
	f := func() int64 { return 4.0 / 2 }
	s := sh(f())
	return s
}

func u0457() string {
	f := func() any { return 1 << 31 }
	g := func() uint32 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0458() string {
	var v float64 = cf * 2
	s := fmt.Sprint(v == ci, v != 1, v < 'a'+1.5, 1/2.0 >= v)
	return s
}

func u0459() string {
	a := [...]float64{2: 2.5, 2.5, 0: 'a' + 1.5}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0460() string {
	var v uint64 = 1<<63 + 1
	var i any = 1 + 2i
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 3)
	return s
}

func u0461() string {
	f := func(v int16, w ...float64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(cr * 2)
	return s
}

func u0462() string {
	var v float64
	v = cf
	w := []float64{v, ci + cf}
	w = append(w, (2.5), ci+cf)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0463() string {
	f := func(k bool) B {
		if k {
			return cb && true
		}
		return cs == "cs"
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0464() string {
	var i any = "a" + cs
	s := fmt.Sprint(i == Sec, i != 'r', ci == i)
	return s
}

func u0465() string {
	a := []uint32{ci + 1, ci, 1<<31 + 1, ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0466() string {
	m := map[string]any{"a": cst + "x", "b": cf}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0467() string {
	xs := Str("xs")
	xb := B(true)
	rs := []P2{{^0 & 0x7f, xs, ci * 1000, xb, cf}, {A: 7, X: Sec * 2}, {S: "lit", D: ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0468() string {
	c := make(chan map[string]int)
	go func() {
		c <- nil
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0469() string {
	a := [3]float64{1 / 2.0, 'a', 1e3}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0470() string {
	a := []any{7 / 2, "s", N(2)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0471() string {
	sl := []int{1, 2, 3}
	c := make(chan []int)
	go func() {
		c <- sl[:1]
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0472() string {
	f := func() any { return 'a' + 1 }
	g := func() rune { return 'a' * 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0473() string {
	x8 := byte(8)
	var i any = x8
	s := fmt.Sprint(i == cs, i != struct{}{}, int64(5) == i)
	return s
}

func u0474() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1+c8, cs+"!", Sec+1, !cb
	p.FF32 = -cf
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0475() string {
	x8 := byte(8)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, cst+"x", (5), "s"
	p.FF32 = -cf
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0476() string {
	a := [3]string{"a" + "b" + "c", ("lit"), cs + "?"}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0477() string {
	c := make(chan B, 3)
	c <- ci > 3
	c <- true
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0478() string {
	f := func() any { return 1 << 31 }
	g := func() uint32 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0479() string {
	var v Dur = 5
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == Sec)
	return s
}

func u0480() string {
	f := func() (rune, byte) { return cr, 7.5 - 0.5 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0481() string {
	f := func() (r Dur) {
		r = 1 << 3
		return
	}
	s := sh(f())
	return s
}

func u0482() string {
	x32 := float32(0.5)
	f := func() (a float32, b float32, err error) {
		return 'a' + 1, x32, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0483() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0484() string {
	xf := 2.25
	f := func(k bool) float64 {
		if k {
			return (2.5)
		}
		return xf
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0485() string {
	var v byte = (7)
	var i any = 1 + 2i
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == c8+1)
	return s
}

func u0486() string {
	f := func(v int32, w ...B) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci + 1)
	return s
}

func u0487() string {
	m := map[string][]rune{"k": {'r', cr}}
	a := [2][2]int8{{ci + 1, -2}, {1: -(ci)}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0488() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0489() string {
	a := [3]uint8{'a' + 1, 9, ci + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0490() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == N(1), st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0491() string {
	c := make(chan int, 2)
	var out chan<- int = c
	out <- ci + 1
	go func() { out <- 'a' + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0492() string {
	rs := []P2{{^0 & 0x7f, "a" + cs, 2 * Sec, c8, cf * 2}, {A: 'a' + ci, X: c8 + 1}, {S: cs, D: ci + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0493() string {
	var i any = true
	s := fmt.Sprint(i == 7/2.0, i != ci+1, cb && true == i)
	return s
}

func u0494() string {
	c := make(chan float64, 2)
	var out chan<- float64 = c
	out <- cf * 2
	go func() { out <- cf * 2 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0495() string {
	xs := Str("xs")
	var i any = cr + 1
	s := fmt.Sprint(i == xs, i != 2.5, -(1) == i)
	return s
}

func u0496() string {
	c := make(chan any, 2)
	var out chan<- any = c
	out <- Sec
	go func() { out <- 1 + 2i }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0497() string {
	xn := N(4)
	var st fmt.Stringer = N(1)
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0498() string {
	mp := map[string]int{"k": 1}
	r := Rec{Fstr: cs, FM: mp, FF32: 1, F8: 'z' - 1}
	s := sh(r.Fstr) + " " + sh(r.FM) + " " + sh(r.FF32) + " " + sh(r.F8)
	return s
}

func u0499() string {
	x8 := byte(8)
	var v uint8
	v = ci
	w := []uint8{v, x8}
	w = append(w, (9), 1<<3)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0500() string {
	xstr := "xstr"
	var v string = xstr
	var i any = len(cs)
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cs+"?")
	return s
}

func u0501() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0502() string {
	f := func() Str { return cs + "!" }
	s := sh(f())
	return s
}

func u0503() string {
	xs := Str("xs")
	rs := []P2{{c8, xs, ci * 1000, 2i, ci / 5}, {A: -(-1), X: c8}, {S: cst + "x", D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0504() string {
	xi := 11
	r := P2{byte(xi), cs + "!", ci * 1000, P{1, 2}, ci + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0505() string {
	rs := []P2{{c8, "a" + ("b" + "c"), ci + 1, 1.0, 1 / 2.0}, {A: 7.0, X: -(1)}, {S: ("lit"), D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0506() string {
	m := map[int8]uint64{'a' + 1: ci}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0507() string {
	xs := Str("xs")
	var i any = len(cs)
	s := fmt.Sprint(i == xs, i != 2.5*2, 'a'+1.0 == i)
	return s
}

func u0508() string {
	a := []int32{cr + 1, 1 << 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0509() string {
	var i any = uint64(cr * 2)
	s := fmt.Sprint(i == ci, i == uint64(cr*2), i != "a"+"b")
	return s
}

func u0510() string {
	f := func() (uint32, uint8) { return 'a' + 1, 1 << 3 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0511() string {
	xstr := "xstr"
	f := func() string { return xstr }
	s := sh(f())
	return s
}

func u0512() string {
	xd := Dur(3)
	f := func() (int64, Dur) { return 2.0, xd }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0513() string {
	xstr := "xstr"
	f := func() any { return string(rune(65)) }
	g := func() string { return xstr }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0514() string {
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 1 << 40:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0515() string {
	var v int32 = ci
	var i any = "a" + cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'q')
	return s
}

func u0516() string {
	c := make(chan complex64)
	go func() {
		c <- 'a' + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0517() string {
	xn := N(4)
	var st fmt.Stringer = N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0518() string {
	c := make(chan uint8, 3)
	c <- ci
	c <- c8
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0520() string {
	xe := errors.New("xe")
	f := func() (a any, b int, err error) {
		return Sec * 2, ci + 1, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0521() string {
	m := map[string][]B{"k": {false, true}}
	a := [2][2]int16{{-300, ci + 1}, {1: 'a' + 1}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0522() string {
	f := func() (r int8) {
		r = ci
		return
	}
	s := sh(f())
	return s
}

func u0523() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<ci>>10, "a"+("b"+"c"), 2*Sec+ci, 'a'+1
	p.FF32 = 1
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0524() string {
	f := func() any { return ('a' + 1) }
	g := func() byte { return 7 / 2 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0525() string {
	var i any = N(2)
	s := "other"
	switch i {
	case 1 << 15:
		s = "first"
	case uint16(1 << 15):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0526() string {
	f := func() any { return 'a' + 1.5 }
	g := func() float64 { return 'a' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0527() string {
	r := Rec{FS: "x" + cst, FA: Sec}
	s := sh(r.FS) + " " + sh(r.FA)
	return s
}

func u0528() string {
	a := [3]int8{1, ci, ci}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0529() string {
	var v int64 = 2.0
	var i any = 2.5 * 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cf*2)
	return s
}

func u0530() string {
	f := func() Str { return cs + cs }
	s := sh(f())
	return s
}

func u0531() string {
	var i any = uint64(1 << 63)
	s := fmt.Sprint(i == ci, i == uint64(1<<63+1), i != (7))
	return s
}

func u0532() string {
	f := func(v Dur, w ...uint16) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f((5), 1<<15)
	return s
}

func u0533() string {
	var i any = cf
	s := "other"
	switch i {
	case ci + 1:
		s = "first"
	case int8('a' + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0534() string {
	var v int = 1 << 3
	var i any = Str("s")
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -1)
	return s
}

func u0535() string {
	var v uint64 = cr * 2
	s := fmt.Sprint(v == 1<<63+1, v != 'a'+1, v < 1<<63+1, 3 >= v)
	return s
}

func u0536() string {
	r := &Rec{F64: 4.0 / 2, FD: Sec, FS: ("a" + "b")}
	s := sh(r.F64) + " " + sh(r.FD) + " " + sh(r.FS)
	return s
}

func u0537() string {
	var i any = string("a" + "b")
	s := fmt.Sprint(i == "a"+"b", i == string(cs), i != int64(5))
	return s
}

func u0538() string {
	f := func() byte { return c8 }
	s := sh(f())
	return s
}

func u0539() string {
	f := func() int64 { return cf * 2 }
	s := sh(f())
	return s
}

func u0540() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0541() string {
	n := 5
	pn := &n
	f := func(k bool) *int {
		if k {
			return pn
		}
		return nil
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0542() string {
	var v int32
	v = 1 << 3
	w := []int32{v, cr + 1}
	w = append(w, 1<<3, 'a'+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0543() string {
	xr := 'x'
	var v int32
	v = 'a' + 1
	w := []int32{v, xr}
	w = append(w, xr, 3)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0544() string {
	r := Rec{FR: cr + 1, FF32: (0.5), FSt: N(1), FE: errors.New("e")}
	s := sh(r.FR) + " " + sh(r.FF32) + " " + sh(r.FSt) + " " + sh(r.FE)
	return s
}

func u0545() string {
	xi := 11
	a := [...]func() int{2: func() int { return xi }, func() int { return 3 }, 0: func() int { return xi }}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0546() string {
	a := [...]string{2: string(rune(65)), cs, 0: cs + "?"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0547() string {
	xc := complex64(1 + 1i)
	f := func() complex64 { return xc }
	s := sh(f())
	return s
}

func u0548() string {
	r := P2{1 + c8, cst + "x", 2 * Sec, Sec, ci / 5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0549() string {
	f := func() (any, int) { return (7), 5 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0550() string {
	m := map[string][]Str{"k": {cst, "a" + "b" + "c"}}
	a := [2][2]int32{{'q', ci + 1}, {1: 3}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0551() string {
	f := func(v complex64, w ...float32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(2i)
	return s
}

func u0552() string {
	x8 := byte(8)
	r := P2{c8, `raw` + "b", Sec, x8, 'a' + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0553() string {
	f := func() (Str, Dur) { return "a" + ("b" + "c"), Sec }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0554() string {
	f := func(v map[string]int, w ...string) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(map[string]int{"a": 1}, cs+"?", "a"+"b", cs+"?")
	return s
}

func u0555() string {
	a := [...]complex64{2: 1, 'a' + 1, 0: 2i}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0556() string {
	sl := []int{1, 2, 3}
	c := make(chan []int, 2)
	var out chan<- []int = c
	out <- sl[:1]
	go func() { out <- []int{1, 2} }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0557() string {
	var i any = rune(cr)
	s := fmt.Sprint(i == 'r', i == rune(cr), i != "a"+cs)
	return s
}

func u0558() string {
	xf := 2.25
	c := make(chan float64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xf:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0559() string {
	f := func() (a int32, b uint16, err error) {
		return cr + 1, 'z', errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0560() string {
	var i any = string(("lit"))
	s := fmt.Sprint(i == "a"+"b"+"c", i == string("a"+cs), i != cb)
	return s
}

func u0561() string {
	xstr := "xstr"
	m := map[string]string{"a": "a" + cs, "b": xstr}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0562() string {
	c := make(chan uint8, 2)
	var out chan<- uint8 = c
	out <- 9
	go func() { out <- (9) }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0563() string {
	x8 := byte(8)
	var i any = !cb
	s := fmt.Sprint(i == x8, i != ci+cf, 1+2i == i)
	return s
}

func u0564() string {
	var i any = cr + 1
	s := fmt.Sprint(i == (7), i != 'a'+1, Str("s") == i)
	return s
}

func u0565() string {
	a := [3]uint32{'a' + 1, ci, 1<<31 + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0566() string {
	xr := 'x'
	var v int32 = cr + 1
	s := fmt.Sprint(v == xr, v != cr+1, v < cr+1, 'q' >= v)
	return s
}

func u0567() string {
	xr := 'x'
	var i any = Str("s")
	s := "other"
	switch i {
	case 'a' * 1:
		s = "first"
	case rune(xr):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0568() string {
	var v any = -(1)
	var i any = 1 < 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 7/2.0)
	return s
}

func u0569() string {
	f := func(v uint64, w ...uint8) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci + 1)
	return s
}

func u0570() string {
	a := []int32{ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0571() string {
	c := make(chan uint64, 2)
	var out chan<- uint64 = c
	out <- 1 << 63
	go func() { out <- cr * 2 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0572() string {
	rs := []P2{{cr, "x" + cst, ci + 1, 2.5 * 2, ci / 5}, {A: 0x7f, X: cst + "x"}, {S: "", D: 1 << 3}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0573() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ^0&0x7f, "a"+"b", -Sec, 7/2.0
	p.FF32 = -cf
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0574() string {
	sl := []int{1, 2, 3}
	r := Rec{FA: 1 << 3, FS: cs + "!", FI: ci + 1, FU16: ci, FSl: sl}
	s := sh(r.FA) + " " + sh(r.FS) + " " + sh(r.FI) + " " + sh(r.FU16) + " " + sh(r.FSl)
	return s
}

func u0575() string {
	f := func(k bool) byte {
		if k {
			return 1 << ci >> 10
		}
		return ci * 2
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0576() string {
	m := map[int32]rune{cr + 1: 'a' + ci}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0577() string {
	x8 := byte(8)
	var i any = x8
	s := fmt.Sprint(i == cb, i != cs, 1+2i == i)
	return s
}

func u0578() string {
	f := func() (float32, any) { return 1 << 3, nil }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0579() string {
	r := &Rec{Fstr: "a" + cs, FF: cf * 2}
	s := sh(r.Fstr) + " " + sh(r.FF)
	return s
}

func u0580() string {
	xe := errors.New("xe")
	f := func() (a B, b int32, err error) {
		return ci > 3, 3, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0581() string {
	r := P2{1 << 3, "", -Sec, cb && true, 0.5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0582() string {
	xstr := "xstr"
	f := func(k bool) string {
		if k {
			return xstr
		}
		return string(rune(65))
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0583() string {
	f := func() any { return ("a" + "b") }
	g := func() Str { return "x" + cst }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0584() string {
	f := func() B { return 1 < 2 || cb }
	s := sh(f())
	return s
}

func u0585() string {
	xi := 11
	c := make(chan func() int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- func() int { return xi }:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0586() string {
	f := func() float32 { return 'a' + 1 }
	s := sh(f())
	return s
}

func u0587() string {
	c := make(chan float32)
	go func() {
		c <- -cf
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0588() string {
	m := map[Str]float32{cs: -cf}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0589() string {
	a := []uint32{cr * 2, ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0590() string {
	n := 5
	pn := &n
	a := []any{nil, cst + "x", pn, cr + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0591() string {
	c := make(chan int16)
	go func() {
		c <- 1 << 9
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0592() string {
	c := make(chan uint64, 3)
	c <- 1<<63 + 1
	c <- cr * 2
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0593() string {
	xe := errors.New("xe")
	f := func() (a B, b uint64, err error) {
		return !cb, ci, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0594() string {
	f := func() any { return 'r' }
	s := sh(f())
	return s
}

func u0595() string {
	c := make(chan rune, 2)
	var out chan<- rune = c
	out <- cr
	go func() { out <- 'r' }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0596() string {
	var v float64 = ci + cf
	var i any = "a" + "b"
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci+1)
	return s
}

func u0597() string {
	f := func() (string, Str) { return ("lit"), `raw` + "b" }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0598() string {
	xe := errors.New("xe")
	c := make(chan error, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xe:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0599() string {
	xb := B(true)
	r := &Rec{FD: ci, FB: xb, F64: -(ci)}
	s := sh(r.FD) + " " + sh(r.FB) + " " + sh(r.F64)
	return s
}

func u0600() string {
	c := make(chan int32)
	go func() {
		c <- cr + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0601() string {
	xr := 'x'
	var v rune
	v = -(-65)
	w := []rune{v, 'a' + ci}
	w = append(w, xr, 65)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0602() string {
	r := P2{-(-1), ("lit"), Sec + 1, 7 / 2.0, (0.5)}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0603() string {
	a := []float64{ci + cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0604() string {
	m := map[string]rune{"a": -(-65), "b": cr}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0605() string {
	a := []rune{-(-65), ('r'), cr, cr + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0606() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1+c8, ("lit"), ci*1000, "s"
	p.FF32 = cf * 2
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0607() string {
	f := func(v string, w ...int64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(("lit"), 2.0, cr*2, 5)
	return s
}

func u0608() string {
	c := make(chan int32, 3)
	c <- 'a' + 1
	c <- 3
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0609() string {
	rs := []P2{{ci, "x" + cst, Sec, cb, cf}, {A: 'a' + 'b' - 'a', X: "a" + cs}, {S: cs + "!", D: -Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0610() string {
	xi := 11
	f := func() (a uint16, b byte, err error) {
		return 1<<15 + 1, byte(xi), errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0611() string {
	x8 := byte(8)
	r := Rec{F8: x8, FE: errors.New("e"), FS: cst}
	s := sh(r.F8) + " " + sh(r.FE) + " " + sh(r.FS)
	return s
}

func u0612() string {
	mp := map[string]int{"k": 1}
	r := Rec{FSt: nil, FP: nil, FM: mp, F8: ci}
	s := sh(r.FSt) + " " + sh(r.FP) + " " + sh(r.FM) + " " + sh(r.F8)
	return s
}

func u0613() string {
	c := make(chan uint8)
	go func() {
		c <- 'a' + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0614() string {
	sl := []int{1, 2, 3}
	a := [3][]int{[]int{1, 2}, sl[:1], sl[:1]}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0616() string {
	f := func() *int { return nil }
	s := sh(f())
	return s
}

func u0617() string {
	xstr := "xstr"
	var v string
	v = string(rune(65))
	w := []string{v, ("lit")}
	w = append(w, "a"+cs, xstr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0618() string {
	c := make(chan string, 3)
	c <- cs + "?"
	c <- string(rune(65))
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0619() string {
	c := make(chan uint64, 2)
	var out chan<- uint64 = c
	out <- cr * 2
	go func() { out <- 1 << 63 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0620() string {
	r := Rec{FD: Sec + 1}
	s := sh(r.FD)
	return s
}

func u0621() string {
	c := make(chan Str, 2)
	var out chan<- Str = c
	out <- cst + "x"
	go func() { out <- "a" + ("b" + "c") }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0622() string {
	c := make(chan int16, 3)
	c <- -300
	c <- 1 << 9
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0623() string {
	f := func(k bool) Str {
		if k {
			return "a" + "b" + "c"
		}
		return `raw` + "b"
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0624() string {
	xb := B(true)
	mp := map[string]int{"k": 1}
	m := map[string][]map[string]int{"k": {mp, nil}}
	a := [2][2]any{{ci + 1, xb}, {1: -(1)}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0625() string {
	var i any = c8
	s := fmt.Sprint(i == 7, i != Sec, nil == i)
	return s
}

func u0626() string {
	xf := 2.25
	f := func(v float64, w ...int64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(xf, 5)
	return s
}

func u0627() string {
	sl := []int{1, 2, 3}
	m := map[uint16][]int{ci + 1: sl[:1]}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0628() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0629() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+ci, `raw`, ci, 1<<3+0.5
	p.FF32 = cf * 2
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0631() string {
	c := make(chan uint64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a' + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0632() string {
	xi := 11
	var v int
	v = ci
	w := []int{v, -1}
	w = append(w, xi, ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0633() string {
	f := func() (a float64, b uint32, err error) {
		return 1, ci, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0634() string {
	f := func(k bool) int8 {
		if k {
			return -2
		}
		return 'a'
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0635() string {
	x32 := float32(0.5)
	m := map[Dur]float64{Sec: float64(x32)}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0636() string {
	r := Rec{F64: cf * 2, FM: nil}
	s := sh(r.F64) + " " + sh(r.FM)
	return s
}

func u0637() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0638() string {
	rs := []P2{{'a' + ci, "a" + "b", 2*Sec + ci, c8, 1 / 2.0}, {A: 7 / 2, X: !cb}, {S: `raw` + "b", D: ci * 1000}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0639() string {
	x8 := byte(8)
	var i any = uint8('a' + 1)
	s := fmt.Sprint(i == 1<<3, i == uint8(x8), i != 7)
	return s
}

func u0640() string {
	r := Rec{FF32: -cf, FC: ci + 2i}
	s := sh(r.FF32) + " " + sh(r.FC)
	return s
}

func u0641() string {
	rs := []P2{{'a' | 1, `raw` + "b", -Sec, "a" + "b", 1 << 3}, {A: 7.5 - 0.5, X: c8}, {S: "a" + cs, D: (5)}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0642() string {
	var i any = nil
	s := fmt.Sprint(i == nil, i != 'a'+1, 1<<3+0.5 == i)
	return s
}

func u0643() string {
	m := map[string][]Dur{"k": {2*Sec + ci, ci + 1}}
	a := [2][2]int8{{1 << 3, 'a' + 1}, {1: ci}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0644() string {
	c := make(chan uint64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0645() string {
	var i any = 'r'
	s := fmt.Sprint(i == !cb, i != len(cs), cf == i)
	return s
}

func u0646() string {
	c := make(chan Str)
	go func() {
		c <- cs
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0647() string {
	c := make(chan uint32, 2)
	var out chan<- uint32 = c
	out <- ci + 1
	go func() { out <- 1<<31 + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0649() string {
	var i any = cst + "x"
	s := fmt.Sprint(i == cs, i != Sec, (7) == i)
	return s
}

func u0650() string {
	m := map[string]uint16{"a": 1 << 15, "b": 'a' + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0651() string {
	xs := Str("xs")
	m := map[string][]uint32{"k": {ci, 3}}
	a := [2][2]Str{{cs + "!", xs}, {1: "a" + "b" + "c"}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0652() string {
	xi := 11
	xb := B(true)
	var v B
	v = B(xi > 3)
	w := []B{v, xb}
	w = append(w, !cb, 1 < 2 || cb)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0655() string {
	f := func() uint8 { return 'b' }
	s := sh(f())
	return s
}

func u0656() string {
	xb := B(true)
	var i any = c8
	s := fmt.Sprint(i == xb, i != 'a'+1.0, 'a'+1 == i)
	return s
}

func u0658() string {
	r := P2{7.5 - 0.5, "x" + cst, Sec, 2.5, cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0659() string {
	m := map[string]uint64{"a": 3, "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0660() string {
	f := func() (r string) {
		r = "a" + cs
		return
	}
	s := sh(f())
	return s
}

func u0661() string {
	xr := 'x'
	a := []int32{xr, 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0662() string {
	m := map[string]uint16{"a": 9, "b": 'a' + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0663() string {
	a := [...]B{2: 1 < 2 || cb, cb && true, 0: 1 < 2}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0664() string {
	var v uint32
	v = 'a' + 1
	w := []uint32{v, 1 << 31}
	w = append(w, 'a'+1, 3)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0665() string {
	var i any = []int{1}
	s := fmt.Sprint(i == cst+"x", i != cb, cr+1 == i)
	return s
}

func u0666() string {
	x8 := byte(8)
	xs := Str("xs")
	rs := []P2{{7.5 - 0.5, "lit", ci + 1, xs, ci / 5}, {A: x8, X: "a" + "b"}, {S: "a" + cs, D: ci + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0667() string {
	f := func() (map[string]int, uint8) { return nil, (9) }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0668() string {
	f := func() any { return 4.0 / 2 }
	g := func() int64 { return 'r' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0669() string {
	c := make(chan float32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a' + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0670() string {
	xd := Dur(3)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7.0, cs, xd, len(cs)
	p.FF32 = -cf
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0671() string {
	sl := []int{1, 2, 3}
	m := map[string][]int{"a": nil, "b": sl}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0672() string {
	var i any = any(1 << 3)
	s := fmt.Sprint(i == cst, i == any(7), i != ci+cf)
	return s
}

func u0673() string {
	x8 := byte(8)
	n := 5
	pn := &n
	var i any = cr + 1
	s := fmt.Sprint(i == x8, i != 2i, pn == i)
	return s
}

func u0674() string {
	f := func() (a Dur, b any, err error) {
		return 2*Sec + ci, cf, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0675() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = cr+1, "a"+"b"+"c", ci, c8
	p.FF32 = (0.5)
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0676() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ci*2, "a"+"b", 'a'+1, 2.5
	p.FF32 = cf * 2
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0677() string {
	f := func() (a int32, b uint16, err error) {
		return ci + 1, 1 << 15, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0678() string {
	f := func() byte { return -(-1) }
	s := sh(f())
	return s
}

func u0679() string {
	r := P2{1 + c8, cs, (5), 2.5, ci / 5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0680() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = cr+1, "lit", ci*1000, 'a'+1.0
	p.FF32 = (0.5)
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0681() string {
	f := func() (a float32, b int16, err error) {
		return ci, 1 << 9, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0682() string {
	m := map[string]Str{"a": "a" + ("b" + "c"), "b": Str("c")}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0683() string {
	f := func(v uint16, w ...string) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(1<<15+1, string(rune(65)), "lit", cs+"?")
	return s
}

func u0684() string {
	var v uint64
	v = 3
	w := []uint64{v, 'a' + 1}
	w = append(w, ci+1, ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0685() string {
	xstr := "xstr"
	f := func(v float32, w ...int) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f((0.5), len(xstr))
	return s
}

func u0686() string {
	x32 := float32(0.5)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8+1, `raw`+"b", 2*Sec, nil
	p.FF32 = x32
	p.FU16 += cr * 2
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0687() string {
	xi := 11
	r := &Rec{FSt: N(1), FFn: func() int { return xi }, FM: map[string]int{"a": 1}, FF: 1}
	s := sh(r.FSt) + " " + sh(r.FFn) + " " + sh(r.FM) + " " + sh(r.FF)
	return s
}

func u0688() string {
	m := map[string]int32{"a": 3, "b": 'q'}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0689() string {
	m := map[string]int64{"a": cf * 2, "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0690() string {
	a := []uint64{1<<63 + 1, ci + 1, ci, 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0691() string {
	m := map[Dur]int16{(5): 'a' + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0692() string {
	var i any = int64(5)
	s := fmt.Sprint(i == Sec*2, i != ci+cf, 'r' == i)
	return s
}

func u0693() string {
	x32 := float32(0.5)
	a := [3]float32{x32, x32, 1 << 3}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0694() string {
	c := make(chan B, 3)
	c <- !cb
	c <- !true
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0695() string {
	sl := []int{1, 2, 3}
	c := make(chan []int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- sl:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0696() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ci, "a"+cs, Sec, "a"+cs
	p.FF32 = ci + 1
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0697() string {
	f := func() Dur { return 5 }
	s := sh(f())
	return s
}

func u0698() string {
	c := make(chan uint32, 2)
	var out chan<- uint32 = c
	out <- cr * 2
	go func() { out <- 1<<31 + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0699() string {
	r := Rec{FP: nil, FF: 'a', FU16: cr * 2, FM: nil}
	s := sh(r.FP) + " " + sh(r.FF) + " " + sh(r.FU16) + " " + sh(r.FM)
	return s
}

func u0700() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0701() string {
	xp := P{3, 4}
	var v int8 = 1 << 3
	var i any = xp
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci)
	return s
}

func u0702() string {
	var v uint64 = cr * 2
	s := fmt.Sprint(v == ci, v != 1<<63+1, v < ci, 1<<63 >= v)
	return s
}

func u0703() string {
	r := Rec{FC: 1, FB: !cb, FF32: cf * 2}
	s := sh(r.FC) + " " + sh(r.FB) + " " + sh(r.FF32)
	return s
}

func u0704() string {
	r := Rec{FF32: 0.5, FR: cr + 1}
	s := sh(r.FF32) + " " + sh(r.FR)
	return s
}

func u0705() string {
	xs := Str("xs")
	xp := P{3, 4}
	rs := []P2{{7, xs, -Sec, 2i, ci / 5}, {A: -(-1), X: xp}, {S: cs, D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0706() string {
	sl := []int{1, 2, 3}
	f := func(v []int, w ...float32) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(sl, cf*2, cf*2, cf*2)
	return s
}

func u0707() string {
	x64 := int64(64)
	var i any = cs
	s := "other"
	switch i {
	case x64:
		s = "first"
	case int64('r'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0708() string {
	f := func() any { return ci }
	g := func() Dur { return (5) }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0709() string {
	var i any = int8(-(ci))
	s := fmt.Sprint(i == ci, i == int8(ci), i != 2.5*2)
	return s
}

func u0710() string {
	m := map[string][]int16{"k": {ci, ci + 1}}
	a := [2][2]Str{{cs + "!", `raw` + "b"}, {1: cs}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0711() string {
	m := map[rune]uint32{'a' * 1: cr * 2}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0712() string {
	xb := B(true)
	sl := []int{1, 2, 3}
	r := Rec{FSl: sl, FU16: 9, FB: xb, FD: -Sec, FS: Str("c")}
	s := sh(r.FSl) + " " + sh(r.FU16) + " " + sh(r.FB) + " " + sh(r.FD) + " " + sh(r.FS)
	return s
}

func u0713() string {
	xs := Str("xs")
	r := P2{1 << ci >> 10, ("lit"), 2*Sec + ci, xs, cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0714() string {
	c := make(chan string, 3)
	c <- "lit"
	c <- string(rune(65))
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0715() string {
	var v rune = 'a' + ci
	var i any = 7 / 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr)
	return s
}

func u0716() string {
	f := func(k bool) any {
		if k {
			return nil
		}
		return int64(5)
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0717() string {
	f := func() (uint64, uint16) { return 'a' + 1, 9 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0718() string {
	f := func() uint8 { return ci + 1 }
	s := sh(f())
	return s
}

func u0719() string {
	f := func() (r uint32) {
		r = cr * 2
		return
	}
	s := sh(f())
	return s
}

func u0720() string {
	x8 := byte(8)
	a := [3]uint8{'b', (9), x8}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0721() string {
	x32 := float32(0.5)
	var v float64 = float64(x32)
	var i any = 7 / 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci/5)
	return s
}

func u0722() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7.0, cs+cs, ci+1, 7
	p.FF32 = ci / 5
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0723() string {
	var i any = uint64(cr * 2)
	s := fmt.Sprint(i == 'a'+1, i == uint64(ci+1), i != 1<<3+0.5)
	return s
}

func u0724() string {
	a := [3]rune{'a' * 1, 'a' + 1, 'a' * 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0725() string {
	f := func() any { return cr * 2 }
	g := func() uint32 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0726() string {
	n := 5
	pn := &n
	f := func() (int8, any) { return -(ci), pn }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0727() string {
	xf := 2.25
	var i any = float64(xf)
	s := fmt.Sprint(i == 1/2.0, i == float64(ci/5), i != 1.0)
	return s
}

func u0728() string {
	c := make(chan complex64, 3)
	c <- 'a' + 1
	c <- 1 + 2i
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0729() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ci, "a"+"b"+"c", 1<<3, ci+cf
	p.FF32 = ci + 1
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0731() string {
	m := map[string]int{"a": 'r', "b": ci}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0732() string {
	rs := []P2{{'a', "a" + cs, 2 * Sec, 7 / 2.0, 0.5}, {A: ci, X: P{1, 2}}, {S: "lit", D: 2 * Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0733() string {
	f := func() (r uint32) {
		r = 'a' + 1
		return
	}
	s := sh(f())
	return s
}

func u0734() string {
	n := 5
	pn := &n
	r := Rec{FP: pn, FSt: nil, FR: 65, FD: 5, FU16: cr * 2}
	s := sh(r.FP) + " " + sh(r.FSt) + " " + sh(r.FR) + " " + sh(r.FD) + " " + sh(r.FU16)
	return s
}

func u0735() string {
	c := make(chan error)
	go func() {
		c <- errors.New("e")
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0736() string {
	xstr := "xstr"
	mp := map[string]int{"k": 1}
	r := Rec{FI: len(xstr), F8: ci + 1, FM: mp}
	s := sh(r.FI) + " " + sh(r.F8) + " " + sh(r.FM)
	return s
}

func u0737() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = (7), Str("c"), 5, !cb
	p.FF32 = ci / 5
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0738() string {
	f := func() (r int16) {
		r = 'q'
		return
	}
	s := sh(f())
	return s
}

func u0739() string {
	r := P2{-(-1), cst, Sec + 1, 2.5, cf * 2}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0740() string {
	a := []rune{('r'), cr, ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0741() string {
	m := map[int32]rune{3: 65}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0742() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<ci>>10, "a"+"b"+"c", 1<<3, 2i
	p.FF32 = cf * 2
	p.FU16 += cr * 2
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0743() string {
	xd := Dur(3)
	var v Dur = ci * 1000
	s := fmt.Sprint(v == xd, v != 2*Sec, v < (5), xd >= v)
	return s
}

func u0744() string {
	fn := func() int { return 9 }
	a := [3]func() int{fn, fn, fn}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0745() string {
	xc := complex64(1 + 1i)
	c := make(chan complex64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xc:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0746() string {
	xd := Dur(3)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7.5-0.5, cst+"x", xd, -(1)
	p.FF32 = -cf
	p.FU16 += 1 << 15
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0747() string {
	m := map[int32]int32{'a' + 1: ci + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0748() string {
	f := func() any { return "a" + "b" + "c" }
	g := func() string { return ("lit") }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0749() string {
	rs := []P2{{'a' + 1, "a" + "b" + "c", 2 * Sec, -(1), ci / 5}, {A: ci % 5, X: Sec * 2}, {S: "a" + cs, D: Sec + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0750() string {
	m := map[Dur]uint16{-Sec: 'z'}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0751() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7.0, cs, 2*Sec+ci, 7/2
	p.FF32 = ci
	p.FU16 += 1 << 15
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0752() string {
	f := func() (float64, int) { return cf, cr - 'a' }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0753() string {
	x8 := byte(8)
	a := [...]uint8{2: x8, (9), 0: ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0754() string {
	a := []int8{ci, 'a', 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0755() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a', "a"+("b"+"c"), 'a'+1, 'r'
	p.FF32 = ci / 5
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0756() string {
	n := 5
	pn := &n
	m := map[string][]*int{"k": {&n, pn}}
	a := [2][2]byte{{'a', ^0 & 0x7f}, {1: 7}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0757() string {
	c := make(chan rune)
	go func() {
		c <- 'r'
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0758() string {
	r := P2{1 + c8, cs + cs, 2*Sec + ci, struct{}{}, 1 / 2.0}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0759() string {
	x8 := byte(8)
	xi := 11
	rs := []P2{{x8, cs + "!", ci * 1000, 'r', 0.5}, {A: byte(xi), X: 7 / 2.0}, {S: `raw`, D: 5}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0760() string {
	a := [3]float64{ci / 5, 'a', ci}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0761() string {
	m := map[string]any{"a": 7 / 2.0, "b": 1 + 2i}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0762() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0763() string {
	r := P2{c8, "a" + ("b" + "c"), 'a' + 1, int64(5), -cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0764() string {
	var v int8 = ci
	var i any = []int{1}
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -(ci))
	return s
}

func u0765() string {
	xf := 2.25
	c := make(chan float64, 2)
	var out chan<- float64 = c
	out <- 1
	go func() { out <- xf }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0766() string {
	x8 := byte(8)
	var v uint64 = 3
	var i any = x8
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr*2)
	return s
}

func u0767() string {
	xi := 11
	f := func() (a func() int, b float64, err error) {
		return func() int { return xi }, ci / 5, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0768() string {
	f := func(k bool) B {
		if k {
			return ci > 3
		}
		return !cb
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0769() string {
	f := func(k bool) float64 {
		if k {
			return 'a' + 1.5
		}
		return 2.5
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0770() string {
	xi := 11
	m := map[string][]B{"k": {cs == "cs", B(xi > 3)}}
	a := [2][2]uint16{{ci + 1, 1 << 15}, {1: cr * 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0771() string {
	r := P2{'a', cst + "x", 2*Sec + ci, P{1, 2}, 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0772() string {
	r := P2{1 << ci >> 10, cs + cs, ci * 1000, ci + 1, 1 / 2.0}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0773() string {
	c := make(chan int16, 2)
	var out chan<- int16 = c
	out <- -300
	go func() { out <- 'a' + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0774() string {
	x8 := byte(8)
	var i any = -(1)
	s := fmt.Sprint(i == x8, i != 1<<3+0.5, 2.5 == i)
	return s
}

func u0775() string {
	f := func(v float32, w ...uint64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(1/2.0, ci+1, ci, cr*2)
	return s
}

func u0776() string {
	xs := Str("xs")
	var i any = xs
	s := "other"
	switch i {
	case ci + 1:
		s = "first"
	case int(5):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0777() string {
	xs := Str("xs")
	xp := P{3, 4}
	var i any = 7 / 2.0
	s := fmt.Sprint(i == xs, i != 7/2, xp == i)
	return s
}

func u0778() string {
	f := func() int64 { return 1<<40 + 1 }
	s := sh(f())
	return s
}

func u0779() string {
	m := map[int64]int64{'a' + 1: -(ci)}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0780() string {
	var i any = int8(ci)
	s := fmt.Sprint(i == ci+1, i == int8('a'+1), i != Str("s"))
	return s
}

func u0781() string {
	var v int
	v = 5
	w := []int{v, 1 << 3}
	w = append(w, 'a'+1, 5)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0782() string {
	x32 := float32(0.5)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ci*2, ("lit"), ci*1000, struct{}{}
	p.FF32 = x32
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0783() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8, "", Sec+1, true
	p.FF32 = ci
	p.FU16 += cr * 2
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0784() string {
	c := make(chan byte, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 7.5 - 0.5:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0785() string {
	xd := Dur(3)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7/2, "a"+cs, xd, ci
	p.FF32 = 'a' + 1
	p.FU16 += 1 << 15
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0786() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0787() string {
	x8 := byte(8)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7/2, cs+cs, ci+1, x8
	p.FF32 = 1 / 2.0
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0788() string {
	xr := 'x'
	var v int32 = xr
	var i any = ci + cf
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci+1)
	return s
}

func u0789() string {
	m := map[Str]Dur{"x" + cst: ci}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0790() string {
	n := 5
	pn := &n
	r := Rec{FP: pn, FS: "a" + "b" + "c", FC: 1 + 2i}
	s := sh(r.FP) + " " + sh(r.FS) + " " + sh(r.FC)
	return s
}

func u0791() string {
	f := func() (r int64) {
		r = cf * 2
		return
	}
	s := sh(f())
	return s
}

func u0792() string {
	r := P2{cf * 2, "", -Sec, "s", cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0793() string {
	x8 := byte(8)
	n := 5
	pn := &n
	rs := []P2{{c8 + 1, `raw`, ci + 1, pn, 1 / 2.0}, {A: x8, X: cs}, {S: ("a" + "b"), D: 2 * Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0794() string {
	c := make(chan int32)
	go func() {
		c <- ci + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0795() string {
	x32 := float32(0.5)
	r := &Rec{FF32: x32, FR: 1 << 3, F64: 'r', FU16: ci}
	s := sh(r.FF32) + " " + sh(r.FR) + " " + sh(r.F64) + " " + sh(r.FU16)
	return s
}

func u0796() string {
	xstr := "xstr"
	m := map[any]int{!cb: len(xstr)}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0797() string {
	var i any = cf
	s := fmt.Sprint(i == cr+1, i != "a"+cs, Sec == i)
	return s
}

func u0798() string {
	m := map[string][]byte{"k": {1 + c8, 1 + c8}}
	a := [2][2]rune{{'a' + ci, cr + 1}, {1: ('r')}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0799() string {
	fn := func() int { return 9 }
	f := func(k bool) func() int {
		if k {
			return nil
		}
		return fn
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0800() string {
	c := make(chan []int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- []int{1, 2}:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0801() string {
	f := func(v int32, w ...uint64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f('a' + 1)
	return s
}

func u0802() string {
	f := func() (r uint64) {
		r = cr * 2
		return
	}
	s := sh(f())
	return s
}

func u0803() string {
	a := []byte{1 + c8, -(-1), 1 + c8}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0804() string {
	f := func() (r byte) {
		r = 7
		return
	}
	s := sh(f())
	return s
}

func u0805() string {
	c := make(chan float32, 3)
	c <- 0.5
	c <- 'a' + 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0806() string {
	c := make(chan byte)
	go func() {
		c <- ci * 2
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0807() string {
	x8 := byte(8)
	a := [3]uint8{9, x8, (9)}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0808() string {
	m := map[string]float64{"a": ci + 1, "b": 2.5}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0809() string {
	f := func() (func() int, int16) { return nil, ci + 1 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0810() string {
	a := [...]float32{2: 1 / 2.0, cf * 2, 0: 0.5}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0811() string {
	c := make(chan int32)
	go func() {
		c <- ci
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0812() string {
	n := 5
	pn := &n
	var i any = pn
	s := fmt.Sprint(i == 1<<3+0.5, i != c8+1, len(cs) == i)
	return s
}

func u0813() string {
	a := [3]Dur{ci + 1, ci, ci + 1}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0814() string {
	c := make(chan int32, 2)
	var out chan<- int32 = c
	out <- 'a' + 1
	go func() { out <- ci + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0815() string {
	f := func() (r Str) {
		r = ""
		return
	}
	s := sh(f())
	return s
}

func u0816() string {
	x32 := float32(0.5)
	r := P2{0x7f, cs, Sec + 1, 'a' + 1, x32}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0817() string {
	c := make(chan int64)
	go func() {
		c <- ci
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0818() string {
	a := [...]complex64{2: 1, 1, 0: 2i}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0819() string {
	f := func() (r float64) {
		r = cf * 2
		return
	}
	s := sh(f())
	return s
}

func u0820() string {
	a := [3]uint16{ci + 1, 9, ci}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0821() string {
	c := make(chan uint8, 3)
	c <- 'b'
	c <- 9
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0822() string {
	r := Rec{FR: cr + 1, FF32: ci, FB: (true), FFn: nil}
	s := sh(r.FR) + " " + sh(r.FF32) + " " + sh(r.FB) + " " + sh(r.FFn)
	return s
}

func u0823() string {
	xs := Str("xs")
	r := P2{'a' | 1, xs, ci * 1000, cb, ci}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0824() string {
	var v int16 = 'a' + 1
	s := fmt.Sprint(v == 3, v != 3, v < cr*2, 1<<9 >= v)
	return s
}

func u0825() string {
	c := make(chan uint16)
	go func() {
		c <- ci
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0826() string {
	f := func() any { return 1<<15 + 1 }
	g := func() uint16 { return 9 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0827() string {
	c := make(chan complex64, 2)
	var out chan<- complex64 = c
	out <- ci + 2i
	go func() { out <- 'a' + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0828() string {
	xr := 'x'
	r := &Rec{FR: xr, FA: int64(5), FS: cst + "x", FSt: N(1), FF: 1 << 3}
	s := sh(r.FR) + " " + sh(r.FA) + " " + sh(r.FS) + " " + sh(r.FSt) + " " + sh(r.FF)
	return s
}

func u0829() string {
	x32 := float32(0.5)
	f := func(v float32, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(x32, `raw`, ("a" + "b"))
	return s
}

func u0830() string {
	f := func(k bool) uint16 {
		if k {
			return 9
		}
		return ci + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0831() string {
	c := make(chan int16, 3)
	c <- 1 << 9
	c <- 3
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0832() string {
	f := func(v int64, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(-(ci), `raw`+"b", cst, cs)
	return s
}

func u0833() string {
	xp := P{3, 4}
	var i any = xp
	s := fmt.Sprint(i == (7), i != -(1), (7) == i)
	return s
}

func u0834() string {
	f := func(k bool) int8 {
		if k {
			return 'a' + 1
		}
		return 'a' + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0835() string {
	xp := P{3, 4}
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, ("lit"), 'a'+1, xp
	p.FF32 = cf * 2
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0836() string {
	xr := 'x'
	m := map[string][]int32{"k": {3, xr}}
	a := [2][2]uint64{{1 << 63, ci}, {1: 1 << 63}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0837() string {
	f := func() uint16 { return ci + 1 }
	s := sh(f())
	return s
}

func u0838() string {
	sl := []int{1, 2, 3}
	r := &Rec{FI: len(cs) + 1, FSl: sl, F64: ci}
	s := sh(r.FI) + " " + sh(r.FSl) + " " + sh(r.F64)
	return s
}

func u0839() string {
	var v float64 = (2.5)
	s := fmt.Sprint(v == 'a', v != cf*2, v < ci, 'a' >= v)
	return s
}

func u0840() string {
	f := func() rune { return ci + 1 }
	s := sh(f())
	return s
}

func u0841() string {
	f := func(k bool) complex64 {
		if k {
			return ci + 2i
		}
		return cf * 2
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0842() string {
	var v uint8
	v = 'b'
	w := []uint8{v, c8}
	w = append(w, 'b', ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0843() string {
	xe := errors.New("xe")
	a := [...]error{2: xe, xe, 0: nil}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0844() string {
	var v rune = 'a' + ci
	var i any = Sec * 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'a'+ci)
	return s
}

func u0845() string {
	n := 5
	r := Rec{FD: ci + 1, FP: &n}
	s := sh(r.FD) + " " + sh(r.FP)
	return s
}

func u0846() string {
	f := func() (int32, complex64) { return 3, ci + 2i }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0847() string {
	f := func() (r int64) {
		r = 5
		return
	}
	s := sh(f())
	return s
}

func u0848() string {
	c := make(chan float64)
	go func() {
		c <- 1<<3 + 0.5
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0849() string {
	var v Dur = 2 * Sec
	s := fmt.Sprint(v == Sec, v != 2*Sec, v < ci*1000, -Sec >= v)
	return s
}

func u0850() string {
	var i any = N(2)
	s := "other"
	switch i {
	case cst:
		s = "first"
	case any(Str("s")):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0851() string {
	f := func(k bool) int64 {
		if k {
			return 4.0 / 2
		}
		return 'r'
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0852() string {
	xstr := "xstr"
	m := map[string][]string{"k": {("lit"), xstr}}
	a := [2][2]int16{{ci + 1, 'q'}, {1: 1 << 9}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0854() string {
	f := func(k bool) Dur {
		if k {
			return ci + 1
		}
		return 2*Sec + ci
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0855() string {
	a := [...]uint64{2: 1<<63 + 1, ci + 1, 0: 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0856() string {
	f := func(k bool) uint8 {
		if k {
			return 'b'
		}
		return ci
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0857() string {
	xs := Str("xs")
	var v uint64 = cr * 2
	var i any = xs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == ci)
	return s
}

func u0858() string {
	r := Rec{F8: 7.0, FU16: ci}
	s := sh(r.F8) + " " + sh(r.FU16)
	return s
}

func u0859() string {
	f := func() any { return (9) }
	g := func() uint8 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0860() string {
	var i any = int(-1)
	s := fmt.Sprint(i == ci, i == int(ci+1), i != 7/2)
	return s
}

func u0861() string {
	var i any = cr + 1
	s := fmt.Sprint(i == 1<<3+0.5, i != cb && true, 'r' == i)
	return s
}

func u0862() string {
	m := map[string]byte{"a": 1 << 3, "b": +7}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0863() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0864() string {
	f := func() (uint64, complex64) { return 1<<63 + 1, 1 + 2i }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0865() string {
	f := func(k bool) Dur {
		if k {
			return 2*Sec + ci
		}
		return ci + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0866() string {
	f := func() any { return ci }
	g := func() int32 { return 1 << 3 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0867() string {
	xs := Str("xs")
	var i any = ci
	s := fmt.Sprint(i == 1+2i, i != xs, cb == i)
	return s
}

func u0868() string {
	var i any = 1.0
	s := "other"
	switch i {
	case 1 << 3:
		s = "first"
	case byte(ci):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0869() string {
	var i any = 2.5
	s := "other"
	switch i {
	case 'r':
		s = "first"
	case int(cr - 'a'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0870() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = +7, "lit", 2*Sec, "a"+cs
	p.FF32 = cf * 2
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0871() string {
	r := P2{7.0, `raw` + "b", 1 << 3, cf, ci / 5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0872() string {
	xstr := "xstr"
	c := make(chan int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- len(xstr):
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0873() string {
	a := [3]Str{cs, `raw` + "b", Str("c")}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0874() string {
	f := func(k bool) any {
		if k {
			return "a" + cs
		}
		return cst + "x"
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0875() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+ci, ("lit"), ci*1000, 'a'+1
	p.FF32 = (0.5)
	p.FU16 += 9
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0876() string {
	n := 5
	c := make(chan *int, 3)
	c <- &n
	c <- nil
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0877() string {
	var i any = int32(cr + 1)
	s := fmt.Sprint(i == ci, i == int32(ci), i != "a"+cs)
	return s
}

func u0878() string {
	var i any = c8 + 1
	s := fmt.Sprint(i == 'a'+1, i != 2.5*2, c8 == i)
	return s
}

func u0879() string {
	a := []uint64{'a' + 1, ci, 1 << 63, 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0880() string {
	var v byte
	v = 'z' - 1
	w := []byte{v, cr}
	w = append(w, ci%5, 1<<ci>>10)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u0881() string {
	xn := N(4)
	f := func() fmt.Stringer { return xn }
	s := sh(f())
	return s
}

func u0882() string {
	f := func() (error, complex64) { return nil, 1 + 2i }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0883() string {
	x8 := byte(8)
	m := map[string][]float32{"k": {cf, ci}}
	a := [2][2]uint8{{c8, 'a' + 1}, {1: x8}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0884() string {
	m := map[int8]any{'a': cst + "x"}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0885() string {
	rs := []P2{{'z' - 1, "a" + "b", 5, 'a' + 1.0, 1}, {A: ^0 & 0x7f, X: 2.5 * 2}, {S: ("a" + "b"), D: 5}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0886() string {
	m := map[string][]any{"k": {c8 + 1, 1 + 2i}}
	a := [2][2]Str{{cs, "lit"}, {1: cst + "x"}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0887() string {
	c := make(chan int8, 3)
	c <- 'a'
	c <- 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0888() string {
	c := make(chan int16, 3)
	c <- ci + 1
	c <- 'q'
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0889() string {
	xn := N(4)
	var st fmt.Stringer = N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0890() string {
	var v float32 = 1 / 2.0
	s := fmt.Sprint(v == (0.5), v != cf*2, v < ci+1, 'a'+1 >= v)
	return s
}

func u0891() string {
	mp := map[string]int{"k": 1}
	a := []map[string]int{nil, nil, mp, mp}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0892() string {
	x32 := float32(0.5)
	var v float64 = float64(x32)
	var i any = []int{1}
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == float64(x32))
	return s
}

func u0893() string {
	c := make(chan rune, 3)
	c <- cr + 1
	c <- 'a' + ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0894() string {
	f := func() uint8 { return (9) }
	s := sh(f())
	return s
}

func u0895() string {
	a := [...]fmt.Stringer{2: N(1), nil, 0: N(1)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0896() string {
	mp := map[string]int{"k": 1}
	m := map[string][]map[string]int{"k": {mp, nil}}
	a := [2][2]uint32{{1<<31 + 1, 1 << 31}, {1: 1<<31 + 1}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0897() string {
	xi := 11
	m := map[string]int{"a": xi, "b": 5}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0898() string {
	x8 := byte(8)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, cst, 2*Sec, "a"+"b"
	p.FF32 = -cf
	p.FU16 += cr * 2
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0899() string {
	r := P2{1 + c8, "lit", 2 * Sec, cb && true, 'a' + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0900() string {
	m := map[uint64]int32{ci: 1 << 3}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0901() string {
	a := [...]Dur{2: 2 * Sec, 1 << 3, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0902() string {
	f := func() float32 { return cf * 2 }
	s := sh(f())
	return s
}

func u0903() string {
	var st fmt.Stringer = N(1)
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0904() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- ci + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0905() string {
	f := func(k bool) uint64 {
		if k {
			return cr * 2
		}
		return 1 << 63
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0906() string {
	var i any = int32(1 << 3)
	s := fmt.Sprint(i == 3, i == int32('a'+1), i != 2.5)
	return s
}

func u0907() string {
	c := make(chan byte, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 1 << 3:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0908() string {
	r := Rec{FF32: 1, Fstr: ("lit")}
	s := sh(r.FF32) + " " + sh(r.Fstr)
	return s
}

func u0909() string {
	x8 := byte(8)
	r := P2{x8, `raw`, 2 * Sec, []int{1}, 0.5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0910() string {
	mp := map[string]int{"k": 1}
	r := Rec{FM: mp, FD: 1 << 3, FA: 'r', FF32: cf * 2}
	s := sh(r.FM) + " " + sh(r.FD) + " " + sh(r.FA) + " " + sh(r.FF32)
	return s
}

func u0911() string {
	m := map[string]string{"a": cs, "b": "a" + cs}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0912() string {
	xi := 11
	f := func() any { return 1 + c8 }
	g := func() byte { return byte(xi) }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0913() string {
	xi := 11
	m := map[string][]int32{"k": {cr + 1, 3}}
	a := [2][2]int{{5, 5}, {1: xi}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0914() string {
	xc := complex64(1 + 1i)
	a := [3]complex64{2i, 1, xc}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0915() string {
	var i any = Sec * 2
	s := fmt.Sprint(i == struct{}{}, i != 2.5*2, 1.0 == i)
	return s
}

func u0916() string {
	xs := Str("xs")
	var i any = P{1, 2}
	s := "other"
	switch i {
	case cs + "!":
		s = "first"
	case Str(xs):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0917() string {
	x8 := byte(8)
	rs := []P2{{('a' + 1), Str("c"), ci + 1, nil, cf * 2}, {A: 'z' - 1, X: x8}, {S: "a" + "b" + "c", D: Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0918() string {
	xi := 11
	f := func(v complex64, w ...int64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci+1, -3, int64(xi), cr*2)
	return s
}

func u0919() string {
	f := func() (a float32, b uint8, err error) {
		return ci / 5, 'a' + 1, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0920() string {
	f := func() (a B, b int32, err error) {
		return (true), ci + 1, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0921() string {
	m := map[string][]error{"k": {errors.New("e"), nil}}
	a := [2][2]int8{{'a' + 1, 1}, {1: -(ci)}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0922() string {
	x32 := float32(0.5)
	r := P2{cr + 1, cst, Sec + 1, 1 << 3, x32}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0923() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0924() string {
	f := func(k bool) float64 {
		if k {
			return 1 << 3
		}
		return 'a'
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0925() string {
	c := make(chan byte)
	go func() {
		c <- 7
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0926() string {
	var v uint64 = ci + 1
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == cr*2)
	return s
}

func u0927() string {
	n := 5
	pn := &n
	a := []*int{&n, nil, nil, pn}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0928() string {
	x32 := float32(0.5)
	xd := Dur(3)
	r := P2{7.0, cs, xd, 'a' + 1.0, x32}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0929() string {
	r := P2{cr, cs + cs, ci * 1000, 'a' + 1, 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0930() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0931() string {
	xd := Dur(3)
	c := make(chan Dur, 3)
	c <- xd
	c <- 2 * Sec
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0932() string {
	f := func(v float64, w ...byte) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(1<<3, 1+c8)
	return s
}

func u0933() string {
	mp := map[string]int{"k": 1}
	r := Rec{FD: 5, F64: -(ci), FM: mp, FR: 'a' * 1}
	s := sh(r.FD) + " " + sh(r.F64) + " " + sh(r.FM) + " " + sh(r.FR)
	return s
}

func u0934() string {
	m := map[uint64]B{1<<63 + 1: true}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0935() string {
	xstr := "xstr"
	f := func() any { return ("lit") }
	g := func() string { return xstr }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0936() string {
	m := map[string]uint8{"a": ci, "b": c8}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0937() string {
	f := func() (r int16) {
		r = 'q'
		return
	}
	s := sh(f())
	return s
}

func u0938() string {
	m := map[string]int8{"a": 'a', "b": 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u0939() string {
	xf := 2.25
	xe := errors.New("xe")
	f := func() (a uint64, b float64, err error) {
		return ci + 1, xf, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0940() string {
	xi := 11
	var i any = int(1 << 3)
	s := fmt.Sprint(i == xi, i == int(ci+1), i != 'a'+1)
	return s
}

func u0941() string {
	xe := errors.New("xe")
	c := make(chan error, 3)
	c <- xe
	c <- errors.New("e")
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0942() string {
	var v int = ci
	var i any = 7 / 2.0
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 5)
	return s
}

func u0943() string {
	xstr := "xstr"
	f := func() (string, rune) { return xstr, 'a' + ci }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0944() string {
	a := [...]uint8{2: c8, 1 << 3, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0945() string {
	n := 5
	pn := &n
	var v any = cb && true
	var i any = pn
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == c8+1)
	return s
}

func u0946() string {
	m := map[int32]int64{'q': -3}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0947() string {
	f := func() any { return nil }
	g := func() map[string]int { return nil }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u0948() string {
	a := [...]any{2: "a" + cs, cf, 0: 7}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0949() string {
	f := func() (int64, int8) { return cr * 2, -(ci) }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u0950() string {
	var i any = c8 + 1
	s := fmt.Sprint(i == cb, i != cst, 7/2.0 == i)
	return s
}

func u0951() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == N(1), st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0952() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = -(-1), "x"+cst, 2*Sec, "s"
	p.FF32 = 1
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0953() string {
	c := make(chan int32, 3)
	c <- 3
	c <- 1 << 3
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0954() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ('a' + 1), ("lit"), ci, c8
	p.FF32 = cf
	p.FU16 += 1 << 15
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0955() string {
	f := func() (r rune) {
		r = 'a' + ci
		return
	}
	s := sh(f())
	return s
}

func u0956() string {
	a := []float32{0.5, -cf, -cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0957() string {
	a := []int16{3, 3, ci, 1 << 9}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0958() string {
	a := [...]uint16{2: 1 << 15, 'z', 0: 'z'}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0959() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0960() string {
	xp := P{3, 4}
	var i any = nil
	s := fmt.Sprint(i == cst, i != xp, 2i == i)
	return s
}

func u0961() string {
	x32 := float32(0.5)
	r := Rec{FF32: x32, FE: errors.New("e"), F64: 'a' + 1, FSl: []int{1, 2}}
	s := sh(r.FF32) + " " + sh(r.FE) + " " + sh(r.F64) + " " + sh(r.FSl)
	return s
}

func u0962() string {
	f := func() (r uint8) {
		r = 'b'
		return
	}
	s := sh(f())
	return s
}

func u0963() string {
	xi := 11
	r := &Rec{FFn: func() int { return xi }, F64: -(ci)}
	s := sh(r.FFn) + " " + sh(r.F64)
	return s
}

func u0964() string {
	m := map[string][]string{"k": {"a" + "b" + "c", "a" + "b" + "c"}}
	a := [2][2]int16{{'a' + 1, 1 << 9}, {1: cr * 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0965() string {
	xs := Str("xs")
	rs := []P2{{c8, cst, 5, c8 + 1, -cf}, {A: cr + 1, X: ci}, {S: xs, D: 'a' + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0966() string {
	c := make(chan B)
	go func() {
		c <- (true)
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0967() string {
	m := map[string][]int8{"k": {1, 'a'}}
	a := [2][2]int16{{3, 3}, {1: 3}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0968() string {
	xi := 11
	c := make(chan func() int, 2)
	var out chan<- func() int = c
	out <- nil
	go func() { out <- func() int { return xi } }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0969() string {
	f := func() (r int8) {
		r = -(ci)
		return
	}
	s := sh(f())
	return s
}

func u0970() string {
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 2.0:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0971() string {
	f := func(v float64, w ...B) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci/5, !true, (true))
	return s
}

func u0973() string {
	x8 := byte(8)
	f := func() (r uint8) {
		r = x8
		return
	}
	s := sh(f())
	return s
}

func u0974() string {
	f := func() (r int8) {
		r = -2
		return
	}
	s := sh(f())
	return s
}

func u0975() string {
	f := func(k bool) int16 {
		if k {
			return ci
		}
		return 3
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0976() string {
	r := P2{+7, "a" + "b" + "c", ci * 1000, c8, cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u0977() string {
	xf := 2.25
	c := make(chan float64, 3)
	c <- xf
	c <- 1 << 3
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0978() string {
	f := func() (a uint16, b uint32, err error) {
		return 'a' + 1, ci, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u0979() string {
	var v uint16 = 'a' + 1
	s := fmt.Sprint(v == 9, v != ci+1, v < ci+1, 'a'+1 >= v)
	return s
}

func u0980() string {
	f := func(k bool) int16 {
		if k {
			return 'a' + 1
		}
		return 'a' + 1
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u0981() string {
	m := map[string][]int{"k": {ci + 1, 'r'}}
	a := [2][2]int8{{1 << 3, ci + 1}, {1: 'a'}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u0982() string {
	c := make(chan uint16)
	go func() {
		c <- 9
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0983() string {
	a := [3]string{cs + "?", "lit", "lit"}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u0984() string {
	rs := []P2{{7.5 - 0.5, cst + "x", 'a' + 1, nil, cf * 2}, {A: ^0 & 0x7f, X: cb}, {S: `raw` + "b", D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u0985() string {
	f := func() (r uint32) {
		r = 'a' + 1
		return
	}
	s := sh(f())
	return s
}

func u0986() string {
	xstr := "xstr"
	m := map[Dur]string{ci + 1: xstr}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u0987() string {
	x8 := byte(8)
	var i any = float64(1e3)
	s := fmt.Sprint(i == 1<<3, i == float64((2.5)), i != x8)
	return s
}

func u0988() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0989() string {
	xe := errors.New("xe")
	var st fmt.Stringer = N(1)
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u0990() string {
	c := make(chan int8, 2)
	var out chan<- int8 = c
	out <- 'a'
	go func() { out <- 1 << 3 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u0991() string {
	xp := P{3, 4}
	var i any = xp
	s := fmt.Sprint(i == 'r', i != xp, ci == i)
	return s
}

func u0992() string {
	a := [...]uint32{2: ci + 1, 1 << 31, 0: 1<<31 + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u0993() string {
	var i any = "a" + "b"
	s := fmt.Sprint(i == ci+cf, i != "a"+"b", 7/2 == i)
	return s
}

func u0995() string {
	n := 5
	fn := func() int { return 9 }
	r := Rec{FFn: fn, F64: cf * 2, FC: 1 << 3, FP: &n}
	s := sh(r.FFn) + " " + sh(r.F64) + " " + sh(r.FC) + " " + sh(r.FP)
	return s
}

func u0996() string {
	c := make(chan float32)
	go func() {
		c <- 'a' + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u0997() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8, "a"+cs, Sec+1, "s"
	p.FF32 = ci
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u0998() string {
	c := make(chan any, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- P{1, 2}:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u0999() string {
	f := func(k bool) int16 {
		if k {
			return ci
		}
		return cr * 2
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1000() string {
	var v int64 = ci
	var i any = "a" + cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'a'+1)
	return s
}

func u1001() string {
	f := func() (float64, uint64) { return ci / 5, 1<<63 + 1 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1002() string {
	f := func() any { return nil }
	g := func() error { return nil }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1003() string {
	r := P2{c8, "a" + ("b" + "c"), -Sec, cb && true, 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1004() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1005() string {
	xstr := "xstr"
	xn := N(4)
	r := &Rec{FSt: xn, Fstr: xstr, FB: true, FR: 1 << 3}
	s := sh(r.FSt) + " " + sh(r.Fstr) + " " + sh(r.FB) + " " + sh(r.FR)
	return s
}

func u1006() string {
	xs := Str("xs")
	n := 5
	pn := &n
	var i any = xs
	s := fmt.Sprint(i == "s", i != pn, cst == i)
	return s
}

func u1007() string {
	x32 := float32(0.5)
	r := P2{('a' + 1), cs, Sec + 1, 2.5 * 2, x32}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1008() string {
	x32 := float32(0.5)
	c := make(chan float64, 3)
	c <- float64(x32)
	c <- ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1009() string {
	xe := errors.New("xe")
	f := func() (a byte, b byte, err error) {
		return 'a' + 'b' - 'a', ci + 1, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u1010() string {
	xe := errors.New("xe")
	f := func() (a map[string]int, b uint32, err error) {
		return nil, 'a' + 1, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u1011() string {
	var v int
	v = ci
	w := []int{v, 1 << 3}
	w = append(w, -1, len(cs)+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1012() string {
	var v rune
	v = 'r'
	w := []rune{v, cr}
	w = append(w, 'a'+1, ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1013() string {
	xs := Str("xs")
	var i any = Str(cst)
	s := fmt.Sprint(i == xs, i == Str(cs), i != Sec)
	return s
}

func u1014() string {
	c := make(chan float32, 3)
	c <- cf
	c <- 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1015() string {
	sl := []int{1, 2, 3}
	m := map[string][]int{"a": sl[:1], "b": []int{1, 2}}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1016() string {
	x8 := byte(8)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, "a"+"b"+"c", Sec, 1<<3+0.5
	p.FF32 = 0.5
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1017() string {
	xstr := "xstr"
	a := []string{cs + "?", cs + "?", xstr}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1018() string {
	a := []int16{'a' + 1, 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1019() string {
	n := 5
	pn := &n
	f := func() (*int, uint8) { return pn, 1 << 3 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1020() string {
	r := P2{0x7f, cs + "!", 1 << 3, cb, ci + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1021() string {
	xr := 'x'
	var v rune
	v = 'a' * 1
	w := []rune{v, 'r'}
	w = append(w, xr, cr)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1022() string {
	var i any = ci + cf
	s := fmt.Sprint(i == Str("s"), i != 1+2i, ci == i)
	return s
}

func u1023() string {
	xn := N(4)
	f := func(v fmt.Stringer, w ...uint16) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(xn)
	return s
}

func u1024() string {
	f := func() (r byte) {
		r = +7
		return
	}
	s := sh(f())
	return s
}

func u1025() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1026() string {
	var i any = 7
	s := fmt.Sprint(i == 2.5*2, i != c8+1, 'a'+1.0 == i)
	return s
}

func u1027() string {
	x8 := byte(8)
	xi := 11
	rs := []P2{{'a', cst + "x", (5), Sec * 2, ci}, {A: byte(xi), X: x8}, {S: ("a" + "b"), D: ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1028() string {
	var v uint32 = ci
	s := fmt.Sprint(v == ci+1, v != 1<<31, v < 3, 1<<31 >= v)
	return s
}

func u1029() string {
	c := make(chan int16, 2)
	var out chan<- int16 = c
	out <- 'a' + 1
	go func() { out <- 3 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1031() string {
	n := 5
	pn := &n
	var i any = pn
	s := fmt.Sprint(i == c8+1, i != pn, 1.0 == i)
	return s
}

func u1032() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8, "a"+("b"+"c"), Sec, 'a'+1.0
	p.FF32 = cf * 2
	p.FU16 += 'a' + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1033() string {
	c := make(chan float32, 2)
	var out chan<- float32 = c
	out <- 1 << 3
	go func() { out <- ci / 5 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1034() string {
	f := func() any { return cr * 2 }
	g := func() uint16 { return 1<<15 + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1035() string {
	rs := []P2{{-(-1), "a" + cs, ci * 1000, 7 / 2, (0.5)}, {A: 0x7f, X: cb && true}, {S: "x" + cst, D: Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1036() string {
	xi := 11
	sl := []int{1, 2, 3}
	r := &Rec{FFn: func() int { return xi }, FSl: sl, FI: 5, FM: nil, FS: "a" + "b" + "c"}
	s := sh(r.FFn) + " " + sh(r.FSl) + " " + sh(r.FI) + " " + sh(r.FM) + " " + sh(r.FS)
	return s
}

func u1037() string {
	xr := 'x'
	m := map[string][]int32{"k": {xr, ci}}
	a := [2][2]uint16{{1<<15 + 1, 'z'}, {1: 1<<15 + 1}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u1038() string {
	f := func() int { return 5 }
	s := sh(f())
	return s
}

func u1039() string {
	var v Str = "a" + cs
	s := fmt.Sprint(v == cst, v != "a"+"b", v < cs+cs, cs >= v)
	return s
}

func u1040() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 0x7f, ("a" + "b"), (5), cb && true
	p.FF32 = (0.5)
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1041() string {
	xb := B(true)
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == 'r', i != 1+2i, xb == i)
	return s
}

func u1042() string {
	var i any = c8 + 1
	s := "other"
	switch i {
	case 9:
		s = "first"
	case uint16(ci + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u1043() string {
	xc := complex64(1 + 1i)
	f := func() (r complex64) {
		r = xc
		return
	}
	s := sh(f())
	return s
}

func u1044() string {
	x64 := int64(64)
	r := Rec{FR: 1 << 3, F64: x64, Fstr: cs}
	s := sh(r.FR) + " " + sh(r.F64) + " " + sh(r.Fstr)
	return s
}

func u1045() string {
	var i any = Str(`raw` + "b")
	s := fmt.Sprint(i == ("a"+"b"), i == Str("x"+cst), i != 2.5)
	return s
}

func u1046() string {
	var i any = int64(5)
	s := "other"
	switch i {
	case 'z':
		s = "first"
	case uint16(1<<15 + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u1047() string {
	a := [3]int16{ci + 1, 1 << 9, -300}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u1048() string {
	xb := B(true)
	f := func(v int, w ...B) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(5, xb, true, ci > 3)
	return s
}

func u1049() string {
	c := make(chan Dur, 2)
	var out chan<- Dur = c
	out <- -Sec
	go func() { out <- 1 << 3 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1050() string {
	xe := errors.New("xe")
	r := Rec{FF32: -cf, FD: 'a' + 1, FE: xe, FI: cr - 'a'}
	s := sh(r.FF32) + " " + sh(r.FD) + " " + sh(r.FE) + " " + sh(r.FI)
	return s
}

func u1051() string {
	var v uint16 = 1 << 15
	s := fmt.Sprint(v == 1<<15, v != 1<<15+1, v < 9, 1<<15+1 >= v)
	return s
}

func u1052() string {
	xr := 'x'
	var v rune
	v = xr
	w := []rune{v, 'a' + 1}
	w = append(w, 'a'*1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1053() string {
	var st fmt.Stringer = N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1054() string {
	xi := 11
	c := make(chan func() int, 2)
	var out chan<- func() int = c
	out <- nil
	go func() { out <- func() int { return xi } }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1055() string {
	rs := []P2{{ci % 5, "lit", 5, "a" + cs, cf * 2}, {A: 1 << ci >> 10, X: 1.0}, {S: "a" + cs, D: 2 * Sec}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1056() string {
	c := make(chan int32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u1057() string {
	x8 := byte(8)
	x32 := float32(0.5)
	xs := Str("xs")
	r := P2{x8, xs, ci + 1, "a" + cs, x32}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1058() string {
	f := func(k bool) any {
		if k {
			return Sec
		}
		return 1<<3 + 0.5
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1059() string {
	xs := Str("xs")
	xd := Dur(3)
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = c8+1, xs, xd, nil
	p.FF32 = ci + 1
	p.FU16 += 1<<15 + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1061() string {
	c := make(chan int8, 3)
	c <- 1
	c <- 'a' + 1
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1062() string {
	xe := errors.New("xe")
	f := func() (a error, b float64, err error) {
		return errors.New("e"), 1 / 2.0, xe
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u1063() string {
	xe := errors.New("xe")
	a := []error{xe, errors.New("e"), nil, xe}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1064() string {
	xp := P{3, 4}
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+'b'-'a', cst, 2*Sec+ci, xp
	p.FF32 = cf * 2
	p.FU16 += ci
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1065() string {
	r := Rec{FF: ci / 5, FB: cb && true, FSl: nil, FU16: cr * 2}
	s := sh(r.FF) + " " + sh(r.FB) + " " + sh(r.FSl) + " " + sh(r.FU16)
	return s
}

func u1066() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1067() string {
	m := map[string][]uint32{"k": {'a' + 1, ci + 1}}
	a := [2][2]int32{{1 << 3, 'q'}, {1: 3}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u1068() string {
	x64 := int64(64)
	m := map[string][]int64{"k": {1<<40 + 1, x64}}
	a := [2][2]float32{{ci + 1, cf * 2}, {1: cf * 2}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u1070() string {
	var v int32
	v = 'a' + 1
	w := []int32{v, ci + 1}
	w = append(w, 'q', ci+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1071() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = 7/2, "", 5, 2.5
	p.FF32 = ci + 1
	p.FU16 += ci + 1
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1072() string {
	f := func() any { return 3 }
	g := func() uint64 { return cr * 2 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1073() string {
	f := func() (int16, float64) { return 1 << 9, cf * 2 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1074() string {
	r := P2{'z' - 1, "a" + "b", 2 * Sec, 1<<3 + 0.5, -cf}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1075() string {
	m := map[any]float64{'a' + 1: cf}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1076() string {
	var v any
	v = 1.0
	w := []any{v, nil}
	w = append(w, 'a'+1.0, !cb)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1077() string {
	n := 5
	pn := &n
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == P{1, 2}, i != nil, pn == i)
	return s
}

func u1078() string {
	m := map[string]complex64{"a": ci + 1, "b": ci + 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1079() string {
	fn := func() int { return 9 }
	f := func() (r func() int) {
		r = fn
		return
	}
	s := sh(f())
	return s
}

func u1080() string {
	f := func(k bool) Dur {
		if k {
			return ci * 1000
		}
		return 5
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1081() string {
	var p *Rec = &Rec{}
	p.F8, p.FS, p.FD, p.FA = ('a' + 1), "a"+("b"+"c"), -Sec, len(cs)
	p.FF32 = cf
	p.FU16 += 'z'
	s := sh(p.F8) + " " + sh(p.FS) + " " + sh(p.FD) + " " + sh(p.FA) + " " + sh(p.FF32) + " " + sh(p.FU16)
	return s
}

func u1082() string {
	sl := []int{1, 2, 3}
	xn := N(4)
	r := Rec{FM: nil, FF32: 'a' + 1, FSt: xn, FSl: sl}
	s := sh(r.FM) + " " + sh(r.FF32) + " " + sh(r.FSt) + " " + sh(r.FSl)
	return s
}

func u1083() string {
	f := func() any { return cb && true }
	g := func() B { return false }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1084() string {
	c := make(chan byte, 3)
	c <- 'a' | 1
	c <- cf * 2
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1085() string {
	m := map[string]float32{"a": ci, "b": cf}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1086() string {
	m := map[string]complex64{"a": 1, "b": 1}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1087() string {
	f := func() (uint32, Str) { return 'a' + 1, Str("c") }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1088() string {
	n := 5
	pn := &n
	a := []*int{pn, pn}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1089() string {
	var i any = "a" + "b"
	s := fmt.Sprint(i == cb && true, i != -(1), 1+2i == i)
	return s
}

func u1091() string {
	sl := []int{1, 2, 3}
	r := &Rec{FD: 5, FSl: sl}
	s := sh(r.FD) + " " + sh(r.FSl)
	return s
}

func u1092() string {
	var v uint64
	v = 1<<63 + 1
	w := []uint64{v, ci}
	w = append(w, ci+1, cr*2)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1093() string {
	a := [...]float32{2: (0.5), cf, 0: 1 / 2.0}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1094() string {
	a := [...]uint16{2: 9, cr * 2, 0: 1<<15 + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1095() string {
	c := make(chan func() int)
	go func() {
		c <- nil
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u1096() string {
	a := []float32{-cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1097() string {
	xb := B(true)
	f := func() any { return xb }
	g := func() B { return cb }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1098() string {
	c := make(chan Dur, 2)
	var out chan<- Dur = c
	out <- 5
	go func() { out <- ci + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1099() string {
	fn := func() int { return 9 }
	m := map[string]func() int{"a": fn, "b": nil}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1100() string {
	f := func() (int32, Dur) { return cr + 1, (5) }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1101() string {
	r := P2{'z' - 1, "a" + cs, ci + 1, "s", 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1102() string {
	f := func(k bool) float64 {
		if k {
			return 'a' + 1.5
		}
		return (2.5)
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1103() string {
	xb := B(true)
	var v B = xb
	var i any = 1 << 3
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == false)
	return s
}

func u1104() string {
	xr := 'x'
	var v int32 = 3
	s := fmt.Sprint(v == ci+1, v != 'a'+1, v < 1<<3, xr >= v)
	return s
}

func u1105() string {
	f := func() uint8 { return 'a' + 1 }
	s := sh(f())
	return s
}

func u1106() string {
	xstr := "xstr"
	var i any = "s"
	s := "other"
	switch i {
	case len(xstr):
		s = "first"
	case int(cr - 'a'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u1107() string {
	var i any = 2.5 * 2
	s := fmt.Sprint(i == cb, i != nil, Sec == i)
	return s
}

func u1108() string {
	f := func(v Dur, w ...uint64) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(ci + 1)
	return s
}

func u1109() string {
	a := []complex64{1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1110() string {
	xi := 11
	var v int = 'a' + 1
	s := fmt.Sprint(v == 'r', v != xi, v < ci+1, 5 >= v)
	return s
}

func u1111() string {
	f := func() (r int64) {
		r = cf * 2
		return
	}
	s := sh(f())
	return s
}

func u1112() string {
	xp := P{3, 4}
	rs := []P2{{'a' + 1, "a" + cs, Sec + 1, xp, -cf}, {A: 'a', X: 'a' + 1.0}, {S: cs, D: 5}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1113() string {
	f := func() rune { return 65 }
	s := sh(f())
	return s
}

func u1114() string {
	xstr := "xstr"
	a := [3]int{-1, len(xstr), 1 << 3}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u1115() string {
	r := P2{'z' - 1, `raw` + "b", 'a' + 1, Str("s"), ci + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1116() string {
	xd := Dur(3)
	c := make(chan Dur, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xd:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u1117() string {
	rs := []P2{{^0 & 0x7f, `raw` + "b", ci + 1, 2i, ci}, {A: 7.0, X: -(1)}, {S: "x" + cst, D: ci * 1000}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1118() string {
	f := func() (r int32) {
		r = 'q'
		return
	}
	s := sh(f())
	return s
}

func u1119() string {
	x8 := byte(8)
	xs := Str("xs")
	r := P2{'a' + 1, xs, 5, x8, (0.5)}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1120() string {
	m := map[string][]int{"k": {'r', cr - 'a'}}
	a := [2][2]Str{{cs + "!", "a" + ("b" + "c")}, {1: "lit"}}
	s := sh(m["k"][0]) + " " + sh(m["k"][1]) + " " + sh(a[0][0]) + " " + sh(a[0][1]) + " " + sh(a[1][0]) + " " + sh(a[1][1])
	return s
}

func u1121() string {
	sl := []int{1, 2, 3}
	c := make(chan []int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- sl:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u1122() string {
	xe := errors.New("xe")
	var st fmt.Stringer = N(1)
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1123() string {
	xi := 11
	var i any = int(ci)
	s := fmt.Sprint(i == xi, i == int('r'), i != !cb)
	return s
}

func u1124() string {
	r := P2{ci, Str("c"), 2 * Sec, ci + cf, ci / 5}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1125() string {
	r := P2{'a' + ci, "lit", Sec, 1<<3 + 0.5, ci}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1126() string {
	c := make(chan uint64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 1<<63 + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += sh(<-c)
	return s
}

func u1127() string {
	var v float32 = ci
	s := fmt.Sprint(v == 0.5, v != 0.5, v < 1, ci >= v)
	return s
}

func u1128() string {
	sl := []int{1, 2, 3}
	r := Rec{FF32: 1 << 3, FSl: sl[:1], F8: (7)}
	s := sh(r.FF32) + " " + sh(r.FSl) + " " + sh(r.F8)
	return s
}

func u1129() string {
	var i any = int16(1 << 9)
	s := fmt.Sprint(i == ci+1, i == int16(-300), i != 2i)
	return s
}

func u1130() string {
	var i any = c8 + 1
	s := "other"
	switch i {
	case ci:
		s = "first"
	case Dur(1 << 3):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u1131() string {
	m := map[uint64]Dur{1<<63 + 1: (5)}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1132() string {
	xi := 11
	a := []byte{byte(xi), 'a' | 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1133() string {
	f := func() any { return 1 < 2 || cb }
	g := func() B { return 1 < 2 || cb }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1134() string {
	a := [...]any{2: cb && true, int64(5), 0: 2i}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1135() string {
	x64 := int64(64)
	f := func() (a Str, b int64, err error) {
		return cs + cs, x64, errors.New("e")
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u1136() string {
	m := map[string]string{"a": ("lit"), "b": "a" + cs}
	s := sh(m["a"]) + " " + sh(m["b"]) + " " + sh(m["none"])
	return s
}

func u1137() string {
	sl := []int{1, 2, 3}
	c := make(chan []int, 2)
	var out chan<- []int = c
	out <- sl
	go func() { out <- nil }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1138() string {
	var i any = int64(5)
	s := "other"
	switch i {
	case 1<<3 + 0.5:
		s = "first"
	case any(cf):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u1139() string {
	xi := 11
	xb := B(true)
	r := P2{byte(xi), cs + cs, Sec, xb, ci + 1}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1140() string {
	f := func() (r float64) {
		r = 'a' + 1.5
		return
	}
	s := sh(f())
	return s
}

func u1141() string {
	xp := P{3, 4}
	var i any = 'a' + 1.0
	s := fmt.Sprint(i == xp, i != cb, 'r' == i)
	return s
}

func u1142() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1143() string {
	f := func() uint16 { return 1<<15 + 1 }
	s := sh(f())
	return s
}

func u1144() string {
	c := make(chan rune)
	go func() {
		c <- cr
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u1145() string {
	xs := Str("xs")
	var i any = 1 < 2
	s := fmt.Sprint(i == xs, i != cst, 1+2i == i)
	return s
}

func u1146() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1147() string {
	xr := 'x'
	f := func(k bool) int32 {
		if k {
			return 3
		}
		return xr
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1148() string {
	x32 := float32(0.5)
	var v float32 = x32
	s := fmt.Sprint(v == 'a'+1, v != ci, v < 0.5, 1 >= v)
	return s
}

func u1149() string {
	var v int8 = 1
	s := fmt.Sprint(v == -(ci), v != ci, v < -(ci), -2 >= v)
	return s
}

func u1150() string {
	c := make(chan complex64, 2)
	var out chan<- complex64 = c
	out <- ci + 1
	go func() { out <- ci + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1151() string {
	r := P2{'a' + 'b' - 'a', cs + cs, 'a' + 1, true, ci}
	s := sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + " " + sh(r.F)
	return s
}

func u1152() string {
	c := make(chan uint8, 2)
	var out chan<- uint8 = c
	out <- (9)
	go func() { out <- ci + 1 }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1153() string {
	f := func() any { return "a" + ("b" + "c") }
	g := func() Str { return ("lit") }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1154() string {
	m := map[B]B{1 < 2 || cb: true}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1155() string {
	f := func(v byte, w ...any) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(1+c8, 1.0, -(1), "s")
	return s
}

func u1156() string {
	rs := []P2{{'a', "a" + cs, 'a' + 1, "s", cf * 2}, {A: 'a' + ci, X: "a" + "b"}, {S: "", D: ci + 1}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1157() string {
	var i any = ci + 1
	s := fmt.Sprint(i == nil, i != true, nil == i)
	return s
}

func u1158() string {
	m := map[uint64]complex64{cr * 2: 1 << 3}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1159() string {
	a := [...]int16{2: cr * 2, 3, 0: ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + sh(v)
	}
	return s
}

func u1160() string {
	f := func(k bool) int32 {
		if k {
			return ci + 1
		}
		return 1 << 3
	}
	s := sh(f(true)) + " " + sh(f(false))
	return s
}

func u1161() string {
	xstr := "xstr"
	f := func() any { return "a" + "b" }
	g := func() string { return xstr }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1162() string {
	xc := complex64(1 + 1i)
	f := func() any { return 'a' + 1 }
	g := func() complex64 { return xc }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1163() string {
	f := func() (int32, uint16) { return cr + 1, cr * 2 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1164() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1165() string {
	var i any = struct{}{}
	s := fmt.Sprint(i == 1.0, i != ci, 2.5 == i)
	return s
}

func u1166() string {
	m := map[int32]int32{1 << 3: ci + 1}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1167() string {
	var i any = int(ci)
	s := fmt.Sprint(i == ci+1, i == int(5), i != Sec*2)
	return s
}

func u1168() string {
	var v Str
	v = `raw` + "b"
	w := []Str{v, cs}
	w = append(w, `raw`, cs+"!")
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1169() string {
	xn := N(4)
	r := &Rec{FSl: nil, F8: 1 << ci >> 10, FD: ci + 1, FI: 'r', FSt: xn}
	s := sh(r.FSl) + " " + sh(r.F8) + " " + sh(r.FD) + " " + sh(r.FI) + " " + sh(r.FSt)
	return s
}

func u1170() string {
	c := make(chan complex64, 3)
	c <- cf * 2
	c <- 2i
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1171() string {
	xc := complex64(1 + 1i)
	xe := errors.New("xe")
	r := Rec{FM: nil, FE: xe, FC: xc, FF: 'a' + 1.5}
	s := sh(r.FM) + " " + sh(r.FE) + " " + sh(r.FC) + " " + sh(r.FF)
	return s
}

func u1172() string {
	m := map[int]Str{ci: ("lit")}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1173() string {
	x8 := byte(8)
	var i any = Sec
	s := fmt.Sprint(i == nil, i != x8, ci+1 == i)
	return s
}

func u1174() string {
	var v uint32
	v = ci + 1
	w := []uint32{v, 3}
	w = append(w, ci, 'a'+1)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1175() string {
	a := [3]error{errors.New("e"), errors.New("e"), errors.New("e")}
	s := sh(a[0]) + " " + sh(a[1]) + " " + sh(a[2])
	return s
}

func u1176() string {
	x8 := byte(8)
	rs := []P2{{1 + c8, cst + "x", 2 * Sec, !cb, -cf}, {A: 7.5 - 0.5, X: x8}, {S: "a" + ("b" + "c"), D: 2*Sec + ci}}
	s := ""
	for _, r := range rs {
		s += sh(r.A) + " " + sh(r.S) + " " + sh(r.D) + " " + sh(r.X) + "|"
	}
	return s
}

func u1177() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1178() string {
	xstr := "xstr"
	c := make(chan int, 3)
	c <- 5
	c <- len(xstr)
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1179() string {
	f := func() any { return ci }
	g := func() uint16 { return 'a' + 1 }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1180() string {
	c := make(chan string, 2)
	var out chan<- string = c
	out <- cs
	go func() { out <- "a" + "b" }()
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1181() string {
	xstr := "xstr"
	c := make(chan string, 3)
	c <- xstr
	c <- "a" + "b" + "c"
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1182() string {
	c := make(chan Str)
	go func() {
		c <- cst + "x"
		close(c)
	}()
	s := ""
	for v := range c {
		s += sh(v)
	}
	return s
}

func u1183() string {
	m := map[uint16]byte{ci + 1: ci * 2}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1184() string {
	c := make(chan int32, 3)
	c <- 3
	c <- ci
	s := sh(<-c) + " " + sh(<-c)
	return s
}

func u1185() string {
	xn := N(4)
	f := func() fmt.Stringer { return xn }
	s := sh(f())
	return s
}

func u1186() string {
	xs := Str("xs")
	m := map[any]Dur{xs: (5)}
	s := ""
	for k, v := range m {
		s += sh(k) + "=" + sh(v)
	}
	return s
}

func u1187() string {
	xi := 11
	f := func(v byte, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(byte(xi))
	return s
}

func u1188() string {
	x64 := int64(64)
	var v int64
	v = x64
	w := []int64{v, cf * 2}
	w = append(w, cr*2, 2.0)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1189() string {
	var v string
	v = "lit"
	w := []string{v, "a" + "b"}
	w = append(w, "a"+cs, cs)
	s := sh(v)
	for _, x := range w {
		s += " " + sh(x)
	}
	return s
}

func u1190() string {
	xn := N(4)
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1191() string {
	f := func() float64 { return cf }
	s := sh(f())
	return s
}

func u1192() string {
	xstr := "xstr"
	f := func(v string, w ...Str) string {
		s := sh(v)
		for _, x := range w {
			s += " " + sh(x)
		}
		return s
	}
	s := f(xstr, ("lit"), `raw`, "a"+("b"+"c"))
	return s
}

func u1193() string {
	f := func() (int32, int8) { return ci + 1, -2 }
	a, b := f()
	s := sh(a) + " " + sh(b)
	return s
}

func u1194() string {
	sl := []int{1, 2, 3}
	r := &Rec{FM: nil, FS: ("a" + "b"), FFn: func() int { return 3 }, FSl: sl[:1]}
	s := sh(r.FM) + " " + sh(r.FS) + " " + sh(r.FFn) + " " + sh(r.FSl)
	return s
}

func u1195() string {
	xn := N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == N(1), st != nil, err == xe, err != nil, st == N(1), any(st) == any(err))
	return s
}

func u1196() string {
	r := &Rec{FB: cb, FR: 'r'}
	s := sh(r.FB) + " " + sh(r.FR)
	return s
}

func u1197() string {
	var i any = 2.5 * 2
	s := fmt.Sprint(i == cb, i != P{1, 2}, "s" == i)
	return s
}

func u1198() string {
	f := func() (a int32, b uint8, err error) {
		return 'q', c8, nil
	}
	a, b, err := f()
	s := sh(a) + " " + sh(b) + " " + sh(err)
	return s
}

func u1199() string {
	f := func() any { return 'a' + 1 }
	g := func() int32 { return 'q' }
	s := sh(f()) + " " + sh(g()) + " " + sh(any(g()))
	return s
}

func u1200() string {
	var i any = nil
	s := fmt.Sprint(i == 'a'+1.0, i != P{1, 2}, 'a'+1 == i)
	return s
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
	show(56, u0056)
	show(57, u0057)
	show(58, u0058)
	show(59, u0059)
	show(60, u0060)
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
	show(114, u0114)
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
	show(244, u0244)
	show(245, u0245)
	show(246, u0246)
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
	show(649, u0649)
	show(650, u0650)
	show(651, u0651)
	show(652, u0652)
	show(655, u0655)
	show(656, u0656)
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
	show(701, u0701)
	show(702, u0702)
	show(703, u0703)
	show(704, u0704)
	show(705, u0705)
	show(706, u0706)
	show(707, u0707)
	show(708, u0708)
	show(709, u0709)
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
	show(731, u0731)
	show(732, u0732)
	show(733, u0733)
	show(734, u0734)
	show(735, u0735)
	show(736, u0736)
	show(737, u0737)
	show(738, u0738)
	show(739, u0739)
	show(740, u0740)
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
	show(901, u0901)
	show(902, u0902)
	show(903, u0903)
	show(904, u0904)
	show(905, u0905)
	show(906, u0906)
	show(907, u0907)
	show(908, u0908)
	show(909, u0909)
	show(910, u0910)
	show(911, u0911)
	show(912, u0912)
	show(913, u0913)
	show(914, u0914)
	show(915, u0915)
	show(916, u0916)
	show(917, u0917)
	show(918, u0918)
	show(919, u0919)
	show(920, u0920)
	show(921, u0921)
	show(922, u0922)
	show(923, u0923)
	show(924, u0924)
	show(925, u0925)
	show(926, u0926)
	show(927, u0927)
	show(928, u0928)
	show(929, u0929)
	show(930, u0930)
	show(931, u0931)
	show(932, u0932)
	show(933, u0933)
	show(934, u0934)
	show(935, u0935)
	show(936, u0936)
	show(937, u0937)
	show(938, u0938)
	show(939, u0939)
	show(940, u0940)
	show(941, u0941)
	show(942, u0942)
	show(943, u0943)
	show(944, u0944)
	show(945, u0945)
	show(946, u0946)
	show(947, u0947)
	show(948, u0948)
	show(949, u0949)
	show(950, u0950)
	show(951, u0951)
	show(952, u0952)
	show(953, u0953)
	show(954, u0954)
	show(955, u0955)
	show(956, u0956)
	show(957, u0957)
	show(958, u0958)
	show(959, u0959)
	show(960, u0960)
	show(961, u0961)
	show(962, u0962)
	show(963, u0963)
	show(964, u0964)
	show(965, u0965)
	show(966, u0966)
	show(967, u0967)
	show(968, u0968)
	show(969, u0969)
	show(970, u0970)
	show(971, u0971)
	show(973, u0973)
	show(974, u0974)
	show(975, u0975)
	show(976, u0976)
	show(977, u0977)
	show(978, u0978)
	show(979, u0979)
	show(980, u0980)
	show(981, u0981)
	show(982, u0982)
	show(983, u0983)
	show(984, u0984)
	show(985, u0985)
	show(986, u0986)
	show(987, u0987)
	show(988, u0988)
	show(989, u0989)
	show(990, u0990)
	show(991, u0991)
	show(992, u0992)
	show(993, u0993)
	show(995, u0995)
	show(996, u0996)
	show(997, u0997)
	show(998, u0998)
	show(999, u0999)
	show(1000, u1000)
	show(1001, u1001)
	show(1002, u1002)
	show(1003, u1003)
	show(1004, u1004)
	show(1005, u1005)
	show(1006, u1006)
	show(1007, u1007)
	show(1008, u1008)
	show(1009, u1009)
	show(1010, u1010)
	show(1011, u1011)
	show(1012, u1012)
	show(1013, u1013)
	show(1014, u1014)
	show(1015, u1015)
	show(1016, u1016)
	show(1017, u1017)
	show(1018, u1018)
	show(1019, u1019)
	show(1020, u1020)
	show(1021, u1021)
	show(1022, u1022)
	show(1023, u1023)
	show(1024, u1024)
	show(1025, u1025)
	show(1026, u1026)
	show(1027, u1027)
	show(1028, u1028)
	show(1029, u1029)
	show(1031, u1031)
	show(1032, u1032)
	show(1033, u1033)
	show(1034, u1034)
	show(1035, u1035)
	show(1036, u1036)
	show(1037, u1037)
	show(1038, u1038)
	show(1039, u1039)
	show(1040, u1040)
	show(1041, u1041)
	show(1042, u1042)
	show(1043, u1043)
	show(1044, u1044)
	show(1045, u1045)
	show(1046, u1046)
	show(1047, u1047)
	show(1048, u1048)
	show(1049, u1049)
	show(1050, u1050)
	show(1051, u1051)
	show(1052, u1052)
	show(1053, u1053)
	show(1054, u1054)
	show(1055, u1055)
	show(1056, u1056)
	show(1057, u1057)
	show(1058, u1058)
	show(1059, u1059)
	show(1061, u1061)
	show(1062, u1062)
	show(1063, u1063)
	show(1064, u1064)
	show(1065, u1065)
	show(1066, u1066)
	show(1067, u1067)
	show(1068, u1068)
	show(1070, u1070)
	show(1071, u1071)
	show(1072, u1072)
	show(1073, u1073)
	show(1074, u1074)
	show(1075, u1075)
	show(1076, u1076)
	show(1077, u1077)
	show(1078, u1078)
	show(1079, u1079)
	show(1080, u1080)
	show(1081, u1081)
	show(1082, u1082)
	show(1083, u1083)
	show(1084, u1084)
	show(1085, u1085)
	show(1086, u1086)
	show(1087, u1087)
	show(1088, u1088)
	show(1089, u1089)
	show(1091, u1091)
	show(1092, u1092)
	show(1093, u1093)
	show(1094, u1094)
	show(1095, u1095)
	show(1096, u1096)
	show(1097, u1097)
	show(1098, u1098)
	show(1099, u1099)
	show(1100, u1100)
	show(1101, u1101)
	show(1102, u1102)
	show(1103, u1103)
	show(1104, u1104)
	show(1105, u1105)
	show(1106, u1106)
	show(1107, u1107)
	show(1108, u1108)
	show(1109, u1109)
	show(1110, u1110)
	show(1111, u1111)
	show(1112, u1112)
	show(1113, u1113)
	show(1114, u1114)
	show(1115, u1115)
	show(1116, u1116)
	show(1117, u1117)
	show(1118, u1118)
	show(1119, u1119)
	show(1120, u1120)
	show(1121, u1121)
	show(1122, u1122)
	show(1123, u1123)
	show(1124, u1124)
	show(1125, u1125)
	show(1126, u1126)
	show(1127, u1127)
	show(1128, u1128)
	show(1129, u1129)
	show(1130, u1130)
	show(1131, u1131)
	show(1132, u1132)
	show(1133, u1133)
	show(1134, u1134)
	show(1135, u1135)
	show(1136, u1136)
	show(1137, u1137)
	show(1138, u1138)
	show(1139, u1139)
	show(1140, u1140)
	show(1141, u1141)
	show(1142, u1142)
	show(1143, u1143)
	show(1144, u1144)
	show(1145, u1145)
	show(1146, u1146)
	show(1147, u1147)
	show(1148, u1148)
	show(1149, u1149)
	show(1150, u1150)
	show(1151, u1151)
	show(1152, u1152)
	show(1153, u1153)
	show(1154, u1154)
	show(1155, u1155)
	show(1156, u1156)
	show(1157, u1157)
	show(1158, u1158)
	show(1159, u1159)
	show(1160, u1160)
	show(1161, u1161)
	show(1162, u1162)
	show(1163, u1163)
	show(1164, u1164)
	show(1165, u1165)
	show(1166, u1166)
	show(1167, u1167)
	show(1168, u1168)
	show(1169, u1169)
	show(1170, u1170)
	show(1171, u1171)
	show(1172, u1172)
	show(1173, u1173)
	show(1174, u1174)
	show(1175, u1175)
	show(1176, u1176)
	show(1177, u1177)
	show(1178, u1178)
	show(1179, u1179)
	show(1180, u1180)
	show(1181, u1181)
	show(1182, u1182)
	show(1183, u1183)
	show(1184, u1184)
	show(1185, u1185)
	show(1186, u1186)
	show(1187, u1187)
	show(1188, u1188)
	show(1189, u1189)
	show(1190, u1190)
	show(1191, u1191)
	show(1192, u1192)
	show(1193, u1193)
	show(1194, u1194)
	show(1195, u1195)
	show(1196, u1196)
	show(1197, u1197)
	show(1198, u1198)
	show(1199, u1199)
	show(1200, u1200)
}
