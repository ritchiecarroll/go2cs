// Generated: the units of one package, with its types in two others.
package main

import (
	"errors"
	"fmt"

	"xsites1/lib"
	"xsites1/mid"
)

var _ = errors.New
var _ = mid.Twice
var _ = lib.Ci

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
	f := func() (r byte) {
		r = lib.Ci + 1
		return
	}
	s := lib.Sh(f())
	return s
}

func u0002() string {
	a := [...]byte{2: mid.Twice + 1, lib.C8 + 1, 0: lib.Cr + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0003() string {
	r := lib.Rec{FE: nil, F64: lib.Cf * 2}
	s := lib.Sh(r.FE) + " " + lib.Sh(r.F64)
	return s
}

func u0004() string {
	xe := errors.New("xe")
	f := func() (a rune, b float64, err error) {
		return 'r', 1 / 2.0, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0005() string {
	r := lib.Rec{FSt: nil, FP: nil, FF: 1<<3 + 0.5}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FP) + " " + lib.Sh(r.FF)
	return s
}

func u0006() string {
	f := func(k bool) int16 {
		if k {
			return 'a' + 1
		}
		return -300
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0007() string {
	a := []int8{'a' + 1, -(lib.Ci), -(lib.Ci)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0008() string {
	c := make(chan error)
	go func() {
		c <- nil
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0009() string {
	var v lib.Dur
	v = 1 << 3
	w := []lib.Dur{v, lib.Ci}
	w = append(w, mid.Twice, lib.Ci)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0010() string {
	a := [...]uint16{2: lib.Ci + 1, 1 << 15, 0: 9}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0011() string {
	c := make(chan any, 2)
	var out chan<- any = c
	out <- -(1)
	go func() { out <- 1<<3 + 0.5 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0012() string {
	r := lib.Rec{FSt: nil, FF32: mid.Twice, FC: 1 + 2i, FI: len(lib.Cs) + 1}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FC) + " " + lib.Sh(r.FI)
	return s
}

func u0013() string {
	r := lib.Rec{FSt: nil, FB: mid.Flag, FF: 1e3, FU16: mid.Twice}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FU16)
	return s
}

func u0014() string {
	m := map[string]error{"a": nil, "b": errors.New("e")}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0015() string {
	f := func(v uint16, w ...lib.Dur) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(mid.Twice, 2*mid.MSec)
	return s
}

func u0016() string {
	m := map[string][]uint32{"k": {3, lib.Ci}}
	a := [2][2]any{{lib.P{1, 2}, lib.Cs}, {1: mid.Letter + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0017() string {
	xn := lib.N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0019() string {
	m := map[string]float64{"a": lib.Ci + lib.Cf, "b": (2.5)}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0020() string {
	f := func() lib.Dur { return 1 << 3 }
	s := lib.Sh(f())
	return s
}

func u0021() string {
	f := func(k bool) float32 {
		if k {
			return lib.Ci + 1
		}
		return 'a' + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0022() string {
	c := make(chan uint8, 3)
	c <- lib.C8
	c <- 'a' + 1
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0023() string {
	c := make(chan lib.Dur, 2)
	var out chan<- lib.Dur = c
	out <- lib.Ci * 1000
	go func() { out <- 2 * lib.Sec }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0024() string {
	c := make(chan int32, 3)
	c <- lib.Ci + 1
	c <- 'q'
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0025() string {
	m := map[string][]lib.Str{"k": {("lit"), lib.Cst + "x"}}
	a := [2][2]float32{{1 << 3, lib.Ci}, {1: lib.Ci + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0026() string {
	var v string = "a" + "b" + "c"
	s := fmt.Sprint(v == string(rune(65)), v != mid.Word, v < lib.Cs+"?", "a"+"b"+"c" >= v)
	return s
}

func u0027() string {
	r := lib.Rec{FI: -1, FS: lib.Cst + "x", FE: errors.New("e"), FFn: nil, FB: !true}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FS) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FFn) + " " + lib.Sh(r.FB)
	return s
}

func u0028() string {
	xd := lib.Dur(3)
	rs := []lib.P2{{1 + lib.C8, "a" + "b" + "c", lib.Ci, lib.Cf, (0.5)}, {A: lib.Ci % 5, X: "a" + lib.Cs}, {S: `raw`, D: xd}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0029() string {
	x8 := byte(8)
	rs := []lib.P2{{x8, `raw`, 2 * mid.MSec, lib.Cr + 1, mid.Twice}, {A: (7), X: lib.Sec * 2}, {S: "x" + lib.Cst, D: lib.Sec + 1}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0030() string {
	xs := lib.Str("xs")
	var i any = xs
	s := "other"
	switch i {
	case 2 * mid.MSec:
		s = "first"
	case lib.Dur(mid.Twice):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0031() string {
	c := make(chan lib.Dur, 2)
	var out chan<- lib.Dur = c
	out <- 1 << 3
	go func() { out <- 5 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0032() string {
	a := [...]float32{2: 0.5, -lib.Cf, 0: 1 / 2.0}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0033() string {
	rs := []lib.P2{{'a' + 'b' - 'a', lib.Cs, lib.Ci + 1, lib.N(2), lib.Cf}, {A: 7, X: lib.Sec * 2}, {S: "lit", D: 2 * mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0035() string {
	rs := []lib.P2{{7.0, lib.Str(mid.Word), mid.Twice, lib.Cr, lib.Cf * 2}, {A: 'z' - 1, X: mid.Letter + 1}, {S: mid.Word, D: mid.Twice}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0036() string {
	a := [...]int64{2: 1<<40 + 1, lib.Cr * 2, 0: mid.Twice << 2}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0037() string {
	fn := func() int { return 9 }
	r := &lib.Rec{FFn: fn, F8: 7 / 2}
	s := lib.Sh(r.FFn) + " " + lib.Sh(r.F8)
	return s
}

func u0038() string {
	xstr := "xstr"
	n := 5
	r := &lib.Rec{FI: len(xstr), FR: 'r', FP: &n}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FR) + " " + lib.Sh(r.FP)
	return s
}

func u0039() string {
	f := func() (complex64, float64) { return 1 << 3, 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0040() string {
	a := [3]byte{'z' - 1, lib.C8 + 1, 7.5 - 0.5}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0041() string {
	xi := 11
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- int64(xi):
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0042() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Ci + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0043() string {
	f := func() any { return lib.Ci / 5 }
	g := func() float32 { return lib.Cf * 2 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0044() string {
	var i any = []int{1}
	s := fmt.Sprint(i == 1.0, i != 1+2i, lib.Sec == i)
	return s
}

func u0045() string {
	xf := 2.25
	n := 5
	pn := &n
	r := lib.Rec{FI: 1 << 3, FF: xf, FFn: nil, FP: pn, FA: lib.C8}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FFn) + " " + lib.Sh(r.FP) + " " + lib.Sh(r.FA)
	return s
}

func u0046() string {
	a := [...]uint64{2: 'a' + 1, lib.Ci + 1, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0047() string {
	a := [...]int64{2: -(lib.Ci), mid.Twice << 2, 0: 1 << 40}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0048() string {
	c := make(chan rune, 2)
	var out chan<- rune = c
	out <- 'r'
	go func() { out <- lib.Cr }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0049() string {
	f := func() int32 { return 'a' + 1 }
	s := lib.Sh(f())
	return s
}

func u0050() string {
	xn := lib.N(4)
	f := func(k bool) fmt.Stringer {
		if k {
			return lib.N(1)
		}
		return xn
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0051() string {
	var i any = int64(5)
	s := fmt.Sprint(i == mid.MSec+1, i != mid.MSec, (7) == i)
	return s
}

func u0052() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == lib.N(1), st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0053() string {
	xd := lib.Dur(3)
	f := func(k bool) lib.Dur {
		if k {
			return xd
		}
		return lib.Ci + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0054() string {
	f := func(k bool) uint16 {
		if k {
			return lib.Cr * 2
		}
		return lib.Ci
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0055() string {
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == lib.N(1), st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0056() string {
	f := func(v string, w ...float64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(string(mid.Greeting), lib.Cf, lib.Cf)
	return s
}

func u0057() string {
	mp := map[string]int{"k": 1}
	a := [...]map[string]int{2: mp, map[string]int{"a": 1}, 0: map[string]int{"a": 1}}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0058() string {
	xn := lib.N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0059() string {
	f := func() (r int64) {
		r = 1 << 40
		return
	}
	s := lib.Sh(f())
	return s
}

func u0060() string {
	a := [...]lib.Str{2: `raw` + "b", lib.Str(mid.Word), 0: "a" + "b" + "c"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0061() string {
	m := map[string][]func() int{"k": {nil, func() int { return 3 }}}
	a := [2][2]rune{{65, lib.Cr}, {1: 65}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0062() string {
	xb := lib.B(true)
	rs := []lib.P2{{lib.Ci * 2, "a" + "b", lib.Ci, xb, lib.Cf}, {A: mid.Twice + 1, X: int64(5)}, {S: lib.Cs, D: 2*lib.Sec + lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0063() string {
	var i any = lib.Cr + 1
	s := fmt.Sprint(i == lib.Cr, i != lib.Cb && true, nil == i)
	return s
}

func u0064() string {
	xr := 'x'
	a := [...]rune{2: xr, 'r', 0: 1 << 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0065() string {
	var i any = 2i
	s := fmt.Sprint(i == 'a'+1.0, i != 'a'+1, "s" == i)
	return s
}

func u0066() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, "lit", lib.Sec, lib.Sec
	p.FF32 = -lib.Cf
	p.FU16 += 1 << 15
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0067() string {
	f := func() (a int16, b int16, err error) {
		return -300, 'q', nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0068() string {
	f := func(v lib.B, w ...uint64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f((true), 3)
	return s
}

func u0069() string {
	xn := lib.N(4)
	a := [3]fmt.Stringer{nil, lib.N(1), xn}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0070() string {
	m := map[string][]float32{"k": {lib.Ci / 5, -lib.Cf}}
	a := [2][2]lib.Str{{("lit"), lib.Str("c")}, {1: ("lit")}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0071() string {
	xn := lib.N(4)
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == lib.N(1), st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0072() string {
	r := lib.P2{1 + lib.C8, `raw`, lib.Sec + 1, lib.Ci + 1, lib.Ci + 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0073() string {
	c := make(chan uint32, 2)
	var out chan<- uint32 = c
	out <- 1<<31 + 1
	go func() { out <- lib.Ci }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0075() string {
	rs := []lib.P2{{'a', lib.Cs + lib.Cs, -lib.Sec, "s", 1}, {A: lib.Ci, X: lib.N(2)}, {S: ("a" + "b"), D: 5}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0076() string {
	a := []string{mid.Word + "s", "a" + "b" + "c"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0077() string {
	a := [3]uint16{lib.Ci + 1, lib.Ci + 1, 1<<15 + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0078() string {
	xp := lib.P{3, 4}
	var i any = lib.Sec
	s := fmt.Sprint(i == xp, i != lib.C8+1, mid.MSec == i)
	return s
}

func u0079() string {
	var i any = mid.Letter + 1
	s := fmt.Sprint(i == struct{}{}, i != lib.Ci+1, mid.Flag == i)
	return s
}

func u0080() string {
	var i any = mid.Twice + 1
	s := fmt.Sprint(i == 1<<3, i != 'a'+1, lib.Sec == i)
	return s
}

func u0081() string {
	xs := lib.Str("xs")
	rs := []lib.P2{{'a', lib.Cst + "x", lib.Ci * 1000, 'a' + 1, lib.Cf}, {A: lib.C8, X: xs}, {S: "lit", D: lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0082() string {
	var v int16 = lib.Ci
	s := fmt.Sprint(v == 'a'+1, v != 'a'+1, v < lib.Ci+1, -300 >= v)
	return s
}

func u0083() string {
	x8 := byte(8)
	xstr := "xstr"
	var v string = xstr
	var i any = x8
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Cs)
	return s
}

func u0084() string {
	xs := lib.Str("xs")
	m := map[string][]lib.Dur{"k": {5, mid.MSec}}
	a := [2][2]lib.Str{{"a" + "b", ""}, {1: xs}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0085() string {
	m := map[string][]uint8{"k": {9, 1 << 3}}
	a := [2][2]int64{{2.0, -3}, {1: -3}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0086() string {
	var v int = mid.Twice * 2
	var i any = lib.Str("s")
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 5)
	return s
}

func u0087() string {
	f := func() byte { return +7 }
	s := lib.Sh(f())
	return s
}

func u0088() string {
	c := make(chan complex64, 3)
	c <- 'a' + 1
	c <- lib.Ci + 2i
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0089() string {
	m := map[string]uint16{"a": lib.Ci + 1, "b": lib.Cr * 2}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0090() string {
	f := func() any { return 'a' }
	g := func() int8 { return 'a' + 1 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0091() string {
	a := []int16{-300, 3, -300}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0092() string {
	f := func() (int8, int32) { return 'a' + 1, 1 << 3 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0093() string {
	xp := lib.P{3, 4}
	var i any = xp
	s := fmt.Sprint(i == true, i != lib.Sec, len(lib.Cs) == i)
	return s
}

func u0094() string {
	f := func() uint16 { return 9 }
	s := lib.Sh(f())
	return s
}

func u0095() string {
	f := func() (uint16, int) { return 9, len(lib.Cs) + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0096() string {
	r := lib.P2{^0 & 0x7f, lib.Str("c"), mid.MSec + 1, mid.MSec + 1, -lib.Cf}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0097() string {
	m := map[string][]lib.Dur{"k": {'a' + 1, 1 << 3}}
	a := [2][2]uint8{{'b', 9}, {1: lib.Ci + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0098() string {
	m := map[byte]float64{+7: mid.Twice / 5}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0099() string {
	r := lib.P2{lib.Cr + 1, `raw`, lib.Ci + 1, lib.Ci, 0.5}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0100() string {
	rs := []lib.P2{{'a' | 1, ("lit"), 1 << 3, lib.C8 + 1, lib.Ci + 1}, {A: 'z' - 1, X: lib.Ci}, {S: lib.Cs + lib.Cs, D: lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0101() string {
	f := func() any { return lib.Ci + 1 }
	g := func() uint8 { return (9) }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0102() string {
	n := 5
	r := &lib.Rec{FP: &n, FM: nil}
	s := lib.Sh(r.FP) + " " + lib.Sh(r.FM)
	return s
}

func u0103() string {
	var i any = lib.Cs
	s := fmt.Sprint(i == lib.Cs, i != lib.Cst, len(lib.Cs) == i)
	return s
}

func u0104() string {
	n := 5
	pn := &n
	r := &lib.Rec{FU16: 9, FP: pn}
	s := lib.Sh(r.FU16) + " " + lib.Sh(r.FP)
	return s
}

func u0105() string {
	var i any = int16(lib.Cr * 2)
	s := fmt.Sprint(i == 'a'+1, i == int16(-300), i != 2.5)
	return s
}

func u0106() string {
	xi := 11
	c := make(chan lib.B)
	go func() {
		c <- lib.B(xi > 3)
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0107() string {
	f := func() (r func() int) {
		r = nil
		return
	}
	s := lib.Sh(f())
	return s
}

func u0108() string {
	f := func(v int16, w ...byte) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Cr * 2)
	return s
}

func u0109() string {
	f := func(k bool) byte {
		if k {
			return lib.Ci + 1
		}
		return 1 << 3
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0110() string {
	xe := errors.New("xe")
	r := &lib.Rec{Fstr: lib.Cs + "?", FFn: nil, FE: xe, FR: mid.Twice, FA: 'a' + 1}
	s := lib.Sh(r.Fstr) + " " + lib.Sh(r.FFn) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FR) + " " + lib.Sh(r.FA)
	return s
}

func u0111() string {
	var v int8 = lib.Ci
	var i any = mid.MSec + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci+1)
	return s
}

func u0112() string {
	x32 := float32(0.5)
	xstr := "xstr"
	xn := lib.N(4)
	r := lib.Rec{FR: lib.Ci + 1, FSt: xn, Fstr: xstr, FF32: x32}
	s := lib.Sh(r.FR) + " " + lib.Sh(r.FSt) + " " + lib.Sh(r.Fstr) + " " + lib.Sh(r.FF32)
	return s
}

func u0113() string {
	c := make(chan float64, 3)
	c <- lib.Ci / 5
	c <- mid.Twice
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0114() string {
	rs := []lib.P2{{lib.C8 + 1, mid.Greeting + "!", lib.Sec + 1, len(lib.Cs), -lib.Cf}, {A: 'z' - 1, X: -(1)}, {S: `raw` + "b", D: 2 * mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0115() string {
	f := func(k bool) uint8 {
		if k {
			return 'a' + 1
		}
		return lib.C8
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0116() string {
	var i any = !lib.Cb
	s := "other"
	switch i {
	case lib.Cr - 'a':
		s = "first"
	case int(1 << 3):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0117() string {
	m := map[string]string{"a": lib.Cs + "?", "b": lib.Cs + "?"}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0118() string {
	var i any = nil
	s := "other"
	switch i {
	case lib.Sec + 1:
		s = "first"
	case lib.Dur(lib.Ci * 1000):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0119() string {
	xf := 2.25
	xe := errors.New("xe")
	r := lib.Rec{FE: xe, FF32: lib.Ci + 1, FF: xf}
	s := lib.Sh(r.FE) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FF)
	return s
}

func u0120() string {
	var v rune = lib.Cr
	var i any = lib.Cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -(-65))
	return s
}

func u0121() string {
	x8 := byte(8)
	var i any = 7 / 2
	s := fmt.Sprint(i == x8, i != lib.Ci+1, lib.Ci == i)
	return s
}

func u0122() string {
	f := func() (r uint32) {
		r = 'a' + 1
		return
	}
	s := lib.Sh(f())
	return s
}

func u0123() string {
	a := [...]lib.Str{2: lib.Str("c"), "", 0: "lit"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0124() string {
	xr := 'x'
	var v int32
	v = xr
	w := []int32{v, 3}
	w = append(w, lib.Cr+1, lib.Ci+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0125() string {
	m := map[string][]int8{"k": {lib.Ci + 1, 1 << 3}}
	a := [2][2]lib.B{{lib.Cs == "cs", !mid.Flag}, {1: lib.Cb && true}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0126() string {
	m := map[string]int64{"a": mid.Twice << 2, "b": lib.Ci}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0127() string {
	var v int16 = lib.Cr * 2
	s := fmt.Sprint(v == 3, v != 'q', v < lib.Ci+1, 3 >= v)
	return s
}

func u0128() string {
	x32 := float32(0.5)
	xs := lib.Str("xs")
	rs := []lib.P2{{mid.Twice + 1, xs, -lib.Sec, mid.Word, x32}, {A: 7, X: 7 / 2}, {S: lib.Cs + lib.Cs, D: 2*lib.Sec + lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0129() string {
	c := make(chan string)
	go func() {
		c <- mid.Word
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0130() string {
	xn := lib.N(4)
	r := &lib.Rec{FSt: xn, FI: 'r', FF32: (0.5), FF: 'a'}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FI) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FF)
	return s
}

func u0131() string {
	c := make(chan rune, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- mid.Letter + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0132() string {
	xp := lib.P{3, 4}
	var i any = 'a' + 1.0
	s := fmt.Sprint(i == 2i, i != struct{}{}, xp == i)
	return s
}

func u0133() string {
	m := map[float64]int16{mid.Twice: lib.Ci + 1}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0134() string {
	xe := errors.New("xe")
	f := func() (a int16, b int32, err error) {
		return lib.Cr * 2, 3, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0135() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 7, "a"+("b"+"c"), mid.Twice, 7
	p.FF32 = mid.Twice
	p.FU16 += 9
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0136() string {
	var v string = mid.Word + "s"
	var i any = mid.Flag
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == string(mid.Greeting))
	return s
}

func u0137() string {
	var v rune = mid.Letter + 1
	s := fmt.Sprint(v == ('r'), v != lib.Cr+1, v < mid.Letter+1, 1<<3 >= v)
	return s
}

func u0138() string {
	r := lib.P2{lib.Ci % 5, "", lib.Sec + 1, 1.0, lib.Ci / 5}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0139() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == lib.N(1), st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0140() string {
	x32 := float32(0.5)
	m := map[lib.Dur]float32{mid.Twice: x32}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0141() string {
	a := []lib.Dur{(5), mid.MSec}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0142() string {
	c := make(chan uint16, 3)
	c <- 9
	c <- 'z'
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0143() string {
	xstr := "xstr"
	c := make(chan string)
	go func() {
		c <- xstr
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0144() string {
	m := map[string][]lib.Str{"k": {("lit"), lib.Str(mid.Word)}}
	a := [2][2]int16{{lib.Ci, lib.Ci}, {1: lib.Ci}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0145() string {
	f := func() (a uint32, b float32, err error) {
		return lib.Cr * 2, lib.Ci, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0146() string {
	xe := errors.New("xe")
	f := func() (a float64, b int16, err error) {
		return 1 << 3, 1 << 9, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0147() string {
	m := map[string][]uint8{"k": {9, lib.Ci + 1}}
	a := [2][2]lib.Dur{{(5), 'a' + 1}, {1: mid.Twice}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0148() string {
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 5:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0149() string {
	a := [...]uint32{2: lib.Ci, lib.Cr * 2, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0150() string {
	var i any = int64(2.0)
	s := fmt.Sprint(i == 1<<40+1, i == int64(mid.Twice), i != nil)
	return s
}

func u0152() string {
	var i any = "s"
	s := "other"
	switch i {
	case !lib.Cb:
		s = "first"
	case any(lib.P{1, 2}):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0153() string {
	var v uint32
	v = 3
	w := []uint32{v, 1<<31 + 1}
	w = append(w, lib.Ci+1, 'a'+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0154() string {
	c := make(chan any)
	go func() {
		c <- lib.C8 + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0155() string {
	a := [3]func() int{func() int { return 3 }, nil, nil}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0156() string {
	f := func() (r float64) {
		r = lib.Ci + 1
		return
	}
	s := lib.Sh(f())
	return s
}

func u0157() string {
	m := map[string][]uint64{"k": {'a' + 1, 'a' + 1}}
	a := [2][2]uint64{{1 << 63, lib.Ci}, {1: lib.Cr * 2}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0158() string {
	xb := lib.B(true)
	var v lib.B = 1 < 2 || lib.Cb
	var i any = 1 < 2
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == xb)
	return s
}

func u0159() string {
	var i any = lib.Str("s")
	s := fmt.Sprint(i == lib.Ci+1, i != mid.MSec, mid.MSec == i)
	return s
}

func u0160() string {
	xi := 11
	r := lib.Rec{FSt: nil, FSl: nil, FFn: func() int { return xi }}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FSl) + " " + lib.Sh(r.FFn)
	return s
}

func u0161() string {
	xi := 11
	x64 := int64(64)
	var i any = int64(int64(xi))
	s := fmt.Sprint(i == 2.0, i == int64(x64), i != true)
	return s
}

func u0162() string {
	f := func(v int64, w ...uint64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(-3, lib.Ci+1, 'a'+1, 1<<63+1)
	return s
}

func u0163() string {
	a := []int8{1, 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0164() string {
	rs := []lib.P2{{+7, lib.Cs, lib.Ci * 1000, lib.Cb && true, lib.Cf}, {A: 'a', X: lib.Ci + lib.Cf}, {S: lib.Cs + lib.Cs, D: 2*lib.Sec + lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0165() string {
	f := func() lib.B { return !mid.Flag }
	s := lib.Sh(f())
	return s
}

func u0166() string {
	a := [3]float32{lib.Ci, lib.Ci + 1, 1 / 2.0}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0167() string {
	x8 := byte(8)
	n := 5
	pn := &n
	m := map[string][]any{"k": {pn, mid.Twice + 1}}
	a := [2][2]byte{{7 / 2, 1 << lib.Ci >> 10}, {1: x8}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0168() string {
	f := func() (uint16, lib.Str) { return lib.Cr * 2, `raw` }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0169() string {
	c := make(chan int8, 2)
	var out chan<- int8 = c
	out <- -2
	go func() { out <- -2 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0170() string {
	a := [...]uint8{2: lib.Ci, 9, 0: (9)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0171() string {
	r := lib.Rec{FFn: func() int { return 3 }, F64: -(lib.Ci), FF: 1 / 2.0}
	s := lib.Sh(r.FFn) + " " + lib.Sh(r.F64) + " " + lib.Sh(r.FF)
	return s
}

func u0172() string {
	r := lib.Rec{FS: `raw` + "b", FF32: 'a' + 1, Fstr: string(mid.Greeting), FF: lib.Cf}
	s := lib.Sh(r.FS) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.Fstr) + " " + lib.Sh(r.FF)
	return s
}

func u0173() string {
	var i any = int64(5)
	s := fmt.Sprint(i == 2i, i != nil, 1<<3+0.5 == i)
	return s
}

func u0174() string {
	f := func() (r int16) {
		r = lib.Ci
		return
	}
	s := lib.Sh(f())
	return s
}

func u0175() string {
	a := [3]int8{lib.Ci, 1 << 3, lib.Ci}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0176() string {
	var i any = int8(lib.Ci + 1)
	s := fmt.Sprint(i == 1, i == int8(lib.Ci), i != lib.Sec)
	return s
}

func u0177() string {
	c := make(chan float32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 0.5:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0178() string {
	a := [...]uint64{2: lib.Ci, 1 << 63, 0: 1 << 63}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0179() string {
	f := func(v float32, w ...int64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci, mid.Twice<<2, 2.0)
	return s
}

func u0180() string {
	xi := 11
	m := map[lib.B]uint16{lib.B(xi > 3): lib.Ci + 1}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0181() string {
	f := func() (lib.Str, lib.Dur) { return "a" + "b" + "c", lib.Ci }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0182() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Ci+1, lib.Str(mid.Word), mid.MSec+1, 1 < 2
	p.FF32 = lib.Ci / 5
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0183() string {
	c := make(chan float32)
	go func() {
		c <- 1 << 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0184() string {
	a := []uint16{lib.Cr * 2, 1<<15 + 1, lib.Ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0185() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = lib.N(1)
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0186() string {
	f := func() any { return -(lib.Ci) }
	g := func() int8 { return -2 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0187() string {
	a := []int16{3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0188() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0189() string {
	mp := map[string]int{"k": 1}
	c := make(chan map[string]int, 3)
	c <- mp
	c <- mp
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0190() string {
	xe := errors.New("xe")
	f := func() (a rune, b uint8, err error) {
		return 'a' * 1, 'a' + 1, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0191() string {
	a := [...]int32{2: 1 << 3, 'q', 0: 1 << 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0192() string {
	xf := 2.25
	x32 := float32(0.5)
	var v float64 = 'a'
	s := fmt.Sprint(v == lib.Cf*2, v != xf, v < 1<<3, float64(x32) >= v)
	return s
}

func u0193() string {
	f := func() any { return nil }
	g := func() []int { return nil }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0194() string {
	c := make(chan lib.Dur)
	go func() {
		c <- 2 * lib.Sec
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0195() string {
	c := make(chan int32)
	go func() {
		c <- 'a' + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0196() string {
	f := func() (a uint16, b int64, err error) {
		return mid.Twice, 4.0 / 2, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0197() string {
	xp := lib.P{3, 4}
	var i any = lib.C8 + 1
	s := fmt.Sprint(i == 1<<3, i != xp, 2.5 == i)
	return s
}

func u0198() string {
	m := map[lib.Str]rune{("a" + "b"): mid.Letter}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0199() string {
	a := [...]float64{2: 1, 'a', 0: mid.Twice / 5}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0200() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 0x7f, "x"+lib.Cst, 2*lib.Sec+lib.Ci, struct{}{}
	p.FF32 = lib.Ci + 1
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0201() string {
	xi := 11
	r := lib.Rec{FSl: []int{1, 2}, FD: 2*lib.Sec + lib.Ci, FB: lib.B(xi > 3), Fstr: "a" + lib.Cs}
	s := lib.Sh(r.FSl) + " " + lib.Sh(r.FD) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.Fstr)
	return s
}

func u0202() string {
	var v string
	v = mid.Word + "s"
	w := []string{v, ("lit")}
	w = append(w, string(mid.Greeting), string(rune(65)))
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0203() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<lib.Ci>>10, lib.Str(mid.Word), lib.Ci+1, 'r'
	p.FF32 = 1 / 2.0
	p.FU16 += 'z'
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0204() string {
	var v int8 = 'a'
	s := fmt.Sprint(v == 'a'+1, v != 1<<3, v < 'a', -(lib.Ci) >= v)
	return s
}

func u0205() string {
	f := func() complex64 { return lib.Ci + 1 }
	s := lib.Sh(f())
	return s
}

func u0206() string {
	c := make(chan int16, 2)
	var out chan<- int16 = c
	out <- 3
	go func() { out <- -300 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0207() string {
	var v any = lib.Ci + lib.Cf
	var i any = lib.Sec
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3+0.5)
	return s
}

func u0208() string {
	a := [...]fmt.Stringer{2: nil, lib.N(1), 0: nil}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0209() string {
	sl := []int{1, 2, 3}
	a := [][]int{[]int{1, 2}, sl, nil, sl[:1]}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0210() string {
	var v uint32 = 1 << 31
	s := fmt.Sprint(v == lib.Ci+1, v != 1<<31, v < lib.Cr*2, lib.Cr*2 >= v)
	return s
}

func u0211() string {
	xs := lib.Str("xs")
	r := lib.P2{0x7f, xs, 2 * lib.Sec, 1 << 3, 1 / 2.0}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0212() string {
	f := func(k bool) lib.B {
		if k {
			return false
		}
		return mid.Flag
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0213() string {
	r := lib.Rec{FS: ("lit"), FF32: -lib.Cf, FF: 1 / 2.0, FU16: lib.Ci + 1, F64: mid.Twice << 2}
	s := lib.Sh(r.FS) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FU16) + " " + lib.Sh(r.F64)
	return s
}

func u0214() string {
	var v int = lib.Ci + 1
	s := fmt.Sprint(v == 1<<3, v != -1, v < len(lib.Cs)+1, lib.Cr-'a' >= v)
	return s
}

func u0215() string {
	var i any = int32('q')
	s := fmt.Sprint(i == 'a'+1, i == int32(1<<3), i != nil)
	return s
}

func u0216() string {
	xb := lib.B(true)
	c := make(chan lib.B, 3)
	c <- xb
	c <- !true
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0217() string {
	xn := lib.N(4)
	f := func(k bool) fmt.Stringer {
		if k {
			return xn
		}
		return xn
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0218() string {
	xe := errors.New("xe")
	r := lib.Rec{FFn: func() int { return 3 }, FU16: mid.Twice, FE: xe, FB: 1 < 2, FSt: nil}
	s := lib.Sh(r.FFn) + " " + lib.Sh(r.FU16) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.FSt)
	return s
}

func u0219() string {
	n := 5
	c := make(chan *int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- &n:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0220() string {
	r := lib.P2{'a' + 'b' - 'a', lib.Cst, (5), lib.Ci + 1, lib.Cf * 2}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0221() string {
	r := lib.P2{1 << 3, "", mid.Twice, 2.5 * 2, lib.Cf * 2}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0222() string {
	xn := lib.N(4)
	m := map[string]fmt.Stringer{"a": nil, "b": xn}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0223() string {
	a := []lib.B{(true), lib.Cs == "cs", lib.Cs == "cs", lib.Cb && true}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0224() string {
	r := lib.Rec{FSl: nil, FF32: lib.Ci + 1}
	s := lib.Sh(r.FSl) + " " + lib.Sh(r.FF32)
	return s
}

func u0225() string {
	var st fmt.Stringer = lib.N(1)
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0226() string {
	f := func() (int64, int) { return -3, mid.Twice * 2 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0227() string {
	mp := map[string]int{"k": 1}
	f := func() map[string]int { return mp }
	s := lib.Sh(f())
	return s
}

func u0228() string {
	var i any = 2.5
	s := fmt.Sprint(i == lib.Cb, i != len(lib.Cs), mid.Twice+1 == i)
	return s
}

func u0229() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+'b'-'a', mid.Word, mid.Twice, 1<<3+0.5
	p.FF32 = 1 << 3
	p.FU16 += lib.Ci
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0230() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0231() string {
	xr := 'x'
	var v rune = -(-65)
	s := fmt.Sprint(v == mid.Letter, v != lib.Cr+1, v < mid.Twice, xr >= v)
	return s
}

func u0232() string {
	xd := lib.Dur(3)
	c := make(chan lib.Dur, 2)
	var out chan<- lib.Dur = c
	out <- 'a' + 1
	go func() { out <- xd }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0233() string {
	var v uint16 = 9
	s := fmt.Sprint(v == lib.Cr*2, v != 'a'+1, v < mid.Twice, 1<<15+1 >= v)
	return s
}

func u0234() string {
	c := make(chan uint32, 2)
	var out chan<- uint32 = c
	out <- lib.Ci + 1
	go func() { out <- 'a' + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0235() string {
	f := func() (a rune, b complex64, err error) {
		return mid.Letter + 1, 1 + 2i, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0236() string {
	x32 := float32(0.5)
	r := &lib.Rec{Fstr: mid.Word + "s", FF32: x32, FF: lib.Ci}
	s := lib.Sh(r.Fstr) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FF)
	return s
}

func u0237() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0238() string {
	f := func() (r uint64) {
		r = 1 << 63
		return
	}
	s := lib.Sh(f())
	return s
}

func u0239() string {
	m := map[string]uint64{"a": 1<<63 + 1, "b": 1 << 63}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0240() string {
	f := func() (r int8) {
		r = 'a'
		return
	}
	s := lib.Sh(f())
	return s
}

func u0241() string {
	m := map[lib.Dur]uint32{lib.Sec: 1 << 31}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0242() string {
	xn := lib.N(4)
	f := func() fmt.Stringer { return xn }
	s := lib.Sh(f())
	return s
}

func u0243() string {
	var v byte
	v = lib.Cf * 2
	w := []byte{v, lib.Cf * 2}
	w = append(w, ^0&0x7f, lib.Ci)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0244() string {
	x32 := float32(0.5)
	r := lib.P2{lib.C8 + 1, lib.Cst, lib.Sec, 2i, x32}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0245() string {
	c := make(chan lib.Str, 3)
	c <- lib.Cst + "x"
	c <- "lit"
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0246() string {
	var i any = rune('a' * 1)
	s := fmt.Sprint(i == 'r', i == rune(lib.Cr+1), i != 'r')
	return s
}

func u0247() string {
	var v int8 = lib.Ci + 1
	var i any = 'a' + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -(lib.Ci))
	return s
}

func u0248() string {
	rs := []lib.P2{{7.5 - 0.5, "", 2 * mid.MSec, 'a' + 1, 1}, {A: 'a' + lib.Ci, X: 1 + 2i}, {S: lib.Cs + lib.Cs, D: lib.Ci * 1000}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0249() string {
	n := 5
	pn := &n
	var i any = (7)
	s := fmt.Sprint(i == lib.Ci, i != 1+2i, pn == i)
	return s
}

func u0250() string {
	xb := lib.B(true)
	c := make(chan lib.B, 2)
	var out chan<- lib.B = c
	out <- lib.Cb
	go func() { out <- xb }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0251() string {
	var v int8
	v = 1 << 3
	w := []int8{v, -(lib.Ci)}
	w = append(w, lib.Ci, 'a')
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0252() string {
	f := func(k bool) int8 {
		if k {
			return 'a' + 1
		}
		return 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0253() string {
	a := [3]func() int{func() int { return 3 }, nil, func() int { return 3 }}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0254() string {
	xe := errors.New("xe")
	f := func() (a complex64, b uint16, err error) {
		return 1 + 2i, mid.Twice, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0255() string {
	m := map[uint64]int{lib.Ci: 'r'}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0256() string {
	xs := lib.Str("xs")
	var v lib.Str = mid.Word + "s"
	s := fmt.Sprint(v == "lit", v != xs, v < ("lit"), "a"+"b"+"c" >= v)
	return s
}

func u0257() string {
	f := func() (r byte) {
		r = ('a' + 1)
		return
	}
	s := lib.Sh(f())
	return s
}

func u0258() string {
	f := func(v any, w ...uint8) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Cr, (9), lib.Ci, (9))
	return s
}

func u0259() string {
	m := map[lib.B]int16{!true: 3}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0260() string {
	xs := lib.Str("xs")
	var i any = lib.Cb && true
	s := fmt.Sprint(i == lib.Ci, i != mid.Twice+1, xs == i)
	return s
}

func u0261() string {
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- mid.Twice << 2:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0262() string {
	c := make(chan int16, 3)
	c <- -300
	c <- lib.Ci
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0263() string {
	xr := 'x'
	var v rune
	v = ('r')
	w := []rune{v, mid.Letter}
	w = append(w, xr, 65)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0264() string {
	var i any = 7
	s := fmt.Sprint(i == 1+2i, i != lib.Sec*2, 'a'+1 == i)
	return s
}

func u0265() string {
	var v int16 = -300
	s := fmt.Sprint(v == lib.Cr*2, v != lib.Cr*2, v < lib.Ci, lib.Ci >= v)
	return s
}

func u0266() string {
	m := map[uint64]any{1<<63 + 1: lib.Cst}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0267() string {
	rs := []lib.P2{{'a' + lib.Ci, ("lit"), lib.Sec, lib.C8 + 1, lib.Ci + 1}, {A: ^0 & 0x7f, X: lib.Cs}, {S: lib.Str("c"), D: lib.Ci * 1000}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0268() string {
	var i any = lib.Ci + lib.Cf
	s := fmt.Sprint(i == lib.Cs, i != lib.Cr+1, "a"+"b" == i)
	return s
}

func u0269() string {
	f := func(v byte, w ...uint32) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f('a' | 1)
	return s
}

func u0270() string {
	m := map[int32]float32{'q': lib.Cf * 2}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0271() string {
	c := make(chan int64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Cf * 2:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0272() string {
	m := map[lib.Str]uint32{lib.Cst + "x": lib.Ci + 1}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0273() string {
	f := func(k bool) uint64 {
		if k {
			return lib.Ci
		}
		return 1<<63 + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0274() string {
	var v lib.Str = ("lit")
	var i any = mid.MSec + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == "a"+"b"+"c")
	return s
}

func u0275() string {
	m := map[string]int32{"a": 'a' + 1, "b": lib.Cr + 1}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0276() string {
	f := func() lib.Dur { return 1 << 3 }
	s := lib.Sh(f())
	return s
}

func u0277() string {
	f := func() uint16 { return mid.Twice }
	s := lib.Sh(f())
	return s
}

func u0278() string {
	m := map[string][][]int{"k": {[]int{1, 2}, []int{1, 2}}}
	a := [2][2]rune{{-(-65), 65}, {1: lib.Cr + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0279() string {
	f := func() any { return lib.Ci }
	g := func() int { return lib.Ci + 1 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0280() string {
	xstr := "xstr"
	var v int = 'r'
	s := fmt.Sprint(v == mid.Twice, v != lib.Cr-'a', v < len(xstr), 1<<3 >= v)
	return s
}

func u0281() string {
	c := make(chan int)
	go func() {
		c <- len(lib.Cs) + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0282() string {
	var i any = 7 / 2
	s := "other"
	switch i {
	case 'z':
		s = "first"
	case uint16(lib.Ci + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0283() string {
	f := func(k bool) lib.Dur {
		if k {
			return 2 * mid.MSec
		}
		return lib.Ci
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0284() string {
	var i any = (7)
	s := "other"
	switch i {
	case mid.Word:
		s = "first"
	case lib.Str(lib.Cst + "x"):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0285() string {
	m := map[string][]uint64{"k": {lib.Ci + 1, lib.Cr * 2}}
	a := [2][2]complex64{{1, 2i}, {1: 1 + 2i}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0286() string {
	var i any = mid.Twice + 1
	s := fmt.Sprint(i == mid.MSec, i != true, 1+2i == i)
	return s
}

func u0287() string {
	var v uint64 = 3
	var i any = (7)
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci+1)
	return s
}

func u0288() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == lib.N(1), st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0289() string {
	var i any = uint16('a' + 1)
	s := fmt.Sprint(i == 1<<15+1, i == uint16(lib.Ci+1), i != "s")
	return s
}

func u0290() string {
	var i any = "s"
	s := fmt.Sprint(i == 'a'+1.0, i != 'a'+1.0, lib.Cst+"x" == i)
	return s
}

func u0291() string {
	f := func(k bool) uint8 {
		if k {
			return 1 << 3
		}
		return 1 << 3
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0292() string {
	f := func() any { return 2i }
	g := func() complex64 { return lib.Ci + 2i }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0293() string {
	c := make(chan int, 3)
	c <- mid.Twice * 2
	c <- mid.Twice
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0294() string {
	f := func() (a fmt.Stringer, b rune, err error) {
		return lib.N(1), lib.Cr + 1, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0296() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 7.5-0.5, lib.Cs, 5, 1+2i
	p.FF32 = lib.Cf * 2
	p.FU16 += 'z'
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0297() string {
	xe := errors.New("xe")
	r := &lib.Rec{FE: xe, FM: map[string]int{"a": 1}, F64: lib.Ci + 1, FC: lib.Ci + 1}
	s := lib.Sh(r.FE) + " " + lib.Sh(r.FM) + " " + lib.Sh(r.F64) + " " + lib.Sh(r.FC)
	return s
}

func u0298() string {
	a := [3]rune{lib.Cr, -(-65), lib.Ci + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0299() string {
	var i any = 'a' + 1
	s := fmt.Sprint(i == lib.Ci+1, i != 2.5*2, 2i == i)
	return s
}

func u0300() string {
	c := make(chan lib.Str, 2)
	var out chan<- lib.Str = c
	out <- mid.Greeting + "!"
	go func() { out <- "lit" }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0301() string {
	f := func() any { return lib.Ci * 1000 }
	g := func() lib.Dur { return lib.Sec }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0302() string {
	m := map[string]int8{"a": lib.Ci, "b": lib.Ci}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0303() string {
	var v byte = 'a' + 'b' - 'a'
	var i any = struct{}{}
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == (7))
	return s
}

func u0304() string {
	f := func(v float64, w ...float64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(1/2.0, 1<<3, 1)
	return s
}

func u0305() string {
	a := [3]float64{lib.Ci / 5, 'a' + 1.5, lib.Cf}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0306() string {
	c := make(chan int16, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0307() string {
	r := lib.Rec{FF: 1 << 3, F64: 2.0, FSl: nil}
	s := lib.Sh(r.FF) + " " + lib.Sh(r.F64) + " " + lib.Sh(r.FSl)
	return s
}

func u0308() string {
	xn := lib.N(4)
	var st fmt.Stringer = lib.N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0309() string {
	xi := 11
	xd := lib.Dur(3)
	rs := []lib.P2{{lib.C8 + 1, lib.Str("c"), 2 * mid.MSec, mid.MSec + 1, 'a' + 1}, {A: byte(xi), X: mid.MSec}, {S: lib.Cs, D: xd}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0310() string {
	c := make(chan rune)
	go func() {
		c <- lib.Cr
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0311() string {
	var i any = 1.0
	s := fmt.Sprint(i == lib.Cb && true, i != lib.Sec, 7/2.0 == i)
	return s
}

func u0312() string {
	xstr := "xstr"
	var v int
	v = len(xstr)
	w := []int{v, lib.Ci + 1}
	w = append(w, -1, lib.Cr-'a')
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0313() string {
	xi := 11
	f := func(k bool) int64 {
		if k {
			return 'r'
		}
		return int64(xi)
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0314() string {
	xs := lib.Str("xs")
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a', "a"+("b"+"c"), (5), xs
	p.FF32 = lib.Cf * 2
	p.FU16 += 1 << 15
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0315() string {
	var v lib.Dur = (5)
	s := fmt.Sprint(v == 5, v != 2*lib.Sec, v < mid.MSec+1, lib.Ci >= v)
	return s
}

func u0316() string {
	sl := []int{1, 2, 3}
	r := lib.Rec{FSl: sl[:1], FU16: 1 << 15}
	s := lib.Sh(r.FSl) + " " + lib.Sh(r.FU16)
	return s
}

func u0317() string {
	f := func() (rune, float64) { return 65, 1<<3 + 0.5 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0318() string {
	var i any = int16(3)
	s := fmt.Sprint(i == 3, i == int16(3), i != true)
	return s
}

func u0319() string {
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
	s += lib.Sh(<-c)
	return s
}

func u0320() string {
	var i any = 1 < 2
	s := fmt.Sprint(i == 1<<3, i != lib.Ci+lib.Cf, 2.5 == i)
	return s
}

func u0321() string {
	var i any = lib.Dur(2*lib.Sec + lib.Ci)
	s := fmt.Sprint(i == 2*lib.Sec+lib.Ci, i == lib.Dur(5), i != lib.Cf)
	return s
}

func u0322() string {
	a := [...]uint32{2: 3, lib.Cr * 2, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0323() string {
	x8 := byte(8)
	c := make(chan byte, 2)
	var out chan<- byte = c
	out <- 0x7f
	go func() { out <- x8 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0324() string {
	var v float32
	v = -lib.Cf
	w := []float32{v, 1 << 3}
	w = append(w, lib.Ci+1, lib.Ci+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0325() string {
	c := make(chan int32, 3)
	c <- 'q'
	c <- 3
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0326() string {
	m := map[string][]uint8{"k": {9, 1 << 3}}
	a := [2][2]uint16{{1<<15 + 1, lib.Cr * 2}, {1: 'a' + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0327() string {
	f := func(v uint32, w ...int64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(3, mid.Twice<<2, 1<<40, mid.Twice<<2)
	return s
}

func u0328() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 7/2, "", lib.Ci+1, len(lib.Cs)
	p.FF32 = lib.Ci / 5
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0329() string {
	f := func(v float64, w ...uint16) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f((2.5), 1<<15+1, lib.Ci)
	return s
}

func u0330() string {
	var i any = 2.5
	s := fmt.Sprint(i == mid.Letter+1, i != lib.Cr+1, struct{}{} == i)
	return s
}

func u0331() string {
	f := func() (r uint32) {
		r = 3
		return
	}
	s := lib.Sh(f())
	return s
}

func u0332() string {
	a := [...]uint16{2: 1<<15 + 1, lib.Ci + 1, 0: mid.Twice}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0333() string {
	f := func() any { return lib.Ci }
	g := func() uint32 { return 3 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0334() string {
	xd := lib.Dur(3)
	rs := []lib.P2{{1 + lib.C8, "a" + "b" + "c", xd, 'r', lib.Ci + 1}, {A: 'a' | 1, X: lib.Cr + 1}, {S: mid.Word, D: lib.Ci * 1000}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0335() string {
	a := [...]int64{2: lib.Ci, lib.Ci, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0336() string {
	var v int8
	v = -2
	w := []int8{v, lib.Ci}
	w = append(w, lib.Ci, 'a')
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0337() string {
	c := make(chan float32, 2)
	var out chan<- float32 = c
	out <- lib.Ci / 5
	go func() { out <- 1 << 3 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0338() string {
	f := func(k bool) int32 {
		if k {
			return 1 << 3
		}
		return lib.Ci + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0339() string {
	xi := 11
	a := [3]int{'r', xi, 5}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0340() string {
	x32 := float32(0.5)
	f := func(k bool) float64 {
		if k {
			return 1e3
		}
		return float64(x32)
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0341() string {
	f := func() (a byte, b string, err error) {
		return 1 << 3, lib.Cs + "?", nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0342() string {
	var v float64 = lib.Cf * 2
	var i any = mid.Greeting
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1)
	return s
}

func u0343() string {
	r := lib.P2{7.5 - 0.5, ("lit"), 2 * mid.MSec, lib.Cst + "x", lib.Ci + 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0344() string {
	x64 := int64(64)
	var v int64 = lib.Ci
	s := fmt.Sprint(v == 'a'+1, v != -3, v < x64, -3 >= v)
	return s
}

func u0345() string {
	rs := []lib.P2{{'z' - 1, "lit", mid.MSec + 1, 'a' + 1, (0.5)}, {A: lib.Ci, X: lib.N(2)}, {S: mid.Greeting + "!", D: -lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0346() string {
	f := func() any { return "a" + "b" }
	g := func() lib.Str { return "" }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0347() string {
	xe := errors.New("xe")
	var st fmt.Stringer = lib.N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0348() string {
	f := func() any { return 1 + 2i }
	g := func() complex64 { return 1 << 3 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0349() string {
	f := func() (int8, float32) { return lib.Ci, lib.Ci + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0350() string {
	xe := errors.New("xe")
	f := func() (a int16, b int8, err error) {
		return lib.Cr * 2, -(lib.Ci), xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0351() string {
	a := [...]int64{2: 4.0 / 2, lib.Ci + 1, 0: lib.Cf * 2}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0352() string {
	xe := errors.New("xe")
	r := lib.Rec{FE: xe, FF32: 1 / 2.0}
	s := lib.Sh(r.FE) + " " + lib.Sh(r.FF32)
	return s
}

func u0353() string {
	f := func() (lib.B, rune) { return !mid.Flag, 65 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0354() string {
	f := func() uint32 { return lib.Ci }
	s := lib.Sh(f())
	return s
}

func u0355() string {
	xb := lib.B(true)
	c := make(chan lib.B, 2)
	var out chan<- lib.B = c
	out <- 1 < 2 || lib.Cb
	go func() { out <- xb }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0356() string {
	f := func(k bool) byte {
		if k {
			return +7
		}
		return 'z' - 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0357() string {
	xs := lib.Str("xs")
	n := 5
	pn := &n
	var i any = xs
	s := fmt.Sprint(i == pn, i != true, len(lib.Cs) == i)
	return s
}

func u0358() string {
	xp := lib.P{3, 4}
	var i any = xp
	s := "other"
	switch i {
	case 1 / 2.0:
		s = "first"
	case float64(1e3):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0359() string {
	var v float64 = 1e3
	s := fmt.Sprint(v == 1<<3, v != lib.Ci+lib.Cf, v < lib.Ci/5, lib.Ci/5 >= v)
	return s
}

func u0360() string {
	c := make(chan lib.B, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- !mid.Flag:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0361() string {
	f := func(k bool) int {
		if k {
			return mid.Twice * 2
		}
		return lib.Ci + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0362() string {
	m := map[int64]int16{lib.Ci + 1: -300}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0363() string {
	var i any = float64('a' + 1.5)
	s := fmt.Sprint(i == 1/2.0, i == float64(mid.Twice/5), i != "a"+lib.Cs)
	return s
}

func u0364() string {
	f := func(v int, w ...byte) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(mid.Twice*2, 'a'+1)
	return s
}

func u0365() string {
	f := func() any { return mid.Twice << 2 }
	g := func() int64 { return lib.Cr * 2 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0366() string {
	c := make(chan any, 3)
	c <- lib.Cst
	c <- !lib.Cb
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0367() string {
	var v lib.Str = "a" + "b"
	s := fmt.Sprint(v == lib.Cst, v != lib.Cs+"!", v < lib.Str("c"), "" >= v)
	return s
}

func u0368() string {
	var v uint64 = lib.Cr * 2
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci)
	return s
}

func u0369() string {
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0370() string {
	c := make(chan uint8, 3)
	c <- lib.C8
	c <- 'a' + 1
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0371() string {
	var i any = 'a' + 1.0
	s := "other"
	switch i {
	case lib.Ci + 1:
		s = "first"
	case lib.Dur(lib.Sec + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0372() string {
	var i any = mid.Word
	s := "other"
	switch i {
	case "a" + "b":
		s = "first"
	case lib.Str(mid.Greeting):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0373() string {
	mp := map[string]int{"k": 1}
	r := lib.Rec{FSt: nil, FR: mid.Twice, FM: mp, F8: lib.Cr + 1}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FR) + " " + lib.Sh(r.FM) + " " + lib.Sh(r.F8)
	return s
}

func u0374() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0375() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0376() string {
	a := [...]uint64{2: 1 << 63, lib.Cr * 2, 0: lib.Ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0377() string {
	f := func() any { return len(lib.Cs) + 1 }
	g := func() int { return lib.Ci }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0378() string {
	c := make(chan uint64)
	go func() {
		c <- 'a' + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0379() string {
	xe := errors.New("xe")
	f := func() (a uint64, b int64, err error) {
		return 3, 1<<40 + 1, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0380() string {
	xc := complex64(1 + 1i)
	f := func() (a int8, b complex64, err error) {
		return -(lib.Ci), xc, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0381() string {
	var i any = mid.Letter + 1
	s := "other"
	switch i {
	case "a" + "b":
		s = "first"
	case string("a" + lib.Cs):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0382() string {
	x64 := int64(64)
	f := func() (a int64, b int16, err error) {
		return x64, 1 << 9, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0383() string {
	c := make(chan uint8, 3)
	c <- lib.Ci
	c <- 1 << 3
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0384() string {
	f := func() (a uint8, b float32, err error) {
		return 'a' + 1, 'a' + 1, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0385() string {
	var v uint16 = 'a' + 1
	s := fmt.Sprint(v == 1<<15, v != 9, v < 1<<15+1, lib.Ci+1 >= v)
	return s
}

func u0386() string {
	rs := []lib.P2{{(7), lib.Str("c"), lib.Sec + 1, "s", lib.Ci}, {A: lib.Cf * 2, X: 'a' + 1.0}, {S: "a" + ("b" + "c"), D: (5)}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0387() string {
	var i any = lib.Cf
	s := "other"
	switch i {
	case !mid.Flag:
		s = "first"
	case lib.B(!true):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0388() string {
	f := func(v fmt.Stringer, w ...int8) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.N(1), 'a')
	return s
}

func u0389() string {
	xr := 'x'
	f := func() (a any, b rune, err error) {
		return mid.Twice + 1, xr, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0390() string {
	f := func() float64 { return 1e3 }
	s := lib.Sh(f())
	return s
}

func u0391() string {
	var i any = int64(lib.Cr * 2)
	s := fmt.Sprint(i == mid.Twice, i == int64(lib.Ci+1), i != mid.Letter)
	return s
}

func u0392() string {
	n := 5
	pn := &n
	f := func() (r *int) {
		r = pn
		return
	}
	s := lib.Sh(f())
	return s
}

func u0393() string {
	f := func() (lib.Dur, any) { return (5), 7 / 2.0 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0394() string {
	var v lib.Dur
	v = 5
	w := []lib.Dur{v, 1 << 3}
	w = append(w, 2*mid.MSec, (5))
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0395() string {
	r := lib.P2{mid.Twice + 1, "a" + lib.Cs, lib.Sec + 1, nil, lib.Cf * 2}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0396() string {
	xn := lib.N(4)
	f := func() (fmt.Stringer, int64) { return xn, 1<<40 + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0397() string {
	var st fmt.Stringer = lib.N(1)
	var err error = nil
	s := fmt.Sprint(st == lib.N(1), st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0398() string {
	a := [3]int8{lib.Ci, 1, 'a' + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0399() string {
	var v string = mid.Word
	s := fmt.Sprint(v == mid.Word+"s", v != "lit", v < "a"+"b"+"c", mid.Word+"s" >= v)
	return s
}

func u0400() string {
	f := func(k bool) int32 {
		if k {
			return lib.Ci + 1
		}
		return 'q'
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0401() string {
	var v string = mid.Word + "s"
	var i any = "s"
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == "a"+"b")
	return s
}

func u0402() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = lib.N(1)
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0403() string {
	xr := 'x'
	var v rune = xr
	var i any = mid.MSec + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'a'+1)
	return s
}

func u0404() string {
	mp := map[string]int{"k": 1}
	m := map[string]map[string]int{"a": nil, "b": mp}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0405() string {
	c := make(chan int64)
	go func() {
		c <- 5
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0406() string {
	f := func() (r float32) {
		r = lib.Ci / 5
		return
	}
	s := lib.Sh(f())
	return s
}

func u0407() string {
	xn := lib.N(4)
	var st fmt.Stringer = lib.N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0408() string {
	xs := lib.Str("xs")
	rs := []lib.P2{{lib.Ci + 1, "a" + ("b" + "c"), mid.MSec, int64(5), lib.Ci / 5}, {A: 'a' + 'b' - 'a', X: 1<<3 + 0.5}, {S: xs, D: 2 * mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0409() string {
	rs := []lib.P2{{0x7f, lib.Str(mid.Word), mid.MSec, mid.MSec + 1, lib.Ci / 5}, {A: lib.C8 + 1, X: mid.Letter + 1}, {S: `raw`, D: mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0410() string {
	xb := lib.B(true)
	a := [3]lib.B{lib.Cb && true, xb, 1 < 2 || lib.Cb}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0411() string {
	xs := lib.Str("xs")
	var i any = mid.Letter
	s := fmt.Sprint(i == xs, i != 7, 1 < 2 == i)
	return s
}

func u0412() string {
	xe := errors.New("xe")
	f := func() (a int8, b string, err error) {
		return lib.Ci, lib.Cs, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0413() string {
	xi := 11
	f := func(v byte, w ...float64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(byte(xi), 1e3)
	return s
}

func u0414() string {
	r := &lib.Rec{F64: 'a' + 1, FU16: 1<<15 + 1, FB: lib.Cb, FFn: nil}
	s := lib.Sh(r.F64) + " " + lib.Sh(r.FU16) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.FFn)
	return s
}

func u0415() string {
	r := lib.Rec{FI: 5, FF32: lib.Ci / 5}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FF32)
	return s
}

func u0416() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, lib.Str(mid.Word), mid.Twice, mid.MSec+1
	p.FF32 = 0.5
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0417() string {
	a := [...]int{2: 'a' + 1, -1, 0: -1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0418() string {
	m := map[string]uint8{"a": 9, "b": (9)}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0419() string {
	x8 := byte(8)
	r := lib.P2{x8, mid.Greeting + "!", mid.Twice, lib.Ci + 1, (0.5)}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0420() string {
	xstr := "xstr"
	f := func() (a any, b int, err error) {
		return 1 << 3, len(xstr), errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0421() string {
	xp := lib.P{3, 4}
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
	s += lib.Sh(<-c)
	return s
}

func u0422() string {
	f := func() (a lib.B, b float32, err error) {
		return 1 < 2 || lib.Cb, lib.Ci + 1, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0423() string {
	f := func() (lib.B, string) { return lib.Ci > 3, mid.Word + "s" }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0424() string {
	var i any = int8(1)
	s := fmt.Sprint(i == lib.Ci, i == int8('a'+1), i != mid.MSec)
	return s
}

func u0425() string {
	c := make(chan int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'r':
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0426() string {
	rs := []lib.P2{{lib.Ci * 2, lib.Cs + lib.Cs, lib.Sec + 1, -(1), lib.Cf * 2}, {A: lib.C8, X: lib.Sec * 2}, {S: "a" + "b" + "c", D: 5}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0427() string {
	var i any = 'a' + 1.0
	s := "other"
	switch i {
	case "a" + "b" + "c":
		s = "first"
	case string(mid.Word + "s"):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0428() string {
	rs := []lib.P2{{lib.Ci * 2, lib.Cs + "!", lib.Ci * 1000, (7), 1 << 3}, {A: 'a', X: mid.MSec}, {S: "x" + lib.Cst, D: lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0429() string {
	xd := lib.Dur(3)
	rs := []lib.P2{{lib.C8, lib.Cs + lib.Cs, lib.Sec, lib.Cst + "x", lib.Cf * 2}, {A: 'a' + 1, X: (7)}, {S: "a" + "b" + "c", D: xd}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0430() string {
	xe := errors.New("xe")
	f := func() (a int, b lib.Str, err error) {
		return -1, `raw` + "b", xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0431() string {
	xf := 2.25
	a := []float64{xf, lib.Ci + lib.Cf, 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0432() string {
	xr := 'x'
	var i any = int32(lib.Cr + 1)
	s := fmt.Sprint(i == 'q', i == int32(xr), i != 'r')
	return s
}

func u0433() string {
	r := lib.P2{lib.C8, mid.Greeting + "!", 2 * mid.MSec, lib.Cr + 1, 1 << 3}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0434() string {
	f := func() (r int16) {
		r = 1 << 9
		return
	}
	s := lib.Sh(f())
	return s
}

func u0435() string {
	var v uint64 = 1 << 63
	var i any = "s"
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Cr*2)
	return s
}

func u0436() string {
	xs := lib.Str("xs")
	var i any = true
	s := fmt.Sprint(i == lib.P{1, 2}, i != xs, lib.N(2) == i)
	return s
}

func u0437() string {
	a := []rune{'a' * 1, mid.Letter + 1, 'a' + lib.Ci, 'a' * 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0438() string {
	c := make(chan float32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 0.5:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0439() string {
	a := []rune{'r'}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0440() string {
	xr := 'x'
	f := func() (rune, rune) { return xr, 'a' + lib.Ci }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0441() string {
	fn := func() int { return 9 }
	r := lib.Rec{FFn: fn, FP: nil, FR: 'r'}
	s := lib.Sh(r.FFn) + " " + lib.Sh(r.FP) + " " + lib.Sh(r.FR)
	return s
}

func u0442() string {
	f := func(k bool) lib.Dur {
		if k {
			return lib.Ci + 1
		}
		return lib.Ci
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0443() string {
	m := map[string][]rune{"k": {('r'), 1 << 3}}
	a := [2][2]int8{{-(lib.Ci), 'a'}, {1: 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0444() string {
	f := func() (a error, b byte, err error) {
		return errors.New("e"), lib.Ci % 5, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0445() string {
	c := make(chan string, 3)
	c <- "a" + "b" + "c"
	c <- "a" + lib.Cs
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0446() string {
	f := func() any { return lib.N(1) }
	g := func() fmt.Stringer { return lib.N(1) }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0447() string {
	x8 := byte(8)
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, lib.Cs+"!", 1<<3, lib.Ci+lib.Cf
	p.FF32 = lib.Ci / 5
	p.FU16 += 9
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0448() string {
	var i any = mid.Twice + 1
	s := "other"
	switch i {
	case mid.Twice > 3:
		s = "first"
	case lib.B(1 < 2):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0449() string {
	xr := 'x'
	c := make(chan rune, 2)
	var out chan<- rune = c
	out <- mid.Letter + 1
	go func() { out <- xr }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0450() string {
	m := map[string]string{"a": string(rune(65)), "b": "lit"}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0451() string {
	var v int16
	v = lib.Cr * 2
	w := []int16{v, 1 << 9}
	w = append(w, -300, lib.Cr*2)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0453() string {
	x8 := byte(8)
	rs := []lib.P2{{'a' | 1, mid.Greeting, -lib.Sec, x8, lib.Ci / 5}, {A: ^0 & 0x7f, X: lib.Sec}, {S: mid.Greeting + "!", D: 2 * lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0454() string {
	xd := lib.Dur(3)
	r := lib.P2{lib.Ci % 5, "a" + "b", xd, 'a' + 1, 1 << 3}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0455() string {
	var v string
	v = ("lit")
	w := []string{v, mid.Word}
	w = append(w, mid.Word+"s", lib.Cs+"?")
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0456() string {
	a := []uint64{lib.Ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0457() string {
	c := make(chan int16, 3)
	c <- 1 << 9
	c <- 3
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0458() string {
	mp := map[string]int{"k": 1}
	m := map[float64]map[string]int{lib.Cf: mp}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0459() string {
	c := make(chan any)
	go func() {
		c <- 2.5 * 2
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0460() string {
	a := [...]float64{2: mid.Twice / 5, lib.Ci + lib.Cf, 0: mid.Twice / 5}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0461() string {
	var v float32 = (0.5)
	s := fmt.Sprint(v == lib.Ci+1, v != lib.Ci/5, v < lib.Ci+1, lib.Ci/5 >= v)
	return s
}

func u0462() string {
	f := func() (r int8) {
		r = lib.Ci + 1
		return
	}
	s := lib.Sh(f())
	return s
}

func u0463() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0464() string {
	xd := lib.Dur(3)
	xe := errors.New("xe")
	f := func() (a lib.Dur, b int16, err error) {
		return xd, 3, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0465() string {
	var i any = !lib.Cb
	s := fmt.Sprint(i == 'a'+1, i != true, !lib.Cb == i)
	return s
}

func u0466() string {
	r := lib.Rec{F8: 'a' | 1, FFn: nil}
	s := lib.Sh(r.F8) + " " + lib.Sh(r.FFn)
	return s
}

func u0467() string {
	var i any = int8(lib.Ci)
	s := fmt.Sprint(i == 1, i == int8(lib.Ci+1), i != true)
	return s
}

func u0468() string {
	a := []complex64{1 + 2i, 2i, lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0469() string {
	xn := lib.N(4)
	r := lib.Rec{FSt: xn, FI: mid.Twice * 2, FB: !mid.Flag, F64: mid.Twice, FR: lib.Cr}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FI) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.F64) + " " + lib.Sh(r.FR)
	return s
}

func u0470() string {
	x8 := byte(8)
	f := func(v uint8, w ...int64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(x8, 1<<40, -3)
	return s
}

func u0471() string {
	xb := lib.B(true)
	n := 5
	pn := &n
	var i any = xb
	s := fmt.Sprint(i == 'a'+1, i != 1<<3+0.5, pn == i)
	return s
}

func u0472() string {
	f := func(v lib.Str, w ...lib.Str) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Str("c"), "x"+lib.Cst, "a"+"b"+"c", ("a" + "b"))
	return s
}

func u0473() string {
	var i any = int16(lib.Cr * 2)
	s := fmt.Sprint(i == 1<<9, i == int16(3), i != lib.Cb)
	return s
}

func u0474() string {
	r := lib.Rec{FU16: mid.Twice, FS: lib.Str("c")}
	s := lib.Sh(r.FU16) + " " + lib.Sh(r.FS)
	return s
}

func u0475() string {
	c := make(chan []int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- nil:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0476() string {
	r := lib.P2{lib.Ci * 2, "a" + lib.Cs, -lib.Sec, int64(5), lib.Cf * 2}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0477() string {
	c := make(chan uint32, 3)
	c <- 1 << 31
	c <- lib.Ci
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0478() string {
	xd := lib.Dur(3)
	r := lib.P2{lib.Ci, `raw` + "b", xd, lib.Cr + 1, 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0479() string {
	a := [...]any{2: !lib.Cb, -(1), 0: "a" + lib.Cs}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0480() string {
	m := map[rune]uint32{mid.Letter: 1 << 31}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0481() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = (7), `raw`+"b", 5, (7)
	p.FF32 = -lib.Cf
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0482() string {
	f := func() (r int8) {
		r = -2
		return
	}
	s := lib.Sh(f())
	return s
}

func u0483() string {
	c := make(chan uint16, 2)
	var out chan<- uint16 = c
	out <- 1 << 15
	go func() { out <- 'a' + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0484() string {
	f := func() (uint16, rune) { return lib.Ci + 1, ('r') }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0485() string {
	a := [...]uint64{2: 'a' + 1, lib.Cr * 2, 0: 3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0486() string {
	m := map[int]uint32{len(lib.Cs) + 1: lib.Ci}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0487() string {
	m := map[lib.B]uint16{!lib.Cb: mid.Twice}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0488() string {
	f := func(v uint64, w ...lib.B) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci)
	return s
}

func u0489() string {
	n := 5
	sl := []int{1, 2, 3}
	r := &lib.Rec{FS: mid.Word + "s", FP: &n, FB: lib.Cb && true, FSl: sl, F64: lib.Ci}
	s := lib.Sh(r.FS) + " " + lib.Sh(r.FP) + " " + lib.Sh(r.FB) + " " + lib.Sh(r.FSl) + " " + lib.Sh(r.F64)
	return s
}

func u0490() string {
	r := lib.P2{'a' | 1, mid.Greeting, lib.Ci, lib.Cb && true, mid.Twice}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0491() string {
	m := map[int8]rune{-2: 65}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0492() string {
	a := [3]int{5, 'r', mid.Twice}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0493() string {
	xs := lib.Str("xs")
	xp := lib.P{3, 4}
	var i any = struct{}{}
	s := fmt.Sprint(i == xp, i != 'a'+1, xs == i)
	return s
}

func u0494() string {
	var i any = 1 + 2i
	s := fmt.Sprint(i == lib.Cr, i != true, lib.Ci+lib.Cf == i)
	return s
}

func u0495() string {
	xc := complex64(1 + 1i)
	n := 5
	pn := &n
	r := lib.Rec{FP: pn, FF32: lib.Cf * 2, FF: lib.Ci + lib.Cf, FC: xc}
	s := lib.Sh(r.FP) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FC)
	return s
}

func u0496() string {
	var i any = lib.Cb && true
	s := fmt.Sprint(i == mid.MSec+1, i != lib.P{1, 2}, mid.Twice+1 == i)
	return s
}

func u0497() string {
	sl := []int{1, 2, 3}
	r := lib.Rec{FC: 'a' + 1, F8: mid.Twice, FSl: sl[:1], FM: map[string]int{"a": 1}, FF32: (0.5)}
	s := lib.Sh(r.FC) + " " + lib.Sh(r.F8) + " " + lib.Sh(r.FSl) + " " + lib.Sh(r.FM) + " " + lib.Sh(r.FF32)
	return s
}

func u0498() string {
	f := func() int32 { return lib.Cr + 1 }
	s := lib.Sh(f())
	return s
}

func u0499() string {
	xb := lib.B(true)
	f := func() (r lib.B) {
		r = xb
		return
	}
	s := lib.Sh(f())
	return s
}

func u0500() string {
	c := make(chan uint32, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Ci + 1:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0501() string {
	var v float32
	v = 'a' + 1
	w := []float32{v, lib.Ci / 5}
	w = append(w, 'a'+1, 0.5)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0502() string {
	r := lib.Rec{FSt: nil, FF32: lib.Cf}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FF32)
	return s
}

func u0503() string {
	f := func() (a float32, b float64, err error) {
		return lib.Ci, 2.5, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0504() string {
	var i any = struct{}{}
	s := fmt.Sprint(i == "a"+"b", i != lib.Cr, lib.Ci+1 == i)
	return s
}

func u0505() string {
	a := [3]int32{lib.Ci + 1, lib.Ci, lib.Ci + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0506() string {
	var v int16
	v = 'q'
	w := []int16{v, 1 << 9}
	w = append(w, 1<<9, 1<<9)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0507() string {
	c := make(chan rune, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- 'a' + lib.Ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0508() string {
	f := func() (a complex64, b any, err error) {
		return lib.Ci + 2i, int64(5), errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0509() string {
	f := func() any { return lib.Ci + 2i }
	g := func() complex64 { return lib.Ci + 1 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0510() string {
	xd := lib.Dur(3)
	f := func() (a lib.Dur, b int32, err error) {
		return xd, lib.Ci + 1, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0511() string {
	n := 5
	pn := &n
	rs := []lib.P2{{-(-1), "a" + "b", mid.MSec, pn, 1 << 3}, {A: -(-1), X: lib.Cst}, {S: lib.Cs, D: (5)}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0512() string {
	mp := map[string]int{"k": 1}
	f := func() any { return mp }
	g := func() map[string]int { return map[string]int{"a": 1} }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0513() string {
	a := []rune{mid.Letter + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0514() string {
	f := func() any { return lib.Cr * 2 }
	g := func() uint64 { return lib.Ci }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0515() string {
	m := map[string]complex64{"a": 2i, "b": lib.Ci + 2i}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0516() string {
	m := map[float64]byte{(2.5): 7 / 2}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0517() string {
	xi := 11
	var v int = lib.Ci
	s := fmt.Sprint(v == xi, v != 5, v < 5, len(lib.Cs)+1 >= v)
	return s
}

func u0518() string {
	var v any
	v = "a" + "b"
	w := []any{v, lib.Ci}
	w = append(w, mid.Flag, int64(5))
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0519() string {
	xn := lib.N(4)
	f := func() (a fmt.Stringer, b lib.Str, err error) {
		return xn, lib.Cst, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0520() string {
	var i any = lib.Str("s")
	s := fmt.Sprint(i == !lib.Cb, i != lib.C8, lib.Ci+1 == i)
	return s
}

func u0521() string {
	var i any = any(true)
	s := fmt.Sprint(i == mid.Flag, i == any(1 < 2), i != lib.Ci+1)
	return s
}

func u0522() string {
	a := [...]float64{2: 1<<3 + 0.5, 1<<3 + 0.5, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0523() string {
	xp := lib.P{3, 4}
	var i any = 7
	s := fmt.Sprint(i == 'a'+1.0, i != 1<<3, xp == i)
	return s
}

func u0524() string {
	n := 5
	pn := &n
	a := []*int{pn, nil, &n}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0525() string {
	m := map[string][]int{"a": nil, "b": nil}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0526() string {
	r := lib.P2{lib.C8, ("lit"), 'a' + 1, 'a' + 1, 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0527() string {
	f := func() any { return 1 < 2 || lib.Cb }
	g := func() lib.B { return !true }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0528() string {
	mp := map[string]int{"k": 1}
	r := lib.Rec{FA: 'r', FI: 5, Fstr: lib.Cs + "?", FM: mp}
	s := lib.Sh(r.FA) + " " + lib.Sh(r.FI) + " " + lib.Sh(r.Fstr) + " " + lib.Sh(r.FM)
	return s
}

func u0529() string {
	var i any = 1 < 2
	s := fmt.Sprint(i == -(1), i != lib.Cst+"x", 2.5*2 == i)
	return s
}

func u0530() string {
	f := func() (int32, uint32) { return lib.Ci + 1, 'a' + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0531() string {
	c := make(chan []int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- nil:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0532() string {
	xb := lib.B(true)
	var i any = complex64(1)
	s := fmt.Sprint(i == lib.Ci+2i, i == complex64(lib.Cf*2), i != xb)
	return s
}

func u0533() string {
	f := func(v int, w ...complex64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci)
	return s
}

func u0534() string {
	xi := 11
	rs := []lib.P2{{+7, ("lit"), mid.MSec, lib.C8, 1}, {A: byte(xi), X: nil}, {S: "a" + "b", D: lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0535() string {
	x8 := byte(8)
	var i any = 'a' + 1
	s := fmt.Sprint(i == x8, i != mid.Flag, 1 < 2 == i)
	return s
}

func u0536() string {
	c := make(chan uint8, 3)
	c <- (9)
	c <- 'b'
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0537() string {
	xc := complex64(1 + 1i)
	m := map[string]complex64{"a": 'a' + 1, "b": xc}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0538() string {
	xr := 'x'
	m := map[lib.Dur]int32{'a' + 1: xr}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0539() string {
	f := func(v int8, w ...float32) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci + 1)
	return s
}

func u0540() string {
	xe := errors.New("xe")
	f := func() (a string, b string, err error) {
		return mid.Word + "s", mid.Word, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0541() string {
	var v int8 = 1
	var i any = mid.Letter
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'a')
	return s
}

func u0542() string {
	var i any = uint16('a' + 1)
	s := fmt.Sprint(i == 'a'+1, i == uint16(lib.Cr*2), i != lib.Sec*2)
	return s
}

func u0543() string {
	f := func() fmt.Stringer { return lib.N(1) }
	s := lib.Sh(f())
	return s
}

func u0544() string {
	xb := lib.B(true)
	r := lib.Rec{FB: xb, FS: "a" + lib.Cs, FF32: lib.Cf * 2, FC: 1, FR: mid.Letter}
	s := lib.Sh(r.FB) + " " + lib.Sh(r.FS) + " " + lib.Sh(r.FF32) + " " + lib.Sh(r.FC) + " " + lib.Sh(r.FR)
	return s
}

func u0545() string {
	var i any = int16(1 << 9)
	s := fmt.Sprint(i == lib.Cr*2, i == int16(3), i != mid.Letter+1)
	return s
}

func u0546() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a', mid.Word+"s", mid.MSec+1, mid.Twice+1
	p.FF32 = 'a' + 1
	p.FU16 += 'a' + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0547() string {
	r := lib.Rec{FB: (true), FR: 65}
	s := lib.Sh(r.FB) + " " + lib.Sh(r.FR)
	return s
}

func u0548() string {
	f := func() (a uint64, b float32, err error) {
		return 1<<63 + 1, lib.Cf, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0549() string {
	c := make(chan string, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- "a" + lib.Cs:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0550() string {
	rs := []lib.P2{{mid.Twice, `raw`, lib.Ci + 1, 2.5, (0.5)}, {A: ('a' + 1), X: 2.5}, {S: lib.Str("c"), D: 'a' + 1}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0551() string {
	n := 5
	xn := lib.N(4)
	r := lib.Rec{FF: 'a', FP: &n, FSt: xn, FS: `raw`}
	s := lib.Sh(r.FF) + " " + lib.Sh(r.FP) + " " + lib.Sh(r.FSt) + " " + lib.Sh(r.FS)
	return s
}

func u0552() string {
	var v byte = lib.Cf * 2
	var i any = mid.Letter + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci*2)
	return s
}

func u0553() string {
	xstr := "xstr"
	f := func() (r string) {
		r = xstr
		return
	}
	s := lib.Sh(f())
	return s
}

func u0554() string {
	r := lib.P2{'a', "x" + lib.Cst, mid.Twice, "s", mid.Twice}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0555() string {
	f := func() int8 { return -2 }
	s := lib.Sh(f())
	return s
}

func u0556() string {
	xi := 11
	f := func() any { return func() int { return xi } }
	g := func() func() int { return nil }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0557() string {
	r := lib.Rec{FI: lib.Cr - 'a', FU16: 1 << 15}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FU16)
	return s
}

func u0558() string {
	xp := lib.P{3, 4}
	rs := []lib.P2{{'a', mid.Word + "s", lib.Ci * 1000, xp, mid.Twice}, {A: 0x7f, X: nil}, {S: `raw` + "b", D: 2*lib.Sec + lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0559() string {
	a := [3]lib.Str{lib.Cs + lib.Cs, "a" + "b", lib.Str("c")}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0560() string {
	f := func() (r float32) {
		r = lib.Ci / 5
		return
	}
	s := lib.Sh(f())
	return s
}

func u0561() string {
	c := make(chan rune)
	go func() {
		c <- 'a' * 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0562() string {
	var i any = 2.5 * 2
	s := fmt.Sprint(i == lib.Ci+lib.Cf, i != nil, lib.Cst == i)
	return s
}

func u0563() string {
	var v float32
	v = -lib.Cf
	w := []float32{v, 'a' + 1}
	w = append(w, (0.5), mid.Twice)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0564() string {
	var i any = mid.Twice + 1
	s := fmt.Sprint(i == mid.Word, i != 2.5, 7 == i)
	return s
}

func u0565() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 1<<3, "a"+lib.Cs, lib.Sec, 7/2.0
	p.FF32 = 1 << 3
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0566() string {
	f := func() (complex64, int32) { return 'a' + 1, 'q' }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0567() string {
	a := [3]byte{'a' + 'b' - 'a', (7), ^0 & 0x7f}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0568() string {
	c := make(chan int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- mid.Twice:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0569() string {
	f := func() any { return 'a' + 1.0 }
	g := func() any { return 'a' + 1 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0570() string {
	var v rune = 'a' * 1
	var i any = lib.Cb && true
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -(-65))
	return s
}

func u0571() string {
	sl := []int{1, 2, 3}
	a := [][]int{sl, []int{1, 2}}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0572() string {
	a := [3]float32{(0.5), 1, 1 << 3}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0573() string {
	xp := lib.P{3, 4}
	r := &lib.Rec{FS: `raw` + "b", FA: xp}
	s := lib.Sh(r.FS) + " " + lib.Sh(r.FA)
	return s
}

func u0574() string {
	f := func() (uint16, lib.Dur) { return lib.Ci + 1, lib.Sec }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0575() string {
	m := map[float64]int32{mid.Twice / 5: 'q'}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0576() string {
	r := lib.Rec{FSt: nil, FFn: func() int { return 3 }, F64: lib.Cr * 2}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FFn) + " " + lib.Sh(r.F64)
	return s
}

func u0577() string {
	var v uint16 = lib.Ci
	s := fmt.Sprint(v == 1<<15+1, v != 1<<15, v < 'z', lib.Cr*2 >= v)
	return s
}

func u0578() string {
	var v rune = lib.Cr + 1
	s := fmt.Sprint(v == lib.Ci+1, v != 'r', v < lib.Cr+1, 1<<3 >= v)
	return s
}

func u0579() string {
	a := [...]uint16{2: 'z', 9, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0580() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Ci*2, lib.Str(mid.Word), 1<<3, lib.Sec
	p.FF32 = lib.Ci + 1
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0581() string {
	xp := lib.P{3, 4}
	var i any = xp
	s := fmt.Sprint(i == lib.Cs, i != nil, 1+2i == i)
	return s
}

func u0582() string {
	var v uint16 = 'z'
	s := fmt.Sprint(v == lib.Cr*2, v != 9, v < mid.Twice, 9 >= v)
	return s
}

func u0583() string {
	var i any = 1 + 2i
	s := fmt.Sprint(i == 2i, i != lib.C8+1, mid.Greeting == i)
	return s
}

func u0585() string {
	a := [...]lib.Dur{2: 2*lib.Sec + lib.Ci, mid.MSec + 1, 0: mid.Twice}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0586() string {
	c := make(chan int16, 2)
	var out chan<- int16 = c
	out <- lib.Ci
	go func() { out <- lib.Ci + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0587() string {
	a := [3]int16{3, 1 << 9, 'q'}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0588() string {
	c := make(chan any, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Str("s"):
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0589() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Ci*2, "", lib.Ci*1000, lib.Str("s")
	p.FF32 = lib.Cf
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0590() string {
	r := &lib.Rec{FS: "a" + "b" + "c", FF: lib.Ci, FE: errors.New("e"), FR: lib.Cr + 1}
	s := lib.Sh(r.FS) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FR)
	return s
}

func u0591() string {
	a := [3]error{nil, nil, nil}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0592() string {
	c := make(chan float32)
	go func() {
		c <- 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0593() string {
	var st fmt.Stringer = lib.N(1)
	var err error = nil
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0594() string {
	f := func() (r int16) {
		r = lib.Ci
		return
	}
	s := lib.Sh(f())
	return s
}

func u0595() string {
	var i any = true
	s := fmt.Sprint(i == len(lib.Cs), i != 'a'+1.0, 2.5 == i)
	return s
}

func u0596() string {
	var i any = nil
	s := fmt.Sprint(i == lib.Ci, i != -(1), int64(5) == i)
	return s
}

func u0597() string {
	m := map[string]uint64{"a": lib.Ci + 1, "b": 3}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0598() string {
	var v uint16 = 'z'
	s := fmt.Sprint(v == 'z', v != 'z', v < 'a'+1, lib.Ci >= v)
	return s
}

func u0599() string {
	xe := errors.New("xe")
	f := func() (a string, b string, err error) {
		return string(mid.Greeting), "a" + "b", xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0600() string {
	var i any = int64(5)
	s := "other"
	switch i {
	case 4.0 / 2:
		s = "first"
	case int64(4.0 / 2):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0601() string {
	x8 := byte(8)
	var i any = -(1)
	s := fmt.Sprint(i == lib.Str("s"), i != lib.C8, x8 == i)
	return s
}

func u0602() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Ci%5, lib.Cs+"!", 2*lib.Sec, lib.P{1, 2}
	p.FF32 = (0.5)
	p.FU16 += 1 << 15
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0603() string {
	xc := complex64(1 + 1i)
	m := map[lib.Str]complex64{lib.Cst: xc}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0604() string {
	f := func() (int, int64) { return lib.Ci + 1, mid.Twice << 2 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0605() string {
	c := make(chan float32, 2)
	var out chan<- float32 = c
	out <- 1 / 2.0
	go func() { out <- 'a' + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0606() string {
	var i any = lib.P{1, 2}
	s := fmt.Sprint(i == 'a'+1, i != -(1), lib.C8+1 == i)
	return s
}

func u0607() string {
	var i any = 'a' + 1
	s := fmt.Sprint(i == lib.Ci, i != 7/2, lib.Cst+"x" == i)
	return s
}

func u0608() string {
	rs := []lib.P2{{-(-1), lib.Cs, 2*lib.Sec + lib.Ci, mid.Greeting, 1 / 2.0}, {A: lib.Ci + 1, X: "a" + "b"}, {S: "a" + lib.Cs, D: 1 << 3}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0609() string {
	xc := complex64(1 + 1i)
	var v complex64
	v = xc
	w := []complex64{v, xc}
	w = append(w, 'a'+1, lib.Cf*2)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0610() string {
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = errors.New("e")
	s := fmt.Sprint(st == lib.N(1), st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0611() string {
	var v lib.Str = lib.Str("c")
	var i any = 7
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == mid.Greeting)
	return s
}

func u0612() string {
	a := []float32{lib.Ci / 5, lib.Cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0613() string {
	var v byte
	v = mid.Twice
	w := []byte{v, 'a' + lib.Ci}
	w = append(w, 'a'+lib.Ci, lib.Ci*2)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0614() string {
	a := []lib.B{1 < 2, (true), lib.Cs == "cs"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0615() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a', "a"+("b"+"c"), lib.Ci, struct{}{}
	p.FF32 = 'a' + 1
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0616() string {
	a := []uint64{lib.Ci, lib.Ci, 1 << 63, 1 << 63}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0617() string {
	xn := lib.N(4)
	var st fmt.Stringer = nil
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0618() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0619() string {
	a := [...]lib.Str{2: "a" + "b", lib.Str(mid.Word), 0: lib.Cst}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0620() string {
	fn := func() int { return 9 }
	f := func(k bool) func() int {
		if k {
			return fn
		}
		return nil
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0621() string {
	var i any = lib.B(lib.Ci > 3)
	s := fmt.Sprint(i == mid.Flag, i == lib.B(lib.Cs == "cs"), i != 'a'+1.0)
	return s
}

func u0622() string {
	r := lib.Rec{FA: mid.Greeting, Fstr: "a" + lib.Cs, FSl: nil}
	s := lib.Sh(r.FA) + " " + lib.Sh(r.Fstr) + " " + lib.Sh(r.FSl)
	return s
}

func u0623() string {
	rs := []lib.P2{{7, "", 5, 1 + 2i, lib.Cf * 2}, {A: 7 / 2, X: 1.0}, {S: lib.Cs, D: lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0624() string {
	m := map[string]uint16{"a": 9, "b": 1 << 15}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0625() string {
	f := func(v map[string]int, w ...any) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(map[string]int{"a": 1}, (7), nil, "a"+"b")
	return s
}

func u0626() string {
	var v byte = 1 << lib.Ci >> 10
	s := fmt.Sprint(v == mid.Twice, v != lib.Cr, v < 1<<lib.Ci>>10, ^0&0x7f >= v)
	return s
}

func u0627() string {
	var i any = lib.Ci + lib.Cf
	s := "other"
	switch i {
	case -(lib.Ci):
		s = "first"
	case int8(-2):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0628() string {
	xs := lib.Str("xs")
	c := make(chan lib.Str, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- xs:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0629() string {
	r := lib.P2{'z' - 1, `raw`, lib.Sec + 1, lib.Ci + 1, 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0630() string {
	f := func() any { return 1 }
	g := func() int8 { return 'a' }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0632() string {
	m := map[string]uint64{"a": 'a' + 1, "b": 1 << 63}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0633() string {
	f := func() lib.Dur { return 1 << 3 }
	s := lib.Sh(f())
	return s
}

func u0634() string {
	xc := complex64(1 + 1i)
	f := func(v complex64, w ...lib.Str) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(xc, "lit", lib.Cst)
	return s
}

func u0635() string {
	f := func(v byte, w ...int32) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(+7, 'q', lib.Ci+1, lib.Ci)
	return s
}

func u0636() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == lib.N(1), st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0637() string {
	a := [3]int16{'q', lib.Cr * 2, lib.Cr * 2}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0638() string {
	a := [...]uint32{2: 3, 1 << 31, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0639() string {
	xr := 'x'
	var v int32 = 3
	s := fmt.Sprint(v == lib.Ci, v != xr, v < 3, xr >= v)
	return s
}

func u0640() string {
	a := []byte{(7), 1 << lib.Ci >> 10, 7, 'a' | 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0641() string {
	var v lib.Dur = -lib.Sec
	var i any = (7)
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == mid.MSec+1)
	return s
}

func u0642() string {
	rs := []lib.P2{{lib.C8 + 1, lib.Cs, lib.Ci * 1000, lib.Cf, 0.5}, {A: lib.C8 + 1, X: "s"}, {S: "a" + lib.Cs, D: 2 * mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0643() string {
	f := func(k bool) any {
		if k {
			return 1<<3 + 0.5
		}
		return lib.Cb
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0644() string {
	a := []error{nil}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0645() string {
	xe := errors.New("xe")
	f := func() (a int32, b complex64, err error) {
		return lib.Cr + 1, lib.Cf * 2, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0646() string {
	c := make(chan any)
	go func() {
		c <- lib.C8
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0647() string {
	r := lib.P2{lib.Cr, lib.Str("c"), -lib.Sec, 7 / 2, lib.Ci + 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0648() string {
	var v uint64 = 1<<63 + 1
	s := fmt.Sprint(v == 3, v != 1<<63, v < 'a'+1, 1<<63 >= v)
	return s
}

func u0649() string {
	f := func(v uint32, w ...float32) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(3, 1<<3)
	return s
}

func u0650() string {
	c := make(chan lib.Str, 2)
	var out chan<- lib.Str = c
	out <- mid.Greeting + "!"
	go func() { out <- lib.Cs + lib.Cs }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0651() string {
	a := []any{"s"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0652() string {
	xstr := "xstr"
	f := func() any { return 1 << 3 }
	g := func() int { return len(xstr) }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0653() string {
	a := []uint32{lib.Ci}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0654() string {
	m := map[int]int64{lib.Ci: 2.0}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0655() string {
	var i any = mid.Greeting
	s := fmt.Sprint(i == lib.N(2), i != !lib.Cb, true == i)
	return s
}

func u0656() string {
	f := func() (r float32) {
		r = 1 / 2.0
		return
	}
	s := lib.Sh(f())
	return s
}

func u0657() string {
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == mid.Twice+1, i != lib.C8, lib.Cr+1 == i)
	return s
}

func u0658() string {
	var i any = lib.Sec * 2
	s := "other"
	switch i {
	case -2:
		s = "first"
	case int8(1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0659() string {
	r := lib.P2{^0 & 0x7f, lib.Str("c"), lib.Sec, mid.Word, lib.Ci}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0660() string {
	c := make(chan int64, 3)
	c <- lib.Ci
	c <- mid.Twice
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0661() string {
	f := func() (r uint64) {
		r = lib.Cr * 2
		return
	}
	s := lib.Sh(f())
	return s
}

func u0662() string {
	var v int8 = -2
	var i any = lib.Str("s")
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0663() string {
	f := func(k bool) lib.Str {
		if k {
			return "x" + lib.Cst
		}
		return lib.Cs + lib.Cs
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0664() string {
	var i any = lib.Cst + "x"
	s := fmt.Sprint(i == 2.5*2, i != lib.Cr, len(lib.Cs) == i)
	return s
}

func u0665() string {
	f := func(k bool) uint32 {
		if k {
			return lib.Cr * 2
		}
		return 'a' + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0666() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0667() string {
	f := func() (r uint16) {
		r = lib.Ci
		return
	}
	s := lib.Sh(f())
	return s
}

func u0668() string {
	a := [...]lib.B{2: mid.Twice > 3, mid.Twice > 3, 0: 1 < 2}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0669() string {
	sl := []int{1, 2, 3}
	m := map[string][][]int{"k": {sl, sl}}
	a := [2][2]lib.Str{{lib.Cs + lib.Cs, lib.Cs + lib.Cs}, {1: "a" + ("b" + "c")}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0670() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = nil
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0671() string {
	xn := lib.N(4)
	var st fmt.Stringer = xn
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0672() string {
	x8 := byte(8)
	m := map[string][]uint8{"k": {x8, 9}}
	a := [2][2]int32{{1 << 3, 3}, {1: lib.Ci + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0673() string {
	var i any = lib.Cb
	s := "other"
	switch i {
	case lib.Cs == "cs":
		s = "first"
	case lib.B(mid.Flag):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0674() string {
	f := func() (a uint64, b float32, err error) {
		return lib.Ci, 1 << 3, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0675() string {
	m := map[string][]lib.B{"k": {true, lib.Ci > 3}}
	a := [2][2]lib.Dur{{2 * mid.MSec, mid.MSec + 1}, {1: mid.MSec}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0676() string {
	x32 := float32(0.5)
	n := 5
	pn := &n
	r := lib.Rec{F64: 5, FE: nil, FA: lib.P{1, 2}, FF: float64(x32), FP: pn}
	s := lib.Sh(r.F64) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FA) + " " + lib.Sh(r.FF) + " " + lib.Sh(r.FP)
	return s
}

func u0677() string {
	xc := complex64(1 + 1i)
	var i any = complex64(xc)
	s := fmt.Sprint(i == lib.Ci+2i, i == complex64('a'+1), i != 7)
	return s
}

func u0678() string {
	var v string
	v = "lit"
	w := []string{v, string(mid.Greeting)}
	w = append(w, "lit", "a"+"b")
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0679() string {
	var i any = float64(1<<3 + 0.5)
	s := fmt.Sprint(i == 'a', i == float64('a'), i != lib.Cb && true)
	return s
}

func u0680() string {
	xc := complex64(1 + 1i)
	xe := errors.New("xe")
	f := func() (a lib.Dur, b complex64, err error) {
		return 1 << 3, xc, xe
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0681() string {
	rs := []lib.P2{{7.5 - 0.5, ("lit"), 2 * mid.MSec, lib.Cr, 1}, {A: 'a' + 1, X: "s"}, {S: lib.Cs + "!", D: 'a' + 1}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0682() string {
	r := &lib.Rec{FI: len(lib.Cs) + 1, FM: nil}
	s := lib.Sh(r.FI) + " " + lib.Sh(r.FM)
	return s
}

func u0683() string {
	rs := []lib.P2{{mid.Twice, lib.Cs, lib.Sec, lib.Sec * 2, -lib.Cf}, {A: mid.Twice + 1, X: "a" + lib.Cs}, {S: "", D: mid.MSec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0684() string {
	f := func() (a byte, b uint16, err error) {
		return 'a' | 1, lib.Ci + 1, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0685() string {
	fn := func() int { return 9 }
	m := map[lib.Dur]func() int{mid.Twice: fn}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0686() string {
	var v uint32 = 1<<31 + 1
	s := fmt.Sprint(v == lib.Ci+1, v != 1<<31+1, v < lib.Ci+1, 1<<31+1 >= v)
	return s
}

func u0687() string {
	c := make(chan float64, 2)
	var out chan<- float64 = c
	out <- 'a'
	go func() { out <- lib.Ci }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0688() string {
	a := [...]uint16{2: lib.Cr * 2, 1 << 15, 0: 9}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0689() string {
	f := func() any { return 1 << 3 }
	g := func() int { return 'r' }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0690() string {
	f := func(k bool) int64 {
		if k {
			return lib.Cf * 2
		}
		return 2.0
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0691() string {
	var i any = complex64(1 << 3)
	s := fmt.Sprint(i == lib.Cf*2, i == complex64(lib.Ci+1), i != lib.Cst)
	return s
}

func u0692() string {
	xc := complex64(1 + 1i)
	var v complex64
	v = 'a' + 1
	w := []complex64{v, 1}
	w = append(w, xc, lib.Ci+2i)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0693() string {
	n := 5
	pn := &n
	a := [...]any{2: pn, lib.Ci, 0: lib.Cst}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0694() string {
	xs := lib.Str("xs")
	var i any = 1 << 3
	s := fmt.Sprint(i == lib.Cb, i != xs, len(lib.Cs) == i)
	return s
}

func u0695() string {
	var i any = 2i
	s := fmt.Sprint(i == struct{}{}, i != int64(5), 'a'+1 == i)
	return s
}

func u0696() string {
	var i any = lib.Dur(2 * mid.MSec)
	s := fmt.Sprint(i == lib.Ci*1000, i == lib.Dur(2*lib.Sec+lib.Ci), i != 7)
	return s
}

func u0697() string {
	var v float64 = lib.Ci / 5
	var i any = 1<<3 + 0.5
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == mid.Twice/5)
	return s
}

func u0698() string {
	f := func() (uint64, lib.Dur) { return 'a' + 1, 2 * mid.MSec }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0699() string {
	c := make(chan float64, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Ci + lib.Cf:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0700() string {
	x8 := byte(8)
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, lib.Cs, (5), 7/2
	p.FF32 = (0.5)
	p.FU16 += 1 << 15
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0701() string {
	r := lib.P2{lib.Ci * 2, "x" + lib.Cst, 1 << 3, 'a' + 1.0, 1 / 2.0}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0702() string {
	var v int64 = lib.Ci + 1
	var i any = mid.Twice + 1
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci+1)
	return s
}

func u0703() string {
	x8 := byte(8)
	f := func(k bool) uint8 {
		if k {
			return x8
		}
		return (9)
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0704() string {
	f := func() (r []int) {
		r = nil
		return
	}
	s := lib.Sh(f())
	return s
}

func u0705() string {
	var v any = lib.Cb
	var i any = 1 << 3
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == -(1))
	return s
}

func u0706() string {
	a := []uint16{'a' + 1, 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0707() string {
	f := func() (lib.B, int64) { return lib.Cb, lib.Cf * 2 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0708() string {
	f := func(k bool) uint8 {
		if k {
			return (9)
		}
		return 9
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0709() string {
	xstr := "xstr"
	sl := []int{1, 2, 3}
	xn := lib.N(4)
	r := lib.Rec{FSt: xn, FI: len(xstr), FSl: sl, FD: lib.Sec + 1}
	s := lib.Sh(r.FSt) + " " + lib.Sh(r.FI) + " " + lib.Sh(r.FSl) + " " + lib.Sh(r.FD)
	return s
}

func u0710() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.C8, "", 2*lib.Sec, lib.Cf
	p.FF32 = lib.Cf * 2
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0711() string {
	f := func() (a int8, b byte, err error) {
		return 1, 7, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0712() string {
	c := make(chan float32, 2)
	var out chan<- float32 = c
	out <- lib.Cf
	go func() { out <- lib.Ci + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0713() string {
	var v uint64 = 'a' + 1
	var i any = lib.Cf
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci)
	return s
}

func u0714() string {
	f := func() int { return len(lib.Cs) + 1 }
	s := lib.Sh(f())
	return s
}

func u0715() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = mid.Twice+1, `raw`, 'a'+1, mid.MSec+1
	p.FF32 = 'a' + 1
	p.FU16 += 'a' + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0716() string {
	c := make(chan int64)
	go func() {
		c <- lib.Cf * 2
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0717() string {
	xi := 11
	r := lib.Rec{FR: 'a' * 1, FC: 1 + 2i, FFn: func() int { return xi }}
	s := lib.Sh(r.FR) + " " + lib.Sh(r.FC) + " " + lib.Sh(r.FFn)
	return s
}

func u0718() string {
	var i any = int16(lib.Ci + 1)
	s := fmt.Sprint(i == 1<<9, i == int16(3), i != lib.Ci+lib.Cf)
	return s
}

func u0719() string {
	xi := 11
	a := []byte{(7), lib.C8, mid.Twice, byte(xi)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0720() string {
	xf := 2.25
	a := []float64{lib.Ci + lib.Cf, xf, xf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0721() string {
	x32 := float32(0.5)
	var v float64
	v = lib.Cf
	w := []float64{v, float64(x32)}
	w = append(w, lib.Ci+lib.Cf, 'a'+1.5)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0722() string {
	f := func(v lib.B, w ...lib.B) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(mid.Flag, true)
	return s
}

func u0723() string {
	var i any = int64('a' + 1)
	s := fmt.Sprint(i == 4.0/2, i == int64(5), i != "s")
	return s
}

func u0724() string {
	c := make(chan error, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- nil:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0725() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'z'-1, lib.Cs+lib.Cs, mid.Twice, lib.C8
	p.FF32 = 1
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0726() string {
	m := map[string]float32{"a": lib.Ci, "b": mid.Twice}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0727() string {
	c := make(chan lib.Dur, 3)
	c <- lib.Sec + 1
	c <- mid.MSec + 1
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0728() string {
	x8 := byte(8)
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = x8, "lit", mid.MSec+1, lib.P{1, 2}
	p.FF32 = lib.Ci + 1
	p.FU16 += 'z'
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0729() string {
	c := make(chan int16, 3)
	c <- 1 << 9
	c <- 3
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0730() string {
	a := [...]int{2: lib.Ci, 1 << 3, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0731() string {
	xs := lib.Str("xs")
	f := func() (r any) {
		r = xs
		return
	}
	s := lib.Sh(f())
	return s
}

func u0732() string {
	var v int8 = -(lib.Ci)
	s := fmt.Sprint(v == 1, v != -2, v < -(lib.Ci), lib.Ci >= v)
	return s
}

func u0733() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = ^0&0x7f, "lit", lib.Sec, lib.Cb && true
	p.FF32 = lib.Ci / 5
	p.FU16 += mid.Twice
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0734() string {
	r := lib.P2{lib.Ci, "a" + ("b" + "c"), lib.Ci, lib.Cr + 1, lib.Cf * 2}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0735() string {
	xi := 11
	f := func() (fmt.Stringer, int64) { return lib.N(1), int64(xi) }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0736() string {
	c := make(chan uint16, 2)
	var out chan<- uint16 = c
	out <- 'a' + 1
	go func() { out <- 'a' + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0737() string {
	a := []int64{5, -3}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0738() string {
	var v any = 1 << 3
	var i any = 2i
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.C8)
	return s
}

func u0739() string {
	f := func() any { return len(lib.Cs) + 1 }
	g := func() int { return lib.Cr - 'a' }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0740() string {
	c := make(chan lib.Str, 2)
	var out chan<- lib.Str = c
	out <- ("a" + "b")
	go func() { out <- mid.Greeting }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0741() string {
	f := func(k bool) uint32 {
		if k {
			return 1<<31 + 1
		}
		return lib.Ci
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0743() string {
	m := map[int8]int32{1: 1 << 3}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0744() string {
	a := []int16{lib.Ci, 'a' + 1, lib.Ci + 1, 'q'}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0745() string {
	xs := lib.Str("xs")
	rs := []lib.P2{{1 << 3, ("lit"), (5), nil, mid.Twice}, {A: 0x7f, X: struct{}{}}, {S: xs, D: 1 << 3}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0746() string {
	a := [...]any{2: lib.Ci + lib.Cf, 'a' + 1, 0: int64(5)}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0747() string {
	f := func() any { return 'a' + 1 }
	g := func() uint8 { return 'a' + 1 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0748() string {
	f := func() any { return 2.5 * 2 }
	s := lib.Sh(f())
	return s
}

func u0749() string {
	a := []any{lib.Cs}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0750() string {
	var v uint64
	v = lib.Ci
	w := []uint64{v, lib.Ci}
	w = append(w, 'a'+1, lib.Ci)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0751() string {
	c := make(chan float32)
	go func() {
		c <- 1 << 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0752() string {
	var i any = int(mid.Twice)
	s := fmt.Sprint(i == lib.Ci+1, i == int(1<<3), i != mid.MSec)
	return s
}

func u0753() string {
	var i any = int64(5)
	s := "other"
	switch i {
	case 3:
		s = "first"
	case uint64(1<<63 + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0754() string {
	var i any = lib.Str(`raw`)
	s := fmt.Sprint(i == mid.Word, i == lib.Str(mid.Word+"s"), i != mid.Twice+1)
	return s
}

func u0755() string {
	r := lib.Rec{FF: lib.Cf * 2}
	s := lib.Sh(r.FF)
	return s
}

func u0756() string {
	m := map[string]rune{"a": -(-65), "b": 'a' * 1}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0757() string {
	var v int8 = 'a' + 1
	var i any = 1.0
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 1<<3)
	return s
}

func u0758() string {
	var v int8 = lib.Ci + 1
	s := fmt.Sprint(v == lib.Ci, v != 'a', v < 1, 1<<3 >= v)
	return s
}

func u0759() string {
	m := map[int32]int8{lib.Ci: 1}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0760() string {
	xi := 11
	f := func(k bool) lib.B {
		if k {
			return lib.B(xi > 3)
		}
		return true
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0761() string {
	m := map[uint16]lib.Str{mid.Twice: "a" + lib.Cs}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0762() string {
	f := func() (r int64) {
		r = lib.Cf * 2
		return
	}
	s := lib.Sh(f())
	return s
}

func u0763() string {
	a := [3]int16{lib.Ci, lib.Ci + 1, -300}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0764() string {
	f := func() any { return lib.Str("c") }
	g := func() lib.Str { return mid.Greeting }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0765() string {
	var v uint16 = 1 << 15
	var i any = lib.Cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == mid.Twice)
	return s
}

func u0766() string {
	var v rune = 'a' + lib.Ci
	var i any = mid.Greeting
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == 'r')
	return s
}

func u0767() string {
	a := [...]uint16{2: lib.Ci + 1, 'a' + 1, 0: lib.Ci + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0768() string {
	f := func(v uint8, w ...uint8) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci + 1)
	return s
}

func u0769() string {
	f := func() string { return string(mid.Greeting) }
	s := lib.Sh(f())
	return s
}

func u0770() string {
	c := make(chan uint32)
	go func() {
		c <- 1<<31 + 1
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0771() string {
	var v int16
	v = lib.Ci + 1
	w := []int16{v, 1 << 9}
	w = append(w, lib.Ci+1, 'a'+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0772() string {
	xp := lib.P{3, 4}
	f := func(k bool) any {
		if k {
			return xp
		}
		return 1 < 2
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0773() string {
	x32 := float32(0.5)
	a := [...]float32{2: lib.Cf, (0.5), 0: x32}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0774() string {
	var i any = mid.Letter + 1
	s := fmt.Sprint(i == mid.Greeting, i != lib.Cs, 2.5*2 == i)
	return s
}

func u0775() string {
	m := map[string][]lib.B{"k": {true, false}}
	a := [2][2]float32{{'a' + 1, lib.Ci}, {1: mid.Twice}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0776() string {
	m := map[string][]rune{"k": {65, lib.Cr}}
	a := [2][2]complex64{{1, 1 + 2i}, {1: lib.Cf * 2}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0777() string {
	x8 := byte(8)
	m := map[int8]uint8{-(lib.Ci): x8}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0778() string {
	xd := lib.Dur(3)
	c := make(chan lib.Dur, 3)
	c <- 1 << 3
	c <- xd
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0779() string {
	f := func() rune { return 'a' + 1 }
	s := lib.Sh(f())
	return s
}

func u0780() string {
	f := func(k bool) uint16 {
		if k {
			return mid.Twice
		}
		return lib.Ci + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0781() string {
	m := map[int8]float64{'a' + 1: 1e3}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0782() string {
	xi := 11
	xstr := "xstr"
	m := map[string][]int{"k": {len(xstr), xi}}
	a := [2][2]int8{{lib.Ci + 1, 1}, {1: 'a'}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0783() string {
	var i any = lib.B(1 < 2)
	s := fmt.Sprint(i == (true), i == lib.B(!mid.Flag), i != mid.Greeting)
	return s
}

func u0784() string {
	c := make(chan rune)
	go func() {
		c <- 'a' + lib.Ci
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0785() string {
	c := make(chan lib.B)
	go func() {
		c <- mid.Twice > 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0786() string {
	f := func(k bool) uint32 {
		if k {
			return 'a' + 1
		}
		return lib.Cr * 2
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0787() string {
	a := []float32{-lib.Cf, mid.Twice, -lib.Cf}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0788() string {
	var v float32
	v = (0.5)
	w := []float32{v, 1 / 2.0}
	w = append(w, 1, lib.Ci+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0789() string {
	f := func(k bool) uint64 {
		if k {
			return 3
		}
		return lib.Ci + 1
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0790() string {
	xs := lib.Str("xs")
	m := map[string]any{"a": lib.N(2), "b": xs}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0791() string {
	f := func(v float32, w ...float64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f((0.5))
	return s
}

func u0792() string {
	var v int16
	v = -300
	w := []int16{v, lib.Cr * 2}
	w = append(w, 'a'+1, -300)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0793() string {
	fn := func() int { return 9 }
	c := make(chan func() int)
	go func() {
		c <- fn
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0794() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == xn, st != nil, err == nil, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0795() string {
	f := func() (uint64, int16) { return lib.Cr * 2, 3 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0797() string {
	a := [...]uint32{2: lib.Cr * 2, 'a' + 1, 0: 1 << 31}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0798() string {
	f := func() (a *int, b uint32, err error) {
		return nil, lib.Ci, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0799() string {
	var i any = 1 + 2i
	s := fmt.Sprint(i == 7/2.0, i != true, "s" == i)
	return s
}

func u0800() string {
	r := lib.P2{'a' + 1, lib.Cs, mid.MSec, 1 < 2, lib.Ci / 5}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0801() string {
	xi := 11
	f := func() (a lib.B, b uint8, err error) {
		return lib.B(xi > 3), lib.C8, nil
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0802() string {
	c := make(chan error, 2)
	var out chan<- error = c
	out <- nil
	go func() { out <- nil }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0803() string {
	f := func() int8 { return lib.Ci }
	s := lib.Sh(f())
	return s
}

func u0804() string {
	f := func() (r int8) {
		r = lib.Ci
		return
	}
	s := lib.Sh(f())
	return s
}

func u0805() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == xn, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0806() string {
	m := map[string][]uint16{"k": {lib.Cr * 2, 'z'}}
	a := [2][2]int{{lib.Ci, 'r'}, {1: 'a' + 1}}
	s := lib.Sh(m["k"][0]) + " " + lib.Sh(m["k"][1]) + " " + lib.Sh(a[0][0]) + " " + lib.Sh(a[0][1]) + " " + lib.Sh(a[1][0]) + " " + lib.Sh(a[1][1])
	return s
}

func u0807() string {
	var i any = 1 << 3
	s := "other"
	switch i {
	case 3:
		s = "first"
	case int32('q'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0808() string {
	a := [3]lib.Str{lib.Str("c"), "x" + lib.Cst, lib.Str("c")}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0809() string {
	xs := lib.Str("xs")
	var i any = lib.Cr + 1
	s := fmt.Sprint(i == mid.MSec, i != xs, mid.Letter == i)
	return s
}

func u0810() string {
	f := func(v int32, w ...int16) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci+1, 'a'+1, 1<<9, 1<<9)
	return s
}

func u0811() string {
	f := func(v int, w ...float64) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Ci + 1)
	return s
}

func u0812() string {
	xr := 'x'
	f := func() (uint32, int32) { return 1 << 31, xr }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0813() string {
	f := func() lib.Str { return "a" + "b" }
	s := lib.Sh(f())
	return s
}

func u0814() string {
	xi := 11
	a := [...]byte{2: 'z' - 1, byte(xi), 0: 'a'}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0815() string {
	a := [3]string{"a" + "b" + "c", mid.Word + "s", ("lit")}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0816() string {
	c := make(chan int, 3)
	c <- lib.Ci + 1
	c <- mid.Twice * 2
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0817() string {
	m := map[string]int64{"a": -(lib.Ci), "b": 2.0}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0818() string {
	a := [3]int16{-300, lib.Ci + 1, lib.Ci + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0819() string {
	f := func() (int8, uint16) { return lib.Ci, 1<<15 + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0820() string {
	var i any = int16(-300)
	s := fmt.Sprint(i == 'q', i == int16(lib.Cr*2), i != lib.Ci)
	return s
}

func u0821() string {
	xr := 'x'
	var v int32 = 'a' + 1
	var i any = "a" + lib.Cs
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == xr)
	return s
}

func u0822() string {
	f := func() any { return -300 }
	g := func() int16 { return lib.Cr * 2 }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0823() string {
	n := 5
	pn := &n
	m := map[string]*int{"a": pn, "b": nil}
	s := lib.Sh(m["a"]) + " " + lib.Sh(m["b"]) + " " + lib.Sh(m["none"])
	return s
}

func u0824() string {
	c := make(chan uint64)
	go func() {
		c <- 3
		close(c)
	}()
	s := ""
	for v := range c {
		s += lib.Sh(v)
	}
	return s
}

func u0825() string {
	var i any = mid.Letter
	s := fmt.Sprint(i == lib.Cb && true, i != 'a'+1, mid.MSec+1 == i)
	return s
}

func u0826() string {
	c := make(chan uint64, 2)
	var out chan<- uint64 = c
	out <- lib.Ci
	go func() { out <- lib.Ci }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0827() string {
	r := lib.P2{-(-1), "a" + "b", mid.MSec + 1, lib.Ci + lib.Cf, 1 / 2.0}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0828() string {
	f := func(k bool) string {
		if k {
			return lib.Cs
		}
		return mid.Word + "s"
	}
	s := lib.Sh(f(true)) + " " + lib.Sh(f(false))
	return s
}

func u0829() string {
	f := func() (lib.Str, int8) { return "lit", lib.Ci + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0830() string {
	f := func() int64 { return 1 << 40 }
	s := lib.Sh(f())
	return s
}

func u0831() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0832() string {
	f := func() (uint64, uint32) { return lib.Ci, lib.Ci + 1 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0833() string {
	f := func() (rune, int8) { return 'a' * 1, 1 << 3 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0834() string {
	xr := 'x'
	var i any = lib.Ci + lib.Cf
	s := "other"
	switch i {
	case xr:
		s = "first"
	case int32(lib.Ci + 1):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0835() string {
	xp := lib.P{3, 4}
	rs := []lib.P2{{+7, lib.Str("c"), lib.Ci, xp, lib.Ci}, {A: +7, X: "a" + lib.Cs}, {S: `raw` + "b", D: mid.MSec + 1}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0836() string {
	c := make(chan lib.Str, 3)
	c <- lib.Cs
	c <- mid.Word
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0837() string {
	f := func() (rune, int8) { return lib.Cr, -(lib.Ci) }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0838() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = nil
	s := fmt.Sprint(st == lib.N(1), st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0839() string {
	a := [...]int16{2: lib.Ci, lib.Ci + 1, 0: lib.Cr * 2}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0840() string {
	rs := []lib.P2{{7, "a" + ("b" + "c"), 1 << 3, mid.Flag, 'a' + 1}, {A: 7.0, X: len(lib.Cs)}, {S: lib.Cst + "x", D: lib.Sec}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0841() string {
	a := []lib.Dur{2 * mid.MSec, 2 * lib.Sec}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0842() string {
	a := [3]int32{'q', 1 << 3, lib.Ci}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0843() string {
	var v uint32
	v = 1 << 31
	w := []uint32{v, 3}
	w = append(w, 'a'+1, 3)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0844() string {
	n := 5
	f := func() any { return &n }
	g := func() *int { return &n }
	s := lib.Sh(f()) + " " + lib.Sh(g()) + " " + lib.Sh(any(g()))
	return s
}

func u0845() string {
	xs := lib.Str("xs")
	a := [...]lib.Str{2: lib.Cst, xs, 0: "a" + "b" + "c"}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0846() string {
	a := [...]uint16{2: 'a' + 1, lib.Ci + 1, 0: 'a' + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0847() string {
	a := [3]int16{'q', lib.Cr * 2, 3}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0848() string {
	f := func() (r string) {
		r = string(rune(65))
		return
	}
	s := lib.Sh(f())
	return s
}

func u0849() string {
	x64 := int64(64)
	var i any = int64(x64)
	s := fmt.Sprint(i == 2.0, i == int64(lib.Ci+1), i != lib.Cf)
	return s
}

func u0850() string {
	var i any = 1 < 2
	s := fmt.Sprint(i == 7/2, i != len(lib.Cs), mid.MSec+1 == i)
	return s
}

func u0851() string {
	var i any = 2i
	s := fmt.Sprint(i == lib.C8, i != int64(5), 1 < 2 == i)
	return s
}

func u0852() string {
	sl := []int{1, 2, 3}
	r := lib.Rec{FSl: sl[:1], FU16: 1 << 15}
	s := lib.Sh(r.FSl) + " " + lib.Sh(r.FU16)
	return s
}

func u0853() string {
	a := [3]int{mid.Twice, mid.Twice, lib.Ci}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0854() string {
	c := make(chan uint64, 3)
	c <- lib.Cr * 2
	c <- 'a' + 1
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0855() string {
	xstr := "xstr"
	a := [3]int{5, len(xstr), len(lib.Cs) + 1}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0856() string {
	x32 := float32(0.5)
	xp := lib.P{3, 4}
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Ci+1, mid.Word, 2*lib.Sec+lib.Ci, xp
	p.FF32 = x32
	p.FU16 += lib.Ci + 1
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0857() string {
	c := make(chan uint16, 2)
	var out chan<- uint16 = c
	out <- 9
	go func() { out <- 1<<15 + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0858() string {
	c := make(chan uint16, 2)
	var out chan<- uint16 = c
	out <- 'z'
	go func() { out <- lib.Ci + 1 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0859() string {
	f := func() (int32, lib.Dur) { return lib.Cr + 1, (5) }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0860() string {
	c := make(chan *int, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- nil:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0861() string {
	rs := []lib.P2{{'a' + 1, lib.Str(mid.Word), (5), 1 < 2, -lib.Cf}, {A: lib.C8, X: mid.MSec + 1}, {S: lib.Str("c"), D: 2*lib.Sec + lib.Ci}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0862() string {
	var st fmt.Stringer = lib.N(1)
	var err error = errors.New("e")
	s := fmt.Sprint(st == nil, st != nil, err == errors.New("e"), err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0863() string {
	var v string = mid.Word
	var i any = lib.Cb && true
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == string(mid.Greeting))
	return s
}

func u0864() string {
	f := func() (int8, byte) { return 'a' + 1, +7 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0865() string {
	xn := lib.N(4)
	xe := errors.New("xe")
	var st fmt.Stringer = xn
	var err error = xe
	s := fmt.Sprint(st == nil, st != nil, err == xe, err != nil, st == lib.N(1), any(st) == any(err))
	return s
}

func u0866() string {
	var i any = lib.Cf
	s := fmt.Sprint(i == lib.Cf, i != struct{}{}, 2.5*2 == i)
	return s
}

func u0867() string {
	xc := complex64(1 + 1i)
	f := func() (r complex64) {
		r = xc
		return
	}
	s := lib.Sh(f())
	return s
}

func u0868() string {
	xr := 'x'
	var v rune
	v = -(-65)
	w := []rune{v, 'a' + lib.Ci}
	w = append(w, xr, lib.Ci+1)
	s := lib.Sh(v)
	for _, x := range w {
		s += " " + lib.Sh(x)
	}
	return s
}

func u0869() string {
	xi := 11
	f := func() (a uint32, b int, err error) {
		return lib.Ci, xi, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0870() string {
	a := [3]int32{3, 3, 1 << 3}
	s := lib.Sh(a[0]) + " " + lib.Sh(a[1]) + " " + lib.Sh(a[2])
	return s
}

func u0871() string {
	xn := lib.N(4)
	f := func(v fmt.Stringer, w ...lib.B) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(xn, 1 < 2)
	return s
}

func u0872() string {
	var i any = 7 / 2
	s := fmt.Sprint(i == mid.MSec+1, i != mid.Letter, lib.P{1, 2} == i)
	return s
}

func u0873() string {
	var v int16 = -300
	s := fmt.Sprint(v == lib.Ci, v != 1<<9, v < lib.Ci+1, lib.Ci+1 >= v)
	return s
}

func u0874() string {
	m := map[lib.B]uint16{!mid.Flag: 1<<15 + 1}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0875() string {
	x32 := float32(0.5)
	f := func() (float32, float32) { return x32, 0.5 }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0876() string {
	var i any = "s"
	s := "other"
	switch i {
	case 3:
		s = "first"
	case int32('q'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0877() string {
	c := make(chan int16, 1)
	s := ""
	for i := 0; i < 2; i++ {
		select {
		case c <- lib.Ci:
			s += "sent "
		default:
			s += "full "
		}
	}
	s += lib.Sh(<-c)
	return s
}

func u0878() string {
	var i any = lib.Ci + 1
	s := "other"
	switch i {
	case lib.Ci / 5:
		s = "first"
	case float64(2.5):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0879() string {
	rs := []lib.P2{{'a' + 'b' - 'a', lib.Cs, (5), 7 / 2, 1 << 3}, {A: mid.Twice + 1, X: lib.Cst}, {S: "lit", D: lib.Ci * 1000}}
	s := ""
	for _, r := range rs {
		s += lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + "|"
	}
	return s
}

func u0880() string {
	xd := lib.Dur(3)
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'a'+1, lib.Cst+"x", xd, "a"+lib.Cs
	p.FF32 = 0.5
	p.FU16 += 1 << 15
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0881() string {
	c := make(chan uint32, 3)
	c <- 'a' + 1
	c <- 1 << 31
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0882() string {
	var v lib.B = true
	var i any = int64(5)
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == (true))
	return s
}

func u0883() string {
	f := func() (float64, int) { return 1, 'r' }
	a, b := f()
	s := lib.Sh(a) + " " + lib.Sh(b)
	return s
}

func u0884() string {
	xp := lib.P{3, 4}
	var i any = 1 + 2i
	s := fmt.Sprint(i == xp, i != lib.Ci, lib.Cb == i)
	return s
}

func u0885() string {
	var v uint64 = 1 << 63
	var i any = 7
	s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == lib.Ci)
	return s
}

func u0886() string {
	mp := map[string]int{"k": 1}
	m := map[any]map[string]int{lib.Str("s"): mp}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0887() string {
	mp := map[string]int{"k": 1}
	r := lib.Rec{FA: mid.Flag, FE: nil, FM: mp, FSl: []int{1, 2}}
	s := lib.Sh(r.FA) + " " + lib.Sh(r.FE) + " " + lib.Sh(r.FM) + " " + lib.Sh(r.FSl)
	return s
}

func u0888() string {
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = 'z'-1, "a"+"b"+"c", 2*lib.Sec+lib.Ci, 1<<3+0.5
	p.FF32 = 1 << 3
	p.FU16 += 'z'
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0889() string {
	x8 := byte(8)
	f := func() (a lib.Dur, b uint8, err error) {
		return mid.MSec + 1, x8, errors.New("e")
	}
	a, b, err := f()
	s := lib.Sh(a) + " " + lib.Sh(b) + " " + lib.Sh(err)
	return s
}

func u0890() string {
	f := func(v rune, w ...lib.Str) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(lib.Cr, mid.Word)
	return s
}

func u0891() string {
	m := map[int8]rune{'a': lib.Cr}
	s := ""
	for k, v := range m {
		s += lib.Sh(k) + "=" + lib.Sh(v)
	}
	return s
}

func u0892() string {
	c := make(chan int16, 2)
	var out chan<- int16 = c
	out <- lib.Cr * 2
	go func() { out <- lib.Cr * 2 }()
	s := lib.Sh(<-c) + " " + lib.Sh(<-c)
	return s
}

func u0893() string {
	a := [...]int{2: mid.Twice, lib.Ci, 0: len(lib.Cs) + 1}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
	return s
}

func u0894() string {
	var i any = int16(lib.Ci)
	s := fmt.Sprint(i == lib.Cr*2, i == int16(1<<9), i != -(1))
	return s
}

func u0895() string {
	var i any = mid.Letter + 1
	s := "other"
	switch i {
	case len(lib.Cs):
		s = "first"
	case byte('a'):
		s = "second"
	case nil:
		s = "nil"
	}
	return s
}

func u0896() string {
	r := lib.P2{1 << lib.Ci >> 10, `raw`, lib.Sec + 1, lib.Cb && true, 'a' + 1}
	s := lib.Sh(r.A) + " " + lib.Sh(r.S) + " " + lib.Sh(r.D) + " " + lib.Sh(r.X) + " " + lib.Sh(r.F)
	return s
}

func u0897() string {
	xn := lib.N(4)
	f := func(v fmt.Stringer, w ...int16) string {
		s := lib.Sh(v)
		for _, x := range w {
			s += " " + lib.Sh(x)
		}
		return s
	}
	s := f(xn, lib.Cr*2, lib.Ci, 3)
	return s
}

func u0898() string {
	xc := complex64(1 + 1i)
	var i any = complex64('a' + 1)
	s := fmt.Sprint(i == xc, i == complex64(1), i != lib.Ci)
	return s
}

func u0899() string {
	n := 5
	pn := &n
	var p *lib.Rec = &lib.Rec{}
	p.F8, p.FS, p.FD, p.FA = lib.Cf*2, "", mid.Twice, pn
	p.FF32 = lib.Ci
	p.FU16 += lib.Cr * 2
	s := lib.Sh(p.F8) + " " + lib.Sh(p.FS) + " " + lib.Sh(p.FD) + " " + lib.Sh(p.FA) + " " + lib.Sh(p.FF32) + " " + lib.Sh(p.FU16)
	return s
}

func u0900() string {
	a := [...]uint32{2: 3, 1<<31 + 1, 0: 1 << 31}
	s := fmt.Sprint(len(a))
	for _, v := range a {
		s += " " + lib.Sh(v)
	}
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
	show(730, u0730)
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
