// Generated: the units of one package, with its types in two others.
package main

import (
	"errors"
	"fmt"

	"xcalls1/lib"
	"xcalls1/mid"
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
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Ms("lit", "a"+"b")
		p.ID = 2
	}()
	return join(sb)
}

func u0002() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		g.M('a' + 1)
		g.ID = 2
	}()
	return join(sb)
}

func u0003() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, 'a'|1, lib.Ci+1)
	}()
	return join(sb)
}

func u0004() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Msl(sl[:1])
		e.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0005() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Msl([]int{1, 2}, sl, []int{1, 2})
		h.t.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0006() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfix(^0&0x7f, lib.Cs, lib.Cs == "cs", lib.Ci/5, lib.Cf)
	}()
	return join(sb)
}

func u0007() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		lib.T.Marr(t, [2]byte{1, 2}, [...]byte{3, 4})
		t.ID = 2
	}()
	return join(sb)
}

func u0008() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		defer lib.MkT(1, &sb, nil).Mst(xp, xp)
		xp.X = 99
	}()
	return join(sb)
}

func u0009() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Many(lib.Cb && true, -(1))
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0010() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mfn(func() int { return xi }, nil)
		e.ID = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0011() string {
	var sb []string
	func() {
		xn := lib.N(4)
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mif(nil, xn, lib.N(1), lib.N(1))
		p.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0012() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Msl
		f([]int{1, 2})
		t.ID = 2
	}()
	return join(sb)
}

func u0013() string {
	var sb []string
	func() {
		lib.T{ID: 1, Log: &sb, D: nil}.Ms(("lit"), lib.Str(mid.Word), ("a" + "b"), "a"+"b")
	}()
	return join(sb)
}

func u0014() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mm(map[string]int{"a": 1}, mp, map[string]int{"a": 1}, mp)
		ts[1].ID = 2
		k = 0
		mp["k"] = 99
	}()
	return join(sb)
}

func u0015() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mb()
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0016() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := lib.B(true)
		n := 5
		pn := &n
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.M17
		go f(-(lib.Ci), lib.C8, 'a'+1, lib.Ci, 1<<3, 3, lib.Ci, lib.Cr*2, (0.5), 1<<3+0.5, "a"+lib.Cs, xb, lib.Ci+1, ('a' + 1), lib.Sec+1, mid.MSec+1, pn)
		t.ID = 2
		xb = !xb
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0017() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mbool(lib.Cb && true)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0018() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, `raw`)
		xs = "changed"
	}()
	return join(sb)
}

func u0019() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mdur
		go f(2*lib.Sec, mid.Twice)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0020() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mm(map[string]int{"a": 1})
	}()
	return join(sb)
}

func u0021() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mcx
		defer f(xc, lib.Cf*2, lib.Ci+1)
		t.ID = 2
		xc = 9
	}()
	return join(sb)
}

func u0022() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		go lib.MkT(1, &sb, d).Mp(&n, nil, &n)
		<-d
	}()
	return join(sb)
}

func u0023() string {
	var sb []string
	func() {
		xc := complex64(1 + 1i)
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Mcx(xc, lib.Cf*2, xc)
		p.ID = 2
		xc = 9
	}()
	return join(sb)
}

func u0024() string {
	var sb []string
	func() {
		xb := lib.B(true)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mbool(!true, 1 < 2, lib.Cs == "cs", !lib.Cb, xb)
		e.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0025() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(1/2.0, 1/2.0, mid.Twice, float64(x32))
		g.ID = 2
		x32 = 99
	}()
	return join(sb)
}

func u0026() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Merr
		go f(nil, xe, nil, errors.New("e"))
		t.ID = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0027() string {
	var sb []string
	func() {
		xi := 11
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(lib.Cr, "a"+"b"+"c", lib.B(xi > 3), float64(x32), lib.Ci+lib.Cf)
		t.ID = 2
		xi = 99
		x32 = 99
	}()
	return join(sb)
}

func u0028() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mstr(mid.Word+"s", lib.Cs+"?", string(mid.Greeting), mid.Word+"s", mid.Word+"s")
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0029() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mst(lib.P{X: 1}, lib.P{})
		p.ID = 2
	}()
	return join(sb)
}

func u0030() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(lib.Ci+1, ^0&0x7f)
		t.ID = 2
	}()
	return join(sb)
}

func u0031() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Many(lib.Str("s"), lib.Cst, nil)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0032() string {
	var sb []string
	func() {
		n := 5
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mmix(lib.C8, mid.Word, true, 1/2.0, &n, lib.Sec*2, lib.Cr*2, 'z', lib.Ci+1)
		p.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0033() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mbool(!lib.Cb, lib.Cb, !true)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0034() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, "a"+("b"+"c"))
		xs = "changed"
	}()
	return join(sb)
}

func u0035() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mif()
	}()
	return join(sb)
}

func u0036() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0037() string {
	var sb []string
	func() {
		xi := 11
		defer lib.Cst.Rec(&sb, nil, byte(xi))
		xi = 99
	}()
	return join(sb)
}

func u0038() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mcx(1, 1+2i, 1)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0039() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mmix3(9, lib.Str(mid.Word), lib.Ci > 3)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0040() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Cr + 1)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0041() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xs := lib.Str("xs")
		n := 5
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mmix(9, xs, lib.B(xi > 3), 0.5, &n, true, lib.Cr*2)
		h.t.ID = 2
		xi = 99
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0042() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.M16v(-2, x8, 3, mid.Twice, lib.Ci, lib.Ci, mid.Twice<<2, 'a'+1, lib.Ci, lib.Cf, lib.Cst+"x", !mid.Flag, -(-65), +7, 1<<3, 'z', 'a'+1, lib.Cr*2)
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0043() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Marr(t)
		t.ID = 2
	}()
	return join(sb)
}

func u0044() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mi(xi, mid.Twice<<2, 2.0, 1<<40+1)
		h.t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0045() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Many()
		e.T.ID = 2
	}()
	return join(sb)
}

func u0046() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, lib.Ci)
	}()
	return join(sb)
}

func u0047() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mm(t, mp)
		t.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0048() string {
	var sb []string
	func() {
		n := 5
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mp(&n, nil)
		n = 99
	}()
	return join(sb)
}

func u0049() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		t.ID = 2
	}()
	return join(sb)
}

func u0050() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.M16v(1<<3, 'a'+1, -300, 9, 3, lib.Ci, lib.Ci+1, 1<<63+1, 0.5, 1<<3, "a"+"b"+"c", lib.Cs == "cs", 'a'+lib.Ci, lib.Ci+1, 5, mid.Twice)
		e.ID = 2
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
		go lib.T{ID: 1, Log: &sb, D: d}.Many(pn, lib.C8, lib.Ci+1, mid.MSec)
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0052() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mcx(lib.Ci+2i, 2i, lib.Ci+2i)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0053() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, ("a" + "b"))
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0054() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.MSec, lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0055() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Ci > 3, lib.Cb && true)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0056() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M((2.5), lib.Ci+lib.Cf, 'a')
		g.ID = 2
	}()
	return join(sb)
}

func u0057() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Merr(xe, xe, nil, xe)
		p.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0058() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mst()
		e.ID = 2
	}()
	return join(sb)
}

func u0059() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mbool(1 < 2, lib.Ci > 3, !lib.Cb)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0060() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Merr(nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0061() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mbool(lib.Cs == "cs", lib.Cs == "cs")
		t.ID = 2
	}()
	return join(sb)
}

func u0062() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(xd, xd)
		g.ID = 2
		xd = 99
	}()
	return join(sb)
}

func u0063() string {
	var sb []string
	func() {
		x8 := byte(8)
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mmix
		defer f(lib.C8, "lit", lib.Cs == "cs", x32, nil, x8, 1<<15, 9, lib.Cr*2)
		t.ID = 2
		x8 = 99
		x32 = 99
	}()
	return join(sb)
}

func u0064() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Many(lib.N(2), lib.Cs, mid.Twice+1)
		p.ID = 2
	}()
	return join(sb)
}

func u0065() string {
	var sb []string
	func() {
		xf := 2.25
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.M16v(1, 'a'+1, 'a'+1, 1<<15, 'a'+1, lib.Ci, lib.Cr*2, 'a'+1, 1<<3, xf, mid.Word, !true, mid.Twice, 0x7f, -lib.Sec, 1<<15+1, lib.Ci+1)
		t.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0066() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xi := 11
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mmix3(x8, lib.Cs, lib.B(xi > 3))
		e.ID = 2
		x8 = 99
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0067() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").Rec(&sb, d, 1<<3)
		<-d
	}()
	return join(sb)
}

func u0068() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mb(lib.Bytes3())
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0069() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		n := 5
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.M17(-(lib.Ci), x8, 1<<9, 'a'+1, 'a'+1, 3, 4.0/2, lib.Cr*2, -lib.Cf, 'a'+1.5, lib.Cst, mid.Twice > 3, lib.Ci+1, 1<<lib.Ci>>10, 2*lib.Sec, 'r', &n)
		h.t.ID = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0070() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mcx(1<<3, xc, 1<<3)
		e.ID = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0071() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mmix3(x8, "", false)
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0072() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mst(xp, lib.P{})
		e.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0073() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mfn(func() int { return 3 })
		<-d
	}()
	return join(sb)
}

func u0074() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mstr
		f("a"+"b"+"c", "a"+"b", "a"+"b"+"c")
		t.ID = 2
	}()
	return join(sb)
}

func u0075() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mm(nil, nil)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0076() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mcx(2i)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0077() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mfn()
		t.ID = 2
	}()
	return join(sb)
}

func u0078() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mp(t, pn, pn, &n)
		t.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0079() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mdur(xd, 5)
		p.ID = 2
		xd = 99
	}()
	return join(sb)
}

func u0080() string {
	var sb []string
	func() {
		xi := 11
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.M16v
		f(1<<3, 'a'+1, 3, lib.Cr*2, 3, 3, int64(xi), lib.Ci, lib.Ci, 2.5, "a"+"b"+"c", lib.Cb, ('r'), lib.Cf*2, lib.Ci+1, lib.Ci, 'a'+1, 1<<15, lib.Ci)
		t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0081() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mrune('a'+1, ('r'))
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0082() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mstr(("lit"), lib.Cs+"?", mid.Word)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0083() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Merr(errors.New("e"))
		e.ID = 2
	}()
	return join(sb)
}

func u0084() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, (7), ^0&0x7f, 1+lib.C8)
	}()
	return join(sb)
}

func u0085() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Mb(lib.Ci % 5)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0086() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr("x"+lib.Cst, lib.Cs, ("lit"), ("lit"), lib.Cs)
		e.ID = 2
	}()
	return join(sb)
}

func u0087() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mf(mid.Twice, lib.Ci+lib.Cf)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0088() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb('a'+lib.Ci, 'a'+1, 'z'-1, 0x7f)
		t.ID = 2
	}()
	return join(sb)
}

func u0089() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		e.Mcx('a'+1, 'a'+1, lib.Cf*2)
		e.ID = 2
	}()
	return join(sb)
}

func u0090() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		i64s := []int64{7, 8}
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mi(len(xstr), i64s...)
		h.t.ID = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0091() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mi
		go f('a' + 1)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0092() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, "a"+("b"+"c"), `raw`)
		xs = "changed"
	}()
	return join(sb)
}

func u0093() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		g.M(lib.Cf*2, 4.0/2)
		g.ID = 2
	}()
	return join(sb)
}

func u0094() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		g.M(lib.Cf*2, lib.Ci*2)
		g.ID = 2
	}()
	return join(sb)
}

func u0095() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Mp(nil)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0096() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mm(nil)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0097() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xb := lib.B(true)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.M16v(lib.Ci, 'a'+1, 1<<9, 9, lib.Ci, lib.Ci, 1<<40, 1<<63+1, 1/2.0, (2.5), "a"+"b", xb, 1<<3, x8, mid.Twice, mid.Twice)
		e.ID = 2
		x8 = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0098() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mb(byte(xi), lib.Cr)
		e.T.ID = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0099() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		e.Marr([...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
		e.ID = 2
	}()
	return join(sb)
}

func u0100() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		t.Mm(mp, nil)
		t.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0101() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		t.Mrune(-(-65), mid.Letter)
		t.ID = 2
	}()
	return join(sb)
}

func u0102() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		ts[k].Mrune(lib.Cr, mid.Letter+1, ('r'))
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0103() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mif(lib.N(1))
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0104() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		go lib.MkT(1, &sb, d).Mi(len(xstr), 1<<40, 1<<40, mid.Twice<<2)
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0105() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M('a' + 1)
		g.ID = 2
	}()
	return join(sb)
}

func u0106() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0107() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mif(lib.N(1))
	}()
	return join(sb)
}

func u0108() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.Greeting)
		g.ID = 2
	}()
	return join(sb)
}

func u0109() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer lib.Str("lit").RecS(&sb, nil, xs, lib.Str(mid.Word), `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0110() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many(nil, (7), 2.5, "s")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0111() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.M17('a', 1<<3, 1<<9, 'z', lib.Ci, 1<<31+1, 5, 1<<63+1, lib.Cf, 1<<3+0.5, "a"+"b"+"c", lib.Cb, mid.Letter, 7, mid.MSec, lib.Ci+1, pn)
		e.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0112() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(1)
		g.ID = 2
	}()
	return join(sb)
}

func u0113() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mmix3(lib.Mix3())
		h.t.ID = 2
	}()
	return join(sb)
}

func u0114() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mdur
		go f(lib.Ci, 1<<3, mid.MSec, 1<<3)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0115() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: d}
		go g.M(1<<3 + 0.5)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0116() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Msl([]int{1, 2}, nil, nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0117() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		g.M(lib.Str(mid.Word))
		g.ID = 2
	}()
	return join(sb)
}

func u0118() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Many((7), lib.Cb && true)
		e.ID = 2
	}()
	return join(sb)
}

func u0119() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mif()
	}()
	return join(sb)
}

func u0120() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mp(nil, nil, pn)
		p.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0121() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mi(lib.Ci + 1)
		t.ID = 2
	}()
	return join(sb)
}

func u0122() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).M17(1, lib.C8, -300, lib.Ci+1, 'a'+1, 1<<31+1, 5, lib.Ci+1, mid.Twice, 1/2.0, lib.Cst+"x", lib.Cb, 65, ^0&0x7f, lib.Ci*1000, 7/2.0, pn)
		p.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0123() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Ci + 1)
		g.ID = 2
	}()
	return join(sb)
}

func u0124() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Merr()
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0125() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, `raw`)
		<-d
	}()
	return join(sb)
}

func u0126() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfix(7/2, lib.Cs+"!", 1 < 2, lib.Cf, 'a'+1)
		e.ID = 2
	}()
	return join(sb)
}

func u0127() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Sec, 1<<3, lib.Ci*1000)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0128() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mstr("a"+"b"+"c", "a"+"b"+"c", "a"+"b"+"c")
	}()
	return join(sb)
}

func u0129() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mdur(1<<3, xd, 2*lib.Sec)
		t.ID = 2
		xd = 99
	}()
	return join(sb)
}

func u0130() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mmix3(lib.Mix3())
		e.ID = 2
	}()
	return join(sb)
}

func u0131() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mdur(2*lib.Sec+lib.Ci, 2*lib.Sec+lib.Ci)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0132() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mf(lib.Ci + 1)
		e.ID = 2
	}()
	return join(sb)
}

func u0133() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Merr(xe, xe, errors.New("e"), xe)
		e.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0134() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: d}
		go g.M(1<<lib.Ci>>10, 7.0, 7/2)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0135() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go lib.Cst.Rec(&sb, d, byte(xi))
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0136() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Mp(nil, &n, pn)
		ts[0].ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0137() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Many(1+2i, 1<<3, 7)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0138() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M(-(lib.Ci), lib.Cr*2, 'a'+1)
		g.ID = 2
	}()
	return join(sb)
}

func u0139() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Cs+"!", xs, "a"+lib.Cs)
		g.ID = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0140() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mrune('r', 'a'*1)
		e.ID = 2
	}()
	return join(sb)
}

func u0141() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := lib.Dur(3)
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mdur(mid.MSec, xd, 2*lib.Sec+lib.Ci)
		p.ID = 2
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0142() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Ms(mid.Word, "x"+lib.Cst, lib.Cs)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0143() string {
	var sb []string
	func() {
		xr := 'x'
		n := 5
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.M17(lib.Ci+1, lib.Ci+1, 'a'+1, 'z', xr, lib.Cr*2, 'a'+1, 3, 0.5, 1, "a"+"b", mid.Twice > 3, mid.Letter+1, 0x7f, lib.Ci*1000, []int{1}, &n)
		e.ID = 2
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0144() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Merr(xe)
		ts[0].ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0145() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mp(t, nil)
		t.ID = 2
	}()
	return join(sb)
}

func u0146() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := lib.N(4)
		go lib.T{ID: 1, Log: &sb, D: d}.Mif(xn, lib.N(1))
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
		go lib.T{ID: 1, Log: &sb, D: d}.Msl([]int{1, 2}, sl[:1], sl[:1], []int{1, 2})
		<-d
	}()
	return join(sb)
}

func u0148() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Merr(nil, xe)
		ts[1].ID = 2
		k = 0
		xe = nil
	}()
	return join(sb)
}

func u0149() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mmix3(lib.Ci, `raw`, !mid.Flag)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0150() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		xb := lib.B(true)
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mmix3(x8, "x"+lib.Cst, xb)
		t.ID = 2
		x8 = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0151() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mfix(lib.Cf*2, "a"+("b"+"c"), 1 < 2 || lib.Cb, (2.5), lib.Ci+lib.Cf)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0152() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mi
		for i := 0; i < 2; i++ {
			defer f(mid.Twice * 2)
		}
		t.ID = 2
	}()
	return join(sb)
}

func u0153() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfix(mid.Twice+1, "a"+"b"+"c", (true), 1, len(lib.Cs))
		e.ID = 2
	}()
	return join(sb)
}

func u0154() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Ms(lib.Cst + "x")
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0155() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Msl([]int{1, 2}, nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0156() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mbool(lib.Cb && true, (true), false)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0157() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Marr([2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2}, [2]byte{1, 2})
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0158() string {
	var sb []string
	func() {
		xn := lib.N(4)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mif(lib.N(1), xn)
		e.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0159() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, `raw`, `raw`, "a"+lib.Cs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0160() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mp()
		<-d
	}()
	return join(sb)
}

func u0161() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms("a"+"b"+"c", "x"+lib.Cst, "a"+("b"+"c"))
		t.ID = 2
	}()
	return join(sb)
}

func u0162() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, ("a" + "b"), mid.Word)
		<-d
	}()
	return join(sb)
}

func u0163() string {
	var sb []string
	func() {
		xi := 11
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mbool(!mid.Flag, lib.B(xi > 3))
		p.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0164() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0165() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Marr([...]byte{3, 4})
	}()
	return join(sb)
}

func u0166() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xn := lib.N(4)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mif(nil, xn)
		e.ID = 2
		xn = 99
		<-d
	}()
	return join(sb)
}

func u0167() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Msl(sl[:1], sl[:1])
		ts[0].ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0168() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.M17(lib.Ci+1, 9, lib.Cr*2, 1<<15, lib.Cr+1, 3, 2.0, 1<<63+1, 1<<3, lib.Ci+1, "a"+lib.Cs, !lib.Cb, 65, 1<<3, 2*lib.Sec, 'r', nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0169() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M16v(1<<3, x8, 1<<9, 1<<15+1, 1<<3, 'a'+1, -3, 1<<63, -lib.Cf, mid.Twice/5, lib.Str(mid.Word), false, mid.Twice, 'a'+'b'-'a', mid.Twice, 'a'+1, lib.Ci)
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0170() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mp(nil, &n, pn)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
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
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mfn(t, func() int { return 3 }, func() int { return xi }, nil, func() int { return 3 })
		t.ID = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0172() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mf(0.5, lib.Ci, 1/2.0)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0173() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, ("lit"), lib.Str(mid.Word))
		xs = "changed"
	}()
	return join(sb)
}

func u0174() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mdur(mid.Twice, xd)
		xd = 99
	}()
	return join(sb)
}

func u0175() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Ms(mid.Greeting + "!")
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0176() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mdur(lib.Ci+1, 5)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0177() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, "")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0178() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mrune
		defer f(('r'), 'a'+lib.Ci)
		t.ID = 2
	}()
	return join(sb)
}

func u0179() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mrune(mid.Letter+1, mid.Twice, 'r')
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0180() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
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
		x8 := byte(8)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.M16v(-(lib.Ci), x8, 1<<9, lib.Ci, 'a'+1, 3, 'a'+1, 3, -lib.Cf, (2.5), "lit", mid.Flag, 1<<3, -(-1), mid.MSec+1, lib.Ci)
		e.ID = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0182() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mstr(lib.Cst, "lit", "a"+"b", string(rune(65)))
		<-d
	}()
	return join(sb)
}

func u0183() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Cf*2, 'a')
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0184() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		defer lib.MkT(1, &sb, nil).Msl(sl)
		sl[0] = 99
	}()
	return join(sb)
}

func u0185() string {
	var sb []string
	func() {
		lib.Str("lit").RecS(&sb, nil, mid.Word)
	}()
	return join(sb)
}

func u0186() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mst(lib.P{1, 2})
		p.ID = 2
	}()
	return join(sb)
}

func u0187() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mbool(!true, 1 < 2 || lib.Cb, (true), true, lib.Cb && true)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0188() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		m["k"].Mfix(1+lib.C8, lib.Cst, !lib.Cb, lib.Ci, mid.Letter)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0189() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mm()
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0190() string {
	var sb []string
	func() {
		xn := lib.N(4)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mif
		defer f(xn, lib.N(1), xn)
		t.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0191() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		(*p).Msl(sl[:1])
		p.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0192() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.M17('a'+1, 9, 3, 1<<15+1, 'q', lib.Cr*2, 'r', lib.Ci, 1, 1, lib.Str(mid.Word), 1 < 2, -(-65), 7.0, 'a'+1, []int{1}, pn)
		e.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0193() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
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
		xs := lib.Str("xs")
		go xs.Rec(&sb, d, lib.Ci, 7.0, 'a'+'b'-'a')
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0195() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mrune(lib.Cr, mid.Letter)
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0196() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mb
		defer f(lib.Bytes3())
		t.ID = 2
	}()
	return join(sb)
}

func u0197() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mmix3('a'+1, `raw`+"b", !true)
	}()
	return join(sb)
}

func u0198() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms(mid.Word, "a"+"b"+"c")
		t.ID = 2
	}()
	return join(sb)
}

func u0199() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		defer lib.MkT(1, &sb, nil).Mfn(fn, func() int { return xi }, fn)
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0200() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mf(0.5, 'a', (2.5))
		e.ID = 2
	}()
	return join(sb)
}

func u0201() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mp(pn, &n)
		t.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0202() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Merr(nil, errors.New("e"), xe)
		e.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0204() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mfn()
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0206() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go lib.T{ID: 1, Log: &sb, D: d}.Mfix(byte(xi), mid.Greeting, !mid.Flag, lib.Cf, 7/2)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0207() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Cst.Rec(&sb, d, lib.Cr, 'a'|1, lib.C8+1)
		<-d
	}()
	return join(sb)
}

func u0208() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Msl(t, []int{1, 2}, sl)
		t.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0209() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Many(lib.C8 + 1)
		e.ID = 2
	}()
	return join(sb)
}

func u0210() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mst()
		e.ID = 2
	}()
	return join(sb)
}

func u0211() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").Rec(&sb, d, 1<<lib.Ci>>10, 7.5-0.5)
		<-d
	}()
	return join(sb)
}

func u0212() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mf(1/2.0, float64(x32), mid.Twice, lib.Ci+1)
		t.ID = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0213() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mfix(t, 'a', lib.Cs, lib.Cb, xf, "s")
		t.ID = 2
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0214() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Ci)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0215() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mif()
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0216() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Msl([]int{1, 2}, sl, []int{1, 2}, sl)
		ts[1].ID = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0217() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mf(lib.Ci/5, 1/2.0, 'a'+1.5, 1<<3+0.5, lib.Ci+lib.Cf)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0218() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mfn
		defer f(func() int { return 3 })
		t.ID = 2
	}()
	return join(sb)
}

func u0219() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mst()
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0220() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many(lib.Cst, !lib.Cb, 2i)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0221() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mstr(lib.Cst, "a"+lib.Cs, string(rune(65)))
		<-d
	}()
	return join(sb)
}

func u0222() string {
	var sb []string
	func() {
		strs := []lib.Str{"p", "q"}
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Ms(strs...)
		e.ID = 2
		strs[0] = "changed"
	}()
	return join(sb)
}

func u0223() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(1<<3, 5)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0224() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mfn()
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0225() string {
	var sb []string
	func() {
		i64s := []int64{7, 8}
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mi(lib.Ci, i64s...)
		e.ID = 2
		i64s[0] = 99
	}()
	return join(sb)
}

func u0226() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Cst.Rec(&sb, d)
		<-d
	}()
	return join(sb)
}

func u0227() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Merr(errors.New("e"), errors.New("e"), errors.New("e"))
		h.t.ID = 2
	}()
	return join(sb)
}

func u0229() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mbool(lib.Cb && true, lib.Cb, lib.Cb && true, 1 < 2 || lib.Cb)
		p.ID = 2
	}()
	return join(sb)
}

func u0230() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr("", "a"+"b", "a"+"b"+"c", lib.Cs+"?")
		e.T.ID = 2
	}()
	return join(sb)
}

func u0231() string {
	var sb []string
	func() {
		n := 5
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mp(&n)
		ts[0].ID = 2
		n = 99
	}()
	return join(sb)
}

func u0232() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Many(lib.Cr)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0233() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mb(lib.Bytes3())
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0234() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mbool
		defer f(false, !lib.Cb, mid.Twice > 3, lib.Cs == "cs")
		t.ID = 2
	}()
	return join(sb)
}

func u0235() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Many(mid.Greeting)
		p.ID = 2
	}()
	return join(sb)
}

func u0236() string {
	var sb []string
	func() {
		n := 5
		defer lib.MkT(1, &sb, nil).Mmix('b', lib.Cs, lib.Ci > 3, lib.Cf, &n, 2.5, mid.Twice)
		n = 99
	}()
	return join(sb)
}

func u0237() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mif
		defer f(lib.N(1))
		t.ID = 2
	}()
	return join(sb)
}

func u0238() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xf := 2.25
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.M16v(1<<3, lib.Ci+1, 'q', lib.Ci+1, lib.Ci+1, lib.Ci, 1<<40, lib.Cr*2, 0.5, xf, "a"+"b", mid.Flag, ('r'), lib.Ci*2, 'a'+1, 1<<15)
		h.t.ID = 2
		xf = 99
		<-d
	}()
	return join(sb)
}

func u0239() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mm(nil, mp)
		p.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0240() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, mid.Word)
		<-d
	}()
	return join(sb)
}

func u0241() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mstr(`raw`+"b", string(mid.Greeting), lib.Cs+"?")
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0242() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, `raw`+"b", lib.Cst+"x")
		<-d
	}()
	return join(sb)
}

func u0243() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mdur(t, (5), lib.Sec+1, lib.Sec, 5, mid.MSec)
		t.ID = 2
	}()
	return join(sb)
}

func u0244() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		for i := 0; i < 2; i++ {
			defer t.Mi(i, 'a'+1, mid.Twice, 1<<40)
		}
		t.ID = 2
	}()
	return join(sb)
}

func u0245() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mfix(lib.Cf*2, lib.Str(mid.Word), lib.Cs == "cs", lib.Cf, []int{1})
		t.ID = 2
	}()
	return join(sb)
}

func u0246() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mst(lib.P{}, xp, lib.P{}, lib.P{1, 2})
		e.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0248() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfix(lib.Cr, lib.Cst+"x", mid.Flag, mid.Twice, "a"+"b")
	}()
	return join(sb)
}

func u0249() string {
	var sb []string
	func() {
		for i := 0; i < 2; i++ {
			defer lib.T{ID: 1, Log: &sb, D: nil}.Mi(i, 5, 1<<40+1)
		}
	}()
	return join(sb)
}

func u0250() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Many(nil)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0251() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Merr(nil)
		t.ID = 2
	}()
	return join(sb)
}

func u0252() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Ms(mid.Word, "lit")
		<-d
	}()
	return join(sb)
}

func u0253() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		for i := 0; i < 2; i++ {
			defer m["k"].Mi(i, lib.Cr*2, 2.0, lib.Cf*2, lib.Cf*2)
		}
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0254() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Many()
		e.ID = 2
	}()
	return join(sb)
}

func u0255() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mbool
		defer f(mid.Flag, 1 < 2, lib.Ci > 3, 1 < 2)
		t.ID = 2
	}()
	return join(sb)
}

func u0256() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "a"+"b", "")
	}()
	return join(sb)
}

func u0257() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mdur(2*lib.Sec+lib.Ci, lib.Sec, lib.Ci, 2*lib.Sec+lib.Ci, lib.Sec)
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0258() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Mdur(lib.Sec, xd)
		p.ID = 2
		xd = 99
	}()
	return join(sb)
}

func u0259() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mp(t, &n, nil, nil, pn)
		t.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0260() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M('a', 'a', lib.Ci+1, lib.Ci+lib.Cf)
		g.ID = 2
	}()
	return join(sb)
}

func u0261() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mif(nil, nil, lib.N(1), lib.N(1))
		p.ID = 2
	}()
	return join(sb)
}

func u0262() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mif(nil, nil)
	}()
	return join(sb)
}

func u0263() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(true, len(lib.Cs))
		g.ID = 2
	}()
	return join(sb)
}

func u0264() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Many
		f(lib.Ci + 1)
		t.ID = 2
	}()
	return join(sb)
}

func u0265() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		defer g.M("a"+lib.Cs, `raw`, "a"+"b")
		g.ID = 2
	}()
	return join(sb)
}

func u0266() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		go lib.MkT(1, &sb, d).Mm(map[string]int{"a": 1}, mp, nil, nil)
		<-d
	}()
	return join(sb)
}

func u0267() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		e.Mb()
		e.ID = 2
	}()
	return join(sb)
}

func u0268() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		g.M((5), lib.Ci+1, lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0269() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Many(mid.Letter, mid.Letter+1, mid.Letter)
	}()
	return join(sb)
}

func u0270() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mb
		go f(^0 & 0x7f)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0271() string {
	var sb []string
	func() {
		xb := lib.B(true)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mbool(1 < 2, xb, lib.Ci > 3)
		t.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0272() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mrune('a'*1, lib.Cr+1)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0273() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		(*p).Mb(7.0, 'z'-1, lib.Cr+1, mid.Twice)
		p.ID = 2
	}()
	return join(sb)
}

func u0274() string {
	var sb []string
	func() {
		xf := 2.25
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mf(-lib.Cf, xf, lib.Ci/5)
		e.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0275() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Ms(lib.Cst)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0276() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "lit", "", "x"+lib.Cst)
	}()
	return join(sb)
}

func u0277() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mst(lib.P{})
		e.T.ID = 2
	}()
	return join(sb)
}

func u0278() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0279() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Marr(t, [...]byte{3, 4}, [2]byte{1, 2})
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0280() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Merr(xe)
		e.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0281() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(1 << lib.Ci >> 10)
		t.ID = 2
	}()
	return join(sb)
}

func u0282() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Ms(lib.Cs, "x"+lib.Cst)
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0283() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Cb && true, false)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0284() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).M17(lib.Ci+1, 9, 'q', lib.Cr*2, lib.Cr+1, 'a'+1, lib.Cr*2, lib.Cr*2, lib.Cf*2, lib.Ci+1, lib.Cs+lib.Cs, !lib.Cb, mid.Letter, 7/2, 2*mid.MSec, mid.Twice+1, pn)
		p.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0285() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfix(0x7f, lib.Cs+"!", lib.Cb && true, mid.Twice/5, x8)
		x8 = 99
	}()
	return join(sb)
}

func u0286() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Many(!lib.Cb)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0287() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Marr([...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
	}()
	return join(sb)
}

func u0288() string {
	var sb []string
	func() {
		n := 5
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M17(-2, lib.Ci+1, 'a'+1, lib.Cr*2, lib.Cr+1, lib.Ci, lib.Ci, lib.Ci+1, 1, lib.Ci+1, lib.Str(mid.Word), lib.Ci > 3, lib.Ci+1, lib.Cr, mid.MSec, mid.MSec+1, &n)
		e.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0289() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mfn(nil, fn, fn, func() int { return xi })
		p.ID = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0290() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfn(nil, func() int { return 3 })
	}()
	return join(sb)
}

func u0291() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(5, (5), mid.Twice, 2*lib.Sec)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0292() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mfn(fn, fn, func() int { return 3 })
		ts[0].ID = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0293() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mfix(7.5-0.5, "", lib.Ci > 3, lib.Ci+1, 1 < 2)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0294() string {
	var sb []string
	func() {
		xr := 'x'
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Mrune('a'+lib.Ci, xr, mid.Letter+1)
		ts[0].ID = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0295() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Many(nil...)
		t.ID = 2
	}()
	return join(sb)
}

func u0296() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Many(mid.Twice, lib.Sec, lib.Cst+"x", 2i)
		t.ID = 2
	}()
	return join(sb)
}

func u0297() string {
	var sb []string
	func() {
		xi := 11
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		for i := 0; i < 2; i++ {
			defer g.M(lib.B(xi > 3), !mid.Flag, 1 < 2 || lib.Cb, (true))
		}
		g.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0298() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mst(lib.P{X: 1})
		e.T.ID = 2
	}()
	return join(sb)
}

func u0299() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Msl(sl, sl[:1], []int{1, 2}, nil)
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0300() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mcx(1, xc)
		p.ID = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0301() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		e.M16v('a'+1, 'b', 'a'+1, 'z', 'q', 3, -(lib.Ci), lib.Cr*2, 1/2.0, xf, "", lib.B(xi > 3), lib.Cr, lib.Ci+1, lib.Ci*1000, 1<<15, lib.Ci+1)
		e.ID = 2
		xi = 99
		xf = 99
	}()
	return join(sb)
}

func u0302() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, "a"+lib.Cs, `raw`+"b")
		xs = "changed"
	}()
	return join(sb)
}

func u0303() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Merr(xe, errors.New("e"), xe, nil)
		ts[0].ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0304() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mstr(lib.Str("c"), "a"+lib.Cs)
		e.ID = 2
	}()
	return join(sb)
}

func u0305() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Mfix(lib.Ci*2, lib.Cst+"x", lib.Cb, 1<<3, 7/2.0)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0306() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		e.Mp(nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0307() string {
	var sb []string
	func() {
		xstr := "xstr"
		defer lib.MkT(1, &sb, nil).Mi(len(xstr), 2.0, 1<<40, 1<<40+1, 1<<40)
		xstr = "changed"
	}()
	return join(sb)
}

func u0308() string {
	var sb []string
	func() {
		xn := lib.N(4)
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mif(xn, xn, lib.N(1))
		p.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0309() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: d}
		go g.M(mid.Word)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0310() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Merr(xe, errors.New("e"))
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
		xe = nil
	}()
	return join(sb)
}

func u0311() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mfix(lib.Cr, "", 1 < 2 || lib.Cb, lib.Cf*2, "s")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0312() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many(lib.Ci+lib.Cf, 'a'+1, (7))
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0313() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Marr([2]byte{1, 2})
		h.t.ID = 2
	}()
	return join(sb)
}

func u0314() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: d}
		go g.M((true), mid.Flag, lib.Cs == "cs")
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0315() string {
	var sb []string
	func() {
		n := 5
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).M17('a', lib.Ci, lib.Cr*2, 1<<15, lib.Cr+1, lib.Cr*2, 'a'+1, 'a'+1, 1, (2.5), lib.Str(mid.Word), !mid.Flag, mid.Twice, lib.C8, 2*mid.MSec, mid.MSec+1, &n)
		p.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0316() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mmix3(1<<3, lib.Str("c"), false)
		e.ID = 2
	}()
	return join(sb)
}

func u0317() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mi(lib.Two())
		e.ID = 2
	}()
	return join(sb)
}

func u0318() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Many(t, 2.5*2)
		t.ID = 2
	}()
	return join(sb)
}

func u0319() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Many(struct{}{})
		t.ID = 2
	}()
	return join(sb)
}

func u0320() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Ms(mid.Greeting+"!", lib.Cs, lib.Cs)
		e.ID = 2
	}()
	return join(sb)
}

func u0321() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mst(t, lib.P{1, 2})
		t.ID = 2
	}()
	return join(sb)
}

func u0322() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mstr(t, ("a" + "b"), string(rune(65)), "a"+"b"+"c", ("lit"))
		t.ID = 2
	}()
	return join(sb)
}

func u0323() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: d}
		go g.M(1 < 2, (true))
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0324() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mi(lib.Two())
		t.ID = 2
	}()
	return join(sb)
}

func u0325() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mi('a' + 1)
	}()
	return join(sb)
}

func u0326() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mstr(mid.Word+"s", xstr, lib.Cs+"?")
		p.ID = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0327() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mif(nil, nil)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0328() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).M17('a'+1, 1<<3, 1<<9, lib.Ci, lib.Cr+1, lib.Ci+1, 1<<40+1, 1<<63+1, lib.Ci/5, lib.Ci/5, ("a" + "b"), lib.Cb, lib.Cr, x8, lib.Ci*1000, "a"+"b", nil)
		p.ID = 2
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0329() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(2.5, float64(x32), 'a'+1.5, lib.Ci+lib.Cf)
		g.ID = 2
		x32 = 99
	}()
	return join(sb)
}

func u0330() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Many(mid.MSec, mid.Greeting)
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0331() string {
	var sb []string
	func() {
		xn := lib.N(4)
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mif(lib.N(1), lib.N(1), xn)
		xn = 99
	}()
	return join(sb)
}

func u0332() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mbool(1 < 2, mid.Twice > 3, false)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0333() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Msl(sl[:1])
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0334() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		defer lib.MkT(1, &sb, nil).M17('a'+1, lib.Ci, 3, lib.Ci, 1<<3, 1<<31+1, mid.Twice<<2, 1<<63+1, 1/2.0, float64(x32), lib.Cst, lib.Ci > 3, lib.Ci+1, 'a'|1, 'a'+1, mid.Greeting, nil)
		x32 = 99
	}()
	return join(sb)
}

func u0335() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mi(lib.Two())
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0336() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		n := 5
		pn := &n
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mmix('a'+1, xs, false, (0.5), pn, 2.5*2, 'z', 9, 1<<15+1)
		ts[0].ID = 2
		xs = "changed"
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0337() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(7.5-0.5, 1<<3, +7)
		g.ID = 2
	}()
	return join(sb)
}

func u0338() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mfn(fn, fn)
		t.ID = 2
		fn = nil
	}()
	return join(sb)
}

func u0339() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Many("a" + lib.Cs)
		<-d
	}()
	return join(sb)
}

func u0340() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Msl(nil)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0341() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Ms(t, mid.Word+"s", lib.Cs+"!", lib.Str(mid.Word), mid.Greeting+"!")
		t.ID = 2
	}()
	return join(sb)
}

func u0342() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mmix3(lib.Mix3())
		e.ID = 2
	}()
	return join(sb)
}

func u0343() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		fn := func() int { return 9 }
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mfn(func() int { return xi }, fn)
		p.ID = 2
		xi = 99
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0344() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mst(lib.P{})
		p.ID = 2
	}()
	return join(sb)
}

func u0345() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mp(pn, nil, nil, &n)
		h.t.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0346() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mbool(!true, !mid.Flag, false, 1 < 2)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0347() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.M17('a', 'b', lib.Ci+1, lib.Ci, xr, 'a'+1, int64(xi), lib.Ci+1, lib.Cf, lib.Ci/5, lib.Cst+"x", !lib.Cb, xr, lib.Ci*2, 5, mid.Twice, nil)
		h.t.ID = 2
		xi = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0348() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x64 := int64(64)
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mi(5, x64, -(lib.Ci))
		h.t.ID = 2
		x64 = 99
		<-d
	}()
	return join(sb)
}

func u0349() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mrune
		defer f(lib.Cr, 'a'+lib.Ci, mid.Letter+1, mid.Letter, ('r'))
		t.ID = 2
	}()
	return join(sb)
}

func u0350() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.Twice+1, 7, ('a' + 1))
		g.ID = 2
	}()
	return join(sb)
}

func u0351() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Marr(t, [...]byte{3, 4})
		t.ID = 2
	}()
	return join(sb)
}

func u0352() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mfix
		defer f(lib.Cr+1, mid.Word, mid.Twice > 3, lib.Ci/5, xp)
		t.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0353() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Merr(xe)
		h.t.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0354() string {
	var sb []string
	func() {
		xi := 11
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M(int64(xi), -(lib.Ci), lib.Ci)
		g.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0355() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mb(lib.Cr, lib.C8+1, mid.Twice)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0356() string {
	var sb []string
	func() {
		xr := 'x'
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mrune(xr, 'r', lib.Ci+1)
		xr = 'y'
	}()
	return join(sb)
}

func u0357() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Msl(sl)
		e.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0358() string {
	var sb []string
	func() {
		xi := 11
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mfn(nil, func() int { return xi })
		e.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0359() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Many([]int{1})
		<-d
	}()
	return join(sb)
}

func u0360() string {
	var sb []string
	func() {
		xi := 11
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(1<<lib.Ci>>10, lib.Cs, lib.B(xi > 3), lib.Ci+lib.Cf, mid.Twice+1)
		t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0361() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M(5, lib.Cf*2, lib.Cf*2)
		g.ID = 2
	}()
	return join(sb)
}

func u0362() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mmix3(lib.Mix3())
		e.ID = 2
	}()
	return join(sb)
}

func u0363() string {
	var sb []string
	func() {
		xr := 'x'
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.M16v(-(lib.Ci), 9, lib.Ci, lib.Ci+1, 'q', lib.Ci, 2.0, 'a'+1, lib.Cf*2, 1<<3+0.5, lib.Str(mid.Word), 1 < 2, xr, +7, mid.Twice)
		e.ID = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0364() string {
	var sb []string
	func() {
		xi := 11
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mfix(byte(xi), mid.Word+"s", lib.Cb, 'a', mid.Greeting)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
		xi = 99
	}()
	return join(sb)
}

func u0365() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Marr([2]byte{1, 2})
	}()
	return join(sb)
}

func u0366() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mmix3(lib.Mix3())
		t.ID = 2
	}()
	return join(sb)
}

func u0367() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mfix(lib.Ci+1, mid.Word+"s", !true, 'a', 1<<3+0.5)
		e.ID = 2
	}()
	return join(sb)
}

func u0368() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Msl(sl[:1])
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0369() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mbool(1 < 2, lib.Cb)
		e.ID = 2
	}()
	return join(sb)
}

func u0370() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mm
		go f(nil, mp)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0371() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mi
		go f(xi, 1<<40, 1<<40+1, 1<<40)
		t.ID = 2
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0372() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: d}
		go g.M(lib.C8 + 1)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0373() string {
	var sb []string
	func() {
		xb := lib.B(true)
		n := 5
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M17(1<<3, lib.Ci, lib.Ci+1, 1<<15, 1<<3, lib.Ci, mid.Twice<<2, lib.Ci, -lib.Cf, mid.Twice, mid.Word+"s", xb, ('r'), lib.Ci%5, 2*mid.MSec, lib.Str("s"), &n)
		e.ID = 2
		xb = !xb
		n = 99
	}()
	return join(sb)
}

func u0374() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xb := lib.B(true)
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mbool(xb, lib.Cs == "cs", lib.B(xi > 3))
		p.ID = 2
		xi = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0375() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mb(lib.Bytes3())
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0376() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, xs, mid.Word+"s")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0377() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		m["k"].Many(lib.Cst, lib.Str("s"))
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0378() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mi(lib.Cr-'a', lib.Cr*2, -3, mid.Twice, -(lib.Ci))
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0379() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mfix(7.5-0.5, mid.Word, !true, lib.Ci+lib.Cf, 1.0)
		p.ID = 2
	}()
	return join(sb)
}

func u0380() string {
	var sb []string
	func() {
		n := 5
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mp(&n)
		t.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0381() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mmix3(lib.Mix3())
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0382() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mbool(1 < 2, lib.Cb && true, false, (true), lib.Cb && true)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0383() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mb(^0&0x7f, 7/2, lib.Cr+1)
		p.ID = 2
	}()
	return join(sb)
}

func u0384() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		lib.T.Mmix(t, 9, "", lib.Cs == "cs", 1<<3, nil, 2.5, 1<<15+1, 'z', 1<<15+1)
		t.ID = 2
	}()
	return join(sb)
}

func u0385() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mmix3(lib.Mix3())
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0386() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mcx
		go f(1, 'a'+1)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0387() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		mp := map[string]int{"k": 1}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mm(mp, map[string]int{"a": 1})
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0388() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		(*p).Mm(map[string]int{"a": 1})
		p.ID = 2
	}()
	return join(sb)
}

func u0389() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mmix3(lib.Ci+1, `raw`+"b", false)
		p.ID = 2
	}()
	return join(sb)
}

func u0390() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mb(lib.Bytes3())
		p.ID = 2
	}()
	return join(sb)
}

func u0391() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		g.M(&n, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0392() string {
	var sb []string
	func() {
		xr := 'x'
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mrune
		defer f(xr, lib.Cr+1, mid.Letter+1)
		t.ID = 2
		xr = 'y'
	}()
	return join(sb)
}

func u0393() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mif()
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0394() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Ms(mid.Greeting, "", lib.Str(mid.Word), mid.Greeting+"!")
	}()
	return join(sb)
}

func u0395() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfn(nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0396() string {
	var sb []string
	func() {
		xn := lib.N(4)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mif(t, nil, xn, xn)
		t.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0397() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Merr(errors.New("e"), nil, nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0398() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Ms("x"+lib.Cst, lib.Cs)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0399() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		g.M(1<<40+1, 2.0, 1<<40)
		g.ID = 2
	}()
	return join(sb)
}

func u0400() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mf(1/2.0, 1<<3, 'a')
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0401() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mp(nil, nil)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0402() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Mb(1<<3, lib.C8)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0403() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mm(nil, mp)
		e.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0404() string {
	var sb []string
	func() {
		lib.MkT(1, &sb, nil).Mfix(7.0, "a"+"b"+"c", lib.Ci > 3, lib.Ci+lib.Cf, 7/2)
	}()
	return join(sb)
}

func u0405() string {
	var sb []string
	func() {
		x64 := int64(64)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.M16v(-(lib.Ci), (9), -300, 9, lib.Ci+1, 'a'+1, x64, 1<<63, 1<<3, 'a'+1.5, "lit", (true), mid.Letter, 'a', 2*mid.MSec, 9, 1<<15, 1<<15)
		e.ID = 2
		x64 = 99
	}()
	return join(sb)
}

func u0406() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Ms(("a" + "b"))
		p.ID = 2
	}()
	return join(sb)
}

func u0407() string {
	var sb []string
	func() {
		xr := 'x'
		n := 5
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].M17('a', 1<<3, lib.Cr*2, 1<<15, xr, lib.Ci, lib.Ci+1, 3, mid.Twice, lib.Cf, "a"+"b"+"c", mid.Twice > 3, xr, 7, -lib.Sec, "a"+lib.Cs, &n)
		ts[0].ID = 2
		xr = 'y'
		n = 99
	}()
	return join(sb)
}

func u0408() string {
	var sb []string
	func() {
		xi := 11
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M('a', 'a'|1, byte(xi))
		g.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0409() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mmix3(lib.Mix3())
		h.t.ID = 2
	}()
	return join(sb)
}

func u0410() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mcx('a'+1, 2i, lib.Cf*2)
		t.ID = 2
	}()
	return join(sb)
}

func u0411() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: d}
		go g.M(5)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0412() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		e.Marr([2]byte{1, 2}, [...]byte{3, 4})
		e.ID = 2
	}()
	return join(sb)
}

func u0413() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, 'a'+1, 'z'-1, 1<<3)
		xs = "changed"
	}()
	return join(sb)
}

func u0414() string {
	var sb []string
	func() {
		xb := lib.B(true)
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(xb, xb, 2.5)
		g.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0415() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		g.M(2.5*2, mid.Word)
		g.ID = 2
	}()
	return join(sb)
}

func u0416() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Msl(nil, []int{1, 2})
		e.ID = 2
	}()
	return join(sb)
}

func u0417() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(-lib.Sec, lib.Ci+1, 1<<3, 1<<3)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0418() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mfn(fn, func() int { return xi })
		t.ID = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0419() string {
	var sb []string
	func() {
		xi := 11
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mi(mid.Twice*2, int64(xi))
		p.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0420() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mrune('a'*1, 'a'+lib.Ci)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0421() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mm(nil, map[string]int{"a": 1}, nil, mp)
		p.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0422() string {
	var sb []string
	func() {
		xr := 'x'
		n := 5
		pn := &n
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].M17('a'+1, (9), 'a'+1, 'a'+1, xr, 'a'+1, mid.Twice, 1<<63, mid.Twice, lib.Ci/5, mid.Word, true, 'a'+lib.Ci, 1+lib.C8, lib.Sec+1, lib.Ci+lib.Cf, pn)
		ts[1].ID = 2
		k = 0
		xr = 'y'
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0423() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Ms
		f(`raw` + "b")
		t.ID = 2
	}()
	return join(sb)
}

func u0424() string {
	var sb []string
	func() {
		xi := 11
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mfn(nil, nil, func() int { return xi })
		h.t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0425() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mmix3(lib.Mix3())
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0426() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mcx(1 + 2i)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0427() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mb(lib.Cr, 'a'+1)
		<-d
	}()
	return join(sb)
}

func u0428() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Merr(errors.New("e"), errors.New("e"))
		h.t.ID = 2
	}()
	return join(sb)
}

func u0429() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		e.M17(-2, 9, 'q', lib.Ci+1, lib.Ci, 3, 4.0/2, 3, 1/2.0, 'a'+1.5, "a"+"b", true, 'a'+lib.Ci, 'a', -lib.Sec, lib.Str("s"), nil)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0430() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mfix(1<<3, mid.Greeting, lib.Cs == "cs", 2.5, -(1))
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0431() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.M16v
		defer f(lib.Ci, 'a'+1, -300, 'a'+1, xr, 'a'+1, 'a'+1, 3, (0.5), lib.Ci/5, "a"+lib.Cs, !true, lib.Cr, byte(xi), lib.Ci*1000, 1<<15)
		t.ID = 2
		xi = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0432() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mstr("a"+lib.Cs, "a"+"b"+"c", "lit", lib.Cs, lib.Cs+"?")
	}()
	return join(sb)
}

func u0433() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, lib.Cs, lib.Cs+"!")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0434() string {
	var sb []string
	func() {
		xb := lib.B(true)
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(xb)
		g.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0435() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mst()
		p.ID = 2
	}()
	return join(sb)
}

func u0436() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mmix3('a'+1, "lit", mid.Flag)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0437() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mmix3(t, 'a'+1, lib.Cs+"!", !lib.Cb)
		t.ID = 2
	}()
	return join(sb)
}

func u0438() string {
	var sb []string
	func() {
		defer lib.Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0439() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Merr(errors.New("e"))
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0440() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mb(t, lib.Cr+1)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0441() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Cst.Rec(&sb, d, lib.Ci+1, lib.C8+1)
		<-d
	}()
	return join(sb)
}

func u0442() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xd := lib.Dur(3)
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mdur(xd, 1<<3, 2*lib.Sec, 2*lib.Sec)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0443() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mcx(lib.Cf*2, 1, 1<<3)
		e.ID = 2
	}()
	return join(sb)
}

func u0444() string {
	var sb []string
	func() {
		xf := 2.25
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mf(lib.Cf*2, lib.Ci+lib.Cf, xf, lib.Cf*2, lib.Ci/5)
		e.T.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0445() string {
	var sb []string
	func() {
		xb := lib.B(true)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		lib.T.Mfix(t, 'a', "a"+("b"+"c"), xb, 'a', lib.Cst+"x")
		t.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0446() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mrune(mid.Twice, 'a'+1)
		e.ID = 2
	}()
	return join(sb)
}

func u0447() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Ms(lib.Str("c"))
	}()
	return join(sb)
}

func u0448() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.MSec+1, 2*lib.Sec, lib.Ci+1, lib.Sec+1)
		g.ID = 2
	}()
	return join(sb)
}

func u0449() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(lib.C8 + 1)
		t.ID = 2
	}()
	return join(sb)
}

func u0450() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Merr(xe, xe, errors.New("e"))
		ts[1].ID = 2
		k = 0
		xe = nil
	}()
	return join(sb)
}

func u0451() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mbool(1 < 2 || lib.Cb, lib.Ci > 3, !mid.Flag, !true)
		e.ID = 2
	}()
	return join(sb)
}

func u0452() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Msl()
		e.T.ID = 2
	}()
	return join(sb)
}

func u0453() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mm(nil, mp)
		t.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0454() string {
	var sb []string
	func() {
		xi := 11
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix('a'|1, "a"+("b"+"c"), lib.B(xi > 3), mid.Twice, (7))
		t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0455() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms(lib.Cst + "x")
		t.ID = 2
	}()
	return join(sb)
}

func u0456() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Msl(sl, sl[:1], nil)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0457() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Msl([]int{1, 2})
		h.t.ID = 2
	}()
	return join(sb)
}

func u0458() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, 'a'+lib.Ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0459() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		defer g.M("x"+lib.Cst, ("a" + "b"), xs)
		g.ID = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0460() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M16v(-2, 'b', -300, mid.Twice, 'a'+1, lib.Ci, 2.0, 1<<63+1, 1, xf, mid.Word+"s", lib.B(xi > 3), -(-65), +7, mid.MSec+1, 1<<15, lib.Cr*2)
		e.T.ID = 2
		xi = 99
		xf = 99
	}()
	return join(sb)
}

func u0461() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mst(t, lib.P{X: 1}, lib.P{})
		t.ID = 2
	}()
	return join(sb)
}

func u0462() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, ("lit"), mid.Greeting)
		<-d
	}()
	return join(sb)
}

func u0463() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, 0x7f, lib.C8+1)
	}()
	return join(sb)
}

func u0464() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Many()
	}()
	return join(sb)
}

func u0465() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Many(1<<3+0.5, lib.Cb, 'a'+1, mid.MSec+1)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0466() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Many("a" + lib.Cs)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0467() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.Rec(&sb, d)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0468() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mmix3(1<<3, ("a" + "b"), lib.Cs == "cs")
		h.t.ID = 2
	}()
	return join(sb)
}

func u0469() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mrune(65, lib.Cr, mid.Letter+1)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0470() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].M17(lib.Ci, lib.Ci+1, 'q', 1<<15, 'a'+1, 1<<31+1, lib.Ci+1, lib.Ci+1, lib.Ci, mid.Twice, lib.Str("c"), true, xr, (7), -lib.Sec, lib.C8+1, nil)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0471() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil)
		xs = "changed"
	}()
	return join(sb)
}

func u0472() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M((7), +7, 7.0, 7.5-0.5)
		g.ID = 2
	}()
	return join(sb)
}

func u0473() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Many(-(1), lib.Sec*2, mid.Twice, lib.Sec*2)
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0474() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mf(mid.Twice, 2.5, 'a')
		p.ID = 2
	}()
	return join(sb)
}

func u0475() string {
	var sb []string
	func() {
		lib.T{ID: 1, Log: &sb, D: nil}.Mb(lib.Bytes3())
	}()
	return join(sb)
}

func u0476() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Msl([]int{1, 2})
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0477() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Marr()
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0478() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mi(t, lib.Ci+1, 2.0)
		t.ID = 2
	}()
	return join(sb)
}

func u0479() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(&n, pn, pn, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0480() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		xb := lib.B(true)
		n := 5
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.M17('a'+1, 'b', 'q', lib.Ci+1, lib.Ci, lib.Ci, mid.Twice<<2, lib.Cr*2, x32, 'a'+1.5, mid.Word, xb, lib.Cr+1, ('a' + 1), 1<<3, lib.Sec, &n)
		e.T.ID = 2
		x32 = 99
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0481() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].M16v(1, 'a'+1, 'a'+1, 'a'+1, lib.Cr+1, 3, lib.Cf*2, 1<<63+1, lib.Ci+1, 'a', "a"+lib.Cs, 1 < 2 || lib.Cb, lib.Ci+1, lib.Cf*2, 'a'+1, 9, 'a'+1, mid.Twice, 1<<15+1)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0482() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mcx(2i, lib.Cf*2, 2i)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0483() string {
	var sb []string
	func() {
		xi := 11
		xf := 2.25
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(lib.Cf*2, mid.Greeting, lib.B(xi > 3), xf, "a"+lib.Cs)
		t.ID = 2
		xi = 99
		xf = 99
	}()
	return join(sb)
}

func u0484() string {
	var sb []string
	func() {
		xstr := "xstr"
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Mstr(lib.Cs, xstr, "lit", "lit", xstr, "a"+"b")
		ts[0].ID = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0485() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(mid.Twice)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0486() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Str("lit").RecS(&sb, d, `raw`+"b", `raw`)
		<-d
	}()
	return join(sb)
}

func u0487() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, lib.Str(mid.Word), "a"+lib.Cs)
		xs = "changed"
	}()
	return join(sb)
}

func u0488() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, "lit")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0489() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mbool(lib.Ci > 3)
	}()
	return join(sb)
}

func u0490() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mrune(lib.Cr, 65, mid.Letter+1)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0491() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mrune(-(-65), lib.Cr, mid.Twice)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0492() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfn(nil, fn)
		e.T.ID = 2
		fn = nil
	}()
	return join(sb)
}

func u0493() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		g.M(`raw`+"b", "a"+lib.Cs, mid.Greeting+"!", "x"+lib.Cst)
		g.ID = 2
	}()
	return join(sb)
}

func u0494() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Many(int64(5))
		<-d
	}()
	return join(sb)
}

func u0495() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mp(nil)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0496() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mp(nil)
		p.ID = 2
	}()
	return join(sb)
}

func u0497() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(1<<3+0.5, lib.Cf*2)
		g.ID = 2
	}()
	return join(sb)
}

func u0498() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms("a"+lib.Cs, "")
		t.ID = 2
	}()
	return join(sb)
}

func u0499() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(1<<3, lib.Ci+1, 'a'+1)
		g.ID = 2
	}()
	return join(sb)
}

func u0500() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfn(fn)
		e.T.ID = 2
		fn = nil
	}()
	return join(sb)
}

func u0501() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mdur(2*lib.Sec+lib.Ci, lib.Ci+1, 'a'+1, lib.Ci)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0502() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xstr := "xstr"
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mstr
		go f(lib.Str("c"), mid.Word+"s", string(mid.Greeting), xstr)
		t.ID = 2
		xstr = "changed"
		<-d
	}()
	return join(sb)
}

func u0503() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mmix3((9), lib.Cst+"x", lib.Ci > 3)
		e.ID = 2
	}()
	return join(sb)
}

func u0504() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mrune(t, -(-65), 'a'*1)
		t.ID = 2
	}()
	return join(sb)
}

func u0505() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mi(lib.Ci+1, lib.Cf*2, lib.Cf*2)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0506() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mst()
		e.ID = 2
	}()
	return join(sb)
}

func u0507() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mdur
		defer f(2*mid.MSec, lib.Ci, 5, mid.MSec, 2*mid.MSec)
		t.ID = 2
	}()
	return join(sb)
}

func u0508() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M("a"+lib.Cs, 1<<3+0.5)
		g.ID = 2
	}()
	return join(sb)
}

func u0509() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Many(lib.Cs, 7/2.0, nil)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0510() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Merr()
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0511() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Many(1 < 2, mid.Flag)
		e.ID = 2
	}()
	return join(sb)
}

func u0512() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		for i := 0; i < 2; i++ {
			defer e.Mi(i, -3)
		}
		e.ID = 2
	}()
	return join(sb)
}

func u0513() string {
	var sb []string
	func() {
		bs := []byte{1, 2}
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(bs...)
		t.ID = 2
		bs[0] = 99
	}()
	return join(sb)
}

func u0514() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mp(pn)
		p.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0515() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, 7)
	}()
	return join(sb)
}

func u0516() string {
	var sb []string
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		g.M(lib.Cb && true, (true))
		g.ID = 2
	}()
	return join(sb)
}

func u0517() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mcx(lib.Ci+1, lib.Ci+2i)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0518() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, mid.Word, "a"+lib.Cs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0519() string {
	var sb []string
	func() {
		xi := 11
		x64 := int64(64)
		lib.T{ID: 1, Log: &sb, D: nil}.Mi(xi, -(lib.Ci), x64)
		xi = 99
		x64 = 99
	}()
	return join(sb)
}

func u0520() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mstr(lib.Cs+"!", lib.Cs+"?", ("lit"), string(mid.Greeting))
		<-d
	}()
	return join(sb)
}

func u0521() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Ms()
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0522() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		go lib.MkT(1, &sb, d).Mfn(func() int { return xi }, nil)
		xi = 99
		<-d
	}()
	return join(sb)
}

func u0523() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mstr("lit", "lit")
	}()
	return join(sb)
}

func u0524() string {
	var sb []string
	func() {
		defer lib.Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0525() string {
	var sb []string
	func() {
		xf := 2.25
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mf(lib.Ci, xf)
		p.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0526() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Msl(sl, nil, nil, sl[:1])
		e.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0527() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mcx(1 + 2i)
		e.ID = 2
	}()
	return join(sb)
}

func u0528() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mi(5, 1<<40+1)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0529() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		defer lib.MkT(1, &sb, nil).Mm(map[string]int{"a": 1}, nil, mp)
		mp["k"] = 99
	}()
	return join(sb)
}

func u0530() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Marr([...]byte{3, 4})
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0531() string {
	var sb []string
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		defer g.M((true), !true)
		g.ID = 2
	}()
	return join(sb)
}

func u0532() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Marr([2]byte{1, 2}, [2]byte{1, 2})
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0533() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms()
		t.ID = 2
	}()
	return join(sb)
}

func u0534() string {
	var sb []string
	func() {
		defer lib.Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0535() string {
	var sb []string
	func() {
		x8 := byte(8)
		defer lib.Cst.Rec(&sb, nil, x8, lib.Cr+1, mid.Twice)
		x8 = 99
	}()
	return join(sb)
}

func u0536() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr("a"+"b"+"c", lib.Cs, mid.Word, string(mid.Greeting))
		e.T.ID = 2
	}()
	return join(sb)
}

func u0537() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mmix3((9), ("lit"), !lib.Cb)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0538() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mst(xp, lib.P{X: 1}, lib.P{1, 2})
		p.ID = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0539() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many(struct{}{})
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0540() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mi(lib.Two())
		e.ID = 2
	}()
	return join(sb)
}

func u0541() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mmix3(lib.Mix3())
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0542() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mmix3(lib.Mix3())
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0543() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mst
		go f(xp)
		t.ID = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0544() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		defer lib.T{ID: 1, Log: &sb, D: nil}.M17('a', lib.Ci+1, 'a'+1, 'z', lib.Cr+1, 3, mid.Twice, lib.Ci+1, 1<<3, 1<<3+0.5, mid.Word, !true, lib.Cr+1, mid.Twice, 'a'+1, nil, pn)
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0545() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many('r')
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0546() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mfn(fn, func() int { return 3 })
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
		fn = nil
	}()
	return join(sb)
}

func u0547() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Sec+1, -lib.Sec)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0548() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mf(1, lib.Cf, 1<<3+0.5)
	}()
	return join(sb)
}

func u0549() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Many(lib.Str("s"))
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0550() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mm(map[string]int{"a": 1})
		t.ID = 2
	}()
	return join(sb)
}

func u0551() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		e.M16v('a', 'a'+1, lib.Cr*2, lib.Ci+1, 'q', lib.Ci+1, 1<<40, lib.Ci+1, lib.Ci+1, 'a', xs, mid.Flag, 65, 'z'-1, mid.MSec, 'a'+1)
		e.T.ID = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0552() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Msl(nil)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0553() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Msl(sl, sl)
		e.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0554() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mfn
		defer f(func() int { return xi }, fn, nil, nil)
		t.ID = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0555() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mstr("", mid.Word, mid.Word+"s", lib.Cs+"?", lib.Cs)
		p.ID = 2
	}()
	return join(sb)
}

func u0556() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mstr
		go f(("lit"), ("lit"), lib.Cs+"?")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0557() string {
	var sb []string
	func() {
		xb := lib.B(true)
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		defer g.M(xb, mid.Twice > 3, !mid.Flag, false)
		g.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0558() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mif
		go f()
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0559() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Merr(t, nil, errors.New("e"))
		t.ID = 2
	}()
	return join(sb)
}

func u0560() string {
	var sb []string
	func() {
		xf := 2.25
		x32 := float32(0.5)
		xr := 'x'
		defer lib.MkT(1, &sb, nil).M17(lib.Ci, 1<<3, lib.Ci+1, lib.Cr*2, lib.Ci+1, 1<<31+1, lib.Cf*2, 1<<63, x32, xf, "lit", !true, xr, 7, 2*lib.Sec+lib.Ci, lib.Cb && true, nil)
		xf = 99
		x32 = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0561() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mfn(fn, fn)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
		fn = nil
	}()
	return join(sb)
}

func u0562() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x8 := byte(8)
		go lib.Str("lit").Rec(&sb, d, x8)
		x8 = 99
		<-d
	}()
	return join(sb)
}

func u0563() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mp()
		p.ID = 2
	}()
	return join(sb)
}

func u0564() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mif(nil, nil, nil, lib.N(1))
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0565() string {
	var sb []string
	func() {
		xi := 11
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(byte(xi), "a"+("b"+"c"), mid.Twice > 3, lib.Ci+1, 2.5)
		t.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0566() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mrune
		go f(mid.Letter+1, 'a'+1, 65, xr, -(-65))
		t.ID = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0567() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Merr(errors.New("e"))
		t.ID = 2
	}()
	return join(sb)
}

func u0568() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mif(lib.N(1))
		e.T.ID = 2
	}()
	return join(sb)
}

func u0569() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Many([]int{1}, mid.MSec, lib.C8+1)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0570() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		g.M(mid.Twice, lib.Sec, lib.P{1, 2})
		g.ID = 2
	}()
	return join(sb)
}

func u0571() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Cst.Rec(&sb, d, 1<<3, lib.Ci%5, 7.0)
		<-d
	}()
	return join(sb)
}

func u0572() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, "a"+lib.Cs)
		xs = "changed"
	}()
	return join(sb)
}

func u0573() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mmix(1<<3, `raw`, !mid.Flag, 0.5, nil, mid.MSec+1, 9)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0574() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mf(x32)
		ts[1].ID = 2
		k = 0
		x32 = 99
	}()
	return join(sb)
}

func u0575() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mcx(1 + 2i)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0576() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "a"+("b"+"c"), "a"+"b", lib.Cs)
	}()
	return join(sb)
}

func u0577() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mf(1 << 3)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0578() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, "x"+lib.Cst)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0579() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mi('a'+1, mid.Twice<<2)
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0580() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: d}
		go g.M(lib.Ci)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0581() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Many(xs, 2i, nil)
		p.ID = 2
		xs = "changed"
	}()
	return join(sb)
}

func u0582() string {
	var sb []string
	func() {
		defer lib.Str("lit").Rec(&sb, nil)
	}()
	return join(sb)
}

func u0583() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mmix(1<<3, "a"+("b"+"c"), 1 < 2, 1/2.0, nil, lib.Sec, 9, 1<<15)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0584() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		fn := func() int { return 9 }
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mfn(func() int { return 3 }, fn)
		e.ID = 2
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0585() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mcx('a' + 1)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0586() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Mm(nil)
		<-d
	}()
	return join(sb)
}

func u0587() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Ms(mid.Word)
		<-d
	}()
	return join(sb)
}

func u0588() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many(mid.MSec, lib.Cf)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0589() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mdur(mid.MSec + 1)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0590() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Ms
		go f(lib.Cst+"x", lib.Str(mid.Word), lib.Cs+"!")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0591() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mb('z' - 1)
		p.ID = 2
	}()
	return join(sb)
}

func u0592() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Msl(nil, nil)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0593() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Ms(lib.Cs, "lit")
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0594() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mfix(7/2, xs, mid.Flag, 'a'+1.5, "a"+"b")
		t.ID = 2
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0595() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: d}
		go g.M('a', lib.Ci+1, 2.5, 'a')
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0596() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		sl := []int{1, 2, 3}
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Msl(t, sl, sl[:1], sl, []int{1, 2})
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0597() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mfn(nil, func() int { return 3 })
		e.T.ID = 2
	}()
	return join(sb)
}

func u0598() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mmix3(lib.Ci+1, `raw`+"b", mid.Flag)
	}()
	return join(sb)
}

func u0599() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.M17(1<<3, 9, lib.Ci+1, 1<<15+1, 'q', 1<<31+1, 4.0/2, 'a'+1, 1<<3, lib.Ci/5, lib.Cs+"!", lib.Cb && true, mid.Twice, 1<<lib.Ci>>10, lib.Ci*1000, lib.Sec*2, nil)
		p.ID = 2
	}()
	return join(sb)
}

func u0600() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, lib.Cs, "a"+"b", `raw`+"b")
	}()
	return join(sb)
}

func u0601() string {
	var sb []string
	func() {
		n := 5
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mmix(lib.Ci+1, "", mid.Twice > 3, 1, &n, lib.Cr, lib.Cr*2)
		e.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0602() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, mid.Word)
		xs = "changed"
	}()
	return join(sb)
}

func u0603() string {
	var sb []string
	func() {
		xi := 11
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mi(xi, 1<<40)
		e.ID = 2
		xi = 99
	}()
	return join(sb)
}

func u0604() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mm(map[string]int{"a": 1}, nil)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0605() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mp()
	}()
	return join(sb)
}

func u0606() string {
	var sb []string
	func() {
		xd := lib.Dur(3)
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mdur(-lib.Sec, xd, lib.Sec, lib.Ci+1, 1<<3)
		h.t.ID = 2
		xd = 99
	}()
	return join(sb)
}

func u0607() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mb(t, lib.Cf*2, 'z'-1, mid.Twice)
		t.ID = 2
	}()
	return join(sb)
}

func u0608() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mf(t, 0.5, lib.Cf, lib.Cf, float64(x32))
		t.ID = 2
		x32 = 99
	}()
	return join(sb)
}

func u0609() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.Twice, lib.Sec, lib.Sec, lib.Ci+1)
		g.ID = 2
	}()
	return join(sb)
}

func u0610() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mmix(lib.Ci, lib.Cs+lib.Cs, mid.Flag, 1, nil, lib.Sec*2, 9)
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0611() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "a"+("b"+"c"))
	}()
	return join(sb)
}

func u0612() string {
	var sb []string
	func() {
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Cf)
		g.ID = 2
	}()
	return join(sb)
}

func u0613() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, +7, 'z'-1)
		xs = "changed"
	}()
	return join(sb)
}

func u0614() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mm(mp, map[string]int{"a": 1}, map[string]int{"a": 1})
		h.t.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0615() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(mid.Twice+1, lib.Cs, lib.Ci > 3, 1, (7))
		t.ID = 2
	}()
	return join(sb)
}

func u0616() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, lib.Str("c"), lib.Cs+"!", "")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0617() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.M17
		defer f('a'+1, lib.Ci+1, 'q', lib.Cr*2, lib.Cr+1, 'a'+1, int64(xi), 1<<63+1, lib.Ci+1, 'a', ("a" + "b"), lib.Cb, 'a'+lib.Ci, 1<<3, lib.Sec, lib.Cs, &n)
		t.ID = 2
		xi = 99
		n = 99
	}()
	return join(sb)
}

func u0618() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Marr()
		e.ID = 2
	}()
	return join(sb)
}

func u0619() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mstr(("a" + "b"), mid.Word+"s", "a"+"b"+"c")
		e.ID = 2
	}()
	return join(sb)
}

func u0620() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Ms("a"+"b", `raw`+"b", "a"+lib.Cs, lib.Cst)
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0621() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mbool(!mid.Flag, (true), 1 < 2 || lib.Cb)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0622() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		(*p).Mst()
		p.ID = 2
	}()
	return join(sb)
}

func u0623() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mb(lib.Bytes3())
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0624() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mp(pn)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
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
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(pn, pn, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0626() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mcx(1 << 3)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0627() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, mid.Greeting)
	}()
	return join(sb)
}

func u0628() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mrune('a'*1, 'r', lib.Ci+1)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0629() string {
	var sb []string
	func() {
		anys := []any{1, "a", nil}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Many(anys...)
		p.ID = 2
		anys[0] = 99
	}()
	return join(sb)
}

func u0630() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(1 < 2, lib.Cst, mid.Letter, lib.Cb)
		g.ID = 2
	}()
	return join(sb)
}

func u0631() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mm(mp)
		ts[0].ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0632() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(2*mid.MSec, -lib.Sec, mid.Twice, 2*lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0633() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mstr(lib.Cs+lib.Cs, lib.Cs, ("lit"))
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0634() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mcx
		go f(1<<3, lib.Cf*2)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0635() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mstr("a"+"b", string(rune(65)), mid.Word+"s", ("lit"))
		e.ID = 2
	}()
	return join(sb)
}

func u0636() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Ms("")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0637() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mrune(mid.Twice, mid.Letter, mid.Letter)
		<-d
	}()
	return join(sb)
}

func u0638() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil)
	}()
	return join(sb)
}

func u0639() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		lib.T.Mst(t)
		t.ID = 2
	}()
	return join(sb)
}

func u0640() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Msl(sl[:1])
		ts[1].ID = 2
		k = 0
		sl[0] = 99
	}()
	return join(sb)
}

func u0641() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mmix3(lib.Mix3())
		e.ID = 2
	}()
	return join(sb)
}

func u0642() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		g.M((5), lib.Ci*1000, 5)
		g.ID = 2
	}()
	return join(sb)
}

func u0643() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		for i := 0; i < 2; i++ {
			defer ts[k].Mi(i, mid.Twice)
		}
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0644() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Ms(mid.Greeting+"!", "a"+"b"+"c")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0645() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(mid.Twice)
		t.ID = 2
	}()
	return join(sb)
}

func u0646() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, lib.Cs+lib.Cs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0647() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mi('r', lib.Cr*2)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0648() string {
	var sb []string
	func() {
		xi := 11
		defer lib.MkT(1, &sb, nil).Mfn(func() int { return xi }, func() int { return 3 })
		xi = 99
	}()
	return join(sb)
}

func u0649() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(nil, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0650() string {
	var sb []string
	func() {
		sl := []int{1, 2, 3}
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Msl(sl[:1])
		e.ID = 2
		sl[0] = 99
	}()
	return join(sb)
}

func u0651() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mp()
		p.ID = 2
	}()
	return join(sb)
}

func u0652() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Merr(nil, errors.New("e"), nil, errors.New("e"))
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0653() string {
	var sb []string
	func() {
		xf := 2.25
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mf
		defer f(lib.Cf*2, xf)
		t.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0654() string {
	var sb []string
	func() {
		fn := func() int { return 9 }
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mfn(nil, fn, func() int { return 3 })
		e.ID = 2
		fn = nil
	}()
	return join(sb)
}

func u0655() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mrune(65, lib.Cr+1, -(-65), 'r')
		e.ID = 2
	}()
	return join(sb)
}

func u0657() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, `raw`+"b", mid.Greeting+"!")
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0658() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(2 * lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0659() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		go lib.MkT(1, &sb, d).Merr(xe, xe, errors.New("e"), xe)
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0660() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb('a'|1, lib.Cr)
		t.ID = 2
	}()
	return join(sb)
}

func u0661() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mrune(lib.Ci+1, mid.Twice, ('r'))
		e.ID = 2
	}()
	return join(sb)
}

func u0662() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Msl()
		e.ID = 2
	}()
	return join(sb)
}

func u0663() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mmix3(t, lib.Ci, lib.Str("c"), !mid.Flag)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0664() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mfix((7), lib.Cs, 1 < 2, 1/2.0, 1<<3)
		p.ID = 2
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
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mfn(fn, func() int { return xi }, nil, fn)
		ts[0].ID = 2
		xi = 99
		fn = nil
		<-d
	}()
	return join(sb)
}

func u0666() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		h.t.Mst(lib.P{})
		h.t.ID = 2
	}()
	return join(sb)
}

func u0667() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mb(7, lib.Cf*2, 7)
		p.ID = 2
	}()
	return join(sb)
}

func u0668() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Marr([2]byte{1, 2}, [...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2})
		e.ID = 2
	}()
	return join(sb)
}

func u0669() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Marr
		defer f([...]byte{3, 4})
		t.ID = 2
	}()
	return join(sb)
}

func u0670() string {
	var sb []string
	func() {
		xstr := "xstr"
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mstr(("lit"), "a"+lib.Cs, xstr, mid.Word+"s")
		p.ID = 2
		xstr = "changed"
	}()
	return join(sb)
}

func u0671() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mmix(1<<3, lib.Cs, false, lib.Ci+1, nil, mid.Twice, 1<<15+1, 'a'+1)
		p.ID = 2
	}()
	return join(sb)
}

func u0672() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mmix3(lib.Mix3())
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0673() string {
	var sb []string
	func() {
		xi := 11
		lib.Cst.Rec(&sb, nil, byte(xi))
		xi = 99
	}()
	return join(sb)
}

func u0674() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: d}
		go g.M(("lit"), "x"+lib.Cst)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0675() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.Twice, 7/2, 7.5-0.5, 'a')
		g.ID = 2
	}()
	return join(sb)
}

func u0676() string {
	var sb []string
	func() {
		n := 5
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(&n)
		g.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0677() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mstr(lib.Cst+"x", lib.Cs, mid.Word, "a"+"b"+"c")
		e.ID = 2
	}()
	return join(sb)
}

func u0678() string {
	var sb []string
	func() {
		lib.Str("lit").RecS(&sb, nil, lib.Str(mid.Word), lib.Cs+"!", `raw`+"b")
	}()
	return join(sb)
}

func u0679() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mi(-1, 2.0, -(lib.Ci))
		p.ID = 2
	}()
	return join(sb)
}

func u0680() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "a"+"b"+"c", "a"+"b"+"c")
	}()
	return join(sb)
}

func u0681() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mst(lib.P{X: 1}, lib.P{}, lib.P{})
		e.ID = 2
	}()
	return join(sb)
}

func u0682() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		pn := &n
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mmix((9), lib.Cs, lib.B(xi > 3), 0.5, pn, lib.Cf, lib.Ci+1, lib.Cr*2)
		ts[0].ID = 2
		xi = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0683() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mif(lib.N(1))
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0684() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mb(mid.Twice)
		e.ID = 2
	}()
	return join(sb)
}

func u0685() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Merr(errors.New("e"), nil, errors.New("e"), xe)
		e.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0686() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mrune(mid.Letter + 1)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0687() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mst(lib.P{X: 1}, xp, lib.P{1, 2})
		p.ID = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0688() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mf
		go f(lib.Ci+1, float64(x32), 1<<3+0.5, 1<<3+0.5, lib.Ci/5)
		t.ID = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0689() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mcx(1+2i, lib.Cf*2, lib.Ci+2i, lib.Ci+2i)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0690() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: d}
		go g.M(1+lib.C8, 7.0, +7, 1<<lib.Ci>>10)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0691() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr("x"+lib.Cst, ("lit"), string(mid.Greeting))
		e.ID = 2
	}()
	return join(sb)
}

func u0692() string {
	var sb []string
	func() {
		x8 := byte(8)
		xs := lib.Str("xs")
		xr := 'x'
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.M16v(1<<3, x8, 3, 'a'+1, xr, 3, lib.Ci, 'a'+1, 1, mid.Twice/5, xs, !lib.Cb, 'a'*1, 0x7f, 2*lib.Sec, 'z', 'a'+1)
		e.ID = 2
		x8 = 99
		xs = "changed"
		xr = 'y'
	}()
	return join(sb)
}

func u0693() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		xp := lib.P{3, 4}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mmix('b', "a"+"b"+"c", lib.Cb, lib.Ci/5, pn, xp, 1<<15, lib.Ci, lib.Ci+1, lib.Ci)
		ts[1].ID = 2
		k = 0
		pn = nil
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0694() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		g.M(nil, &n, pn, &n)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0695() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(mid.Twice+1, true)
		g.ID = 2
	}()
	return join(sb)
}

func u0696() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Mm(map[string]int{"a": 1}, map[string]int{"a": 1})
		<-d
	}()
	return join(sb)
}

func u0697() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfn()
	}()
	return join(sb)
}

func u0698() string {
	var sb []string
	func() {
		xf := 2.25
		t := lib.T{ID: 1, Log: &sb, D: nil}
		lib.T.Mf(t, 1/2.0, xf, lib.Ci)
		t.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0699() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Marr(t, [...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2})
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0700() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.M16v(t, 'a'+1, 1<<3, -300, 'a'+1, lib.Cr+1, 1<<31, lib.Ci, 1<<63, 0.5, lib.Ci+lib.Cf, "a"+"b", 1 < 2, lib.Cr, mid.Twice+1, lib.Ci+1)
		t.ID = 2
	}()
	return join(sb)
}

func u0701() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M(1.0, xp)
		g.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0702() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(pn, pn, nil, nil)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0703() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Ms(t, "x"+lib.Cst)
		t.ID = 2
	}()
	return join(sb)
}

func u0704() string {
	var sb []string
	func() {
		xf := 2.25
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mfix(-(-1), "a"+lib.Cs, !mid.Flag, xf, (7))
		xf = 99
	}()
	return join(sb)
}

func u0705() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(pn, &n)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0706() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "a"+"b"+"c", ("lit"))
	}()
	return join(sb)
}

func u0707() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mb(^0&0x7f, ^0&0x7f, 0x7f)
		p.ID = 2
	}()
	return join(sb)
}

func u0708() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Ci+1, 2*lib.Sec+lib.Ci, mid.Twice, lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0709() string {
	var sb []string
	func() {
		lib.Str("lit").RecS(&sb, nil, "a"+("b"+"c"))
	}()
	return join(sb)
}

func u0710() string {
	var sb []string
	func() {
		defer lib.Cst.Rec(&sb, nil, 1<<lib.Ci>>10, 'z'-1, lib.C8+1)
	}()
	return join(sb)
}

func u0711() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mrune('r', -(-65), lib.Cr+1)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0712() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mbool(!lib.Cb, lib.Cb, lib.Cs == "cs", 1 < 2)
	}()
	return join(sb)
}

func u0713() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mi(-1)
		p.ID = 2
	}()
	return join(sb)
}

func u0714() string {
	var sb []string
	func() {
		xi := 11
		n := 5
		pn := &n
		lib.MkT(1, &sb, nil).M17(-(lib.Ci), (9), 'q', 'z', 'a'+1, lib.Cr*2, -3, lib.Cr*2, lib.Ci, lib.Cf*2, "x"+lib.Cst, 1 < 2 || lib.Cb, mid.Letter, byte(xi), (5), 'a'+1.0, pn)
		xi = 99
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0715() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M('a'+1, lib.Cr*2)
		g.ID = 2
	}()
	return join(sb)
}

func u0716() string {
	var sb []string
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(1+lib.C8, 'a'+'b'-'a', lib.Cr)
		g.ID = 2
	}()
	return join(sb)
}

func u0717() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Many(lib.C8, mid.Letter)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0718() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Marr([...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2})
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0719() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Ms()
		p.ID = 2
	}()
	return join(sb)
}

func u0720() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mm
		defer f(map[string]int{"a": 1}, nil)
		t.ID = 2
	}()
	return join(sb)
}

func u0721() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr(`raw`, "lit", lib.Cs+"?")
		e.ID = 2
	}()
	return join(sb)
}

func u0722() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mst(xp, xp, xp, lib.P{})
		xp.X = 99
	}()
	return join(sb)
}

func u0723() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Mdur(5, mid.Twice, mid.MSec, lib.Sec)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0724() string {
	var sb []string
	func() {
		x8 := byte(8)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mmix(t, x8, mid.Greeting+"!", 1 < 2, 0.5, nil, 1.0)
		t.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0725() string {
	var sb []string
	func() {
		n := 5
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mmix(lib.C8, lib.Cs+lib.Cs, lib.Ci > 3, lib.Ci+1, &n, lib.C8, 1<<15+1)
		h.t.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0726() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Many(lib.P{1, 2}, nil, lib.Cs)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0727() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Ms()
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0728() string {
	var sb []string
	func() {
		lib.MkT(1, &sb, nil).Mf(lib.Cf)
	}()
	return join(sb)
}

func u0729() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		n := 5
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M17(1, 'b', lib.Ci+1, lib.Ci+1, 'q', 3, -(lib.Ci), 'a'+1, x32, lib.Ci+lib.Cf, lib.Cs, mid.Twice > 3, mid.Letter+1, 1+lib.C8, lib.Sec, lib.Cf, &n)
		e.T.ID = 2
		x32 = 99
		n = 99
	}()
	return join(sb)
}

func u0730() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mif
		defer f(nil, lib.N(1))
		t.ID = 2
	}()
	return join(sb)
}

func u0731() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		t.Mrune(lib.Cr, ('r'), lib.Cr+1, mid.Twice)
		t.ID = 2
	}()
	return join(sb)
}

func u0732() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mmix((9), lib.Str(mid.Word), !lib.Cb, 1<<3, nil, 1<<3, mid.Twice)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0733() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Mmix3(lib.Mix3())
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0734() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		ts[k].Merr(errors.New("e"))
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0735() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mst(xp)
		e.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0736() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Marr([...]byte{3, 4})
	}()
	return join(sb)
}

func u0737() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, lib.Cf*2, lib.Cr+1)
		xs = "changed"
	}()
	return join(sb)
}

func u0738() string {
	var sb []string
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		defer g.M(1 < 2, 1 < 2 || lib.Cb)
		g.ID = 2
	}()
	return join(sb)
}

func u0739() string {
	var sb []string
	func() {
		g := lib.G[lib.B]{ID: 1, Log: &sb, D: nil}
		defer g.M(1 < 2 || lib.Cb, !mid.Flag, lib.Cs == "cs", true)
		g.ID = 2
	}()
	return join(sb)
}

func u0740() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		ts[k].Mcx(lib.Ci + 2i)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0741() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mi(lib.Two())
		p.ID = 2
	}()
	return join(sb)
}

func u0742() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Mm(nil)
		<-d
	}()
	return join(sb)
}

func u0743() string {
	var sb []string
	func() {
		n := 5
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		e.Mmix('b', "a"+("b"+"c"), lib.Ci > 3, lib.Ci+1, &n, mid.Greeting, 1<<15+1, mid.Twice, 1<<15, lib.Cr*2)
		e.T.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0744() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Ci+1, -lib.Sec, lib.Sec+1, lib.Sec)
		g.ID = 2
	}()
	return join(sb)
}

func u0745() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mcx(1 + 2i)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0746() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Mb(lib.Cr)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0747() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms(mid.Word+"s", lib.Cs+"!")
		t.ID = 2
	}()
	return join(sb)
}

func u0748() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, mid.Word+"s", mid.Word)
	}()
	return join(sb)
}

func u0749() string {
	var sb []string
	func() {
		i64s := []int64{7, 8}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		for i := 0; i < 2; i++ {
			defer (*p).Mi(i, i64s...)
		}
		p.ID = 2
		i64s[0] = 99
	}()
	return join(sb)
}

func u0750() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mst(lib.P{X: 1}, xp)
		ts[1].ID = 2
		k = 0
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0751() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mb(t, -(-1))
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0752() string {
	var sb []string
	func() {
		xb := lib.B(true)
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.M16v(1, lib.C8, 3, 9, lib.Ci+1, 1<<31, lib.Ci, 'a'+1, lib.Cf, 'a'+1.5, `raw`, xb, 'r', mid.Twice, 2*lib.Sec, mid.Twice)
		e.T.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0753() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].M17(1, 'a'+1, lib.Ci, lib.Ci+1, 3, 3, 5, lib.Cr*2, 1/2.0, lib.Ci+lib.Cf, lib.Cst, false, 'r', lib.Ci, -lib.Sec, lib.Cst, nil)
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0754() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mrune(65, 'r', 65)
		t.ID = 2
	}()
	return join(sb)
}

func u0755() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(pn, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0756() string {
	var sb []string
	func() {
		xr := 'x'
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mrune(mid.Twice, xr, -(-65), mid.Twice)
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
		xr = 'y'
	}()
	return join(sb)
}

func u0757() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mmix3(lib.Mix3())
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0758() string {
	var sb []string
	func() {
		xi := 11
		xr := 'x'
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.M16v(-2, lib.Ci+1, -300, 9, xr, lib.Ci, lib.Cr*2, lib.Ci, lib.Ci/5, 'a'+1.5, "x"+lib.Cst, 1 < 2, 1<<3, byte(xi), 5, 1<<15)
		p.ID = 2
		xi = 99
		xr = 'y'
	}()
	return join(sb)
}

func u0759() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Ci+1, 'a'|1, x8, lib.Cf*2)
		g.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0760() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mbool(t, 1 < 2 || lib.Cb, !lib.Cb, lib.Cb && true)
		t.ID = 2
	}()
	return join(sb)
}

func u0761() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Mstr("lit", ("lit"), ("lit"))
		<-d
	}()
	return join(sb)
}

func u0762() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		defer lib.MkT(1, &sb, nil).Many(xp, mid.Letter+1)
		xp.X = 99
	}()
	return join(sb)
}

func u0763() string {
	var sb []string
	func() {
		n := 5
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mmix(lib.Ci+1, "a"+"b", (true), lib.Ci, &n, lib.Cf, mid.Twice, lib.Ci, 9)
		p.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0764() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Ms(lib.Str("c"), "x"+lib.Cst)
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0765() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mstr(lib.Cs+lib.Cs, "a"+"b"+"c", ("lit"), string(mid.Greeting))
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0767() string {
	var sb []string
	func() {
		xi := 11
		defer lib.MkT(1, &sb, nil).Mfn(nil, func() int { return xi })
		xi = 99
	}()
	return join(sb)
}

func u0768() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(0x7f)
		t.ID = 2
	}()
	return join(sb)
}

func u0769() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix('a'+'b'-'a', mid.Greeting+"!", lib.Cb, 1/2.0, lib.Cst)
		t.ID = 2
	}()
	return join(sb)
}

func u0770() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mdur(lib.Ci+1, mid.Twice, 5, 2*mid.MSec)
	}()
	return join(sb)
}

func u0771() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.MkT(1, &sb, d).Mfn(nil, func() int { return 3 })
		<-d
	}()
	return join(sb)
}

func u0772() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].Mrune('a'+1, mid.Twice)
		ts[0].ID = 2
		<-d
	}()
	return join(sb)
}

func u0773() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.M16v(-(lib.Ci), lib.C8, 'q', 'z', lib.Cr+1, lib.Ci+1, lib.Ci+1, lib.Ci, lib.Ci/5, lib.Ci+lib.Cf, lib.Cs, mid.Flag, 'a'+lib.Ci, 'a'+lib.Ci, lib.Ci, 'a'+1)
		e.ID = 2
	}()
	return join(sb)
}

func u0774() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mrune(lib.Ci+1, mid.Letter+1)
		t.ID = 2
	}()
	return join(sb)
}

func u0775() string {
	var sb []string
	func() {
		n := 5
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		e.Mp(nil, &n)
		e.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0776() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mrune('a'+1, 'a'+1, mid.Twice, ('r'), lib.Cr)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0777() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xe := errors.New("xe")
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Merr(xe, nil)
		e.ID = 2
		xe = nil
		<-d
	}()
	return join(sb)
}

func u0778() string {
	var sb []string
	func() {
		n := 5
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mp(nil, &n)
		e.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0779() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xb := lib.B(true)
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mfix(7, mid.Word+"s", xb, mid.Twice, 7)
		p.ID = 2
		xb = !xb
		<-d
	}()
	return join(sb)
}

func u0780() string {
	var sb []string
	func() {
		xb := lib.B(true)
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mmix(lib.C8, `raw`+"b", xb, -lib.Cf, nil, mid.Letter, 1<<15+1)
		xb = !xb
	}()
	return join(sb)
}

func u0781() string {
	var sb []string
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: nil}}
		defer h.t.Mmix((9), "a"+lib.Cs, mid.Twice > 3, lib.Cf, nil, -(1), 'a'+1)
		h.t.ID = 2
	}()
	return join(sb)
}

func u0782() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: d}, Extra: 5}
		go e.Ms("lit", mid.Greeting+"!", lib.Cst+"x", "a"+("b"+"c"))
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0783() string {
	var sb []string
	func() {
		xn := lib.N(4)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mif(lib.N(1), nil, xn)
		t.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0784() string {
	var sb []string
	func() {
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mstr(("lit"), "a"+"b", ("lit"), "a"+"b"+"c")
		e.ID = 2
	}()
	return join(sb)
}

func u0785() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mb(lib.Bytes3())
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0786() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		ts[0].Mrune(65, 'a'*1, mid.Twice)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0787() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: d}}
		go ts[0].M17(-2, lib.Ci+1, 'q', mid.Twice, lib.Ci+1, lib.Ci+1, lib.Ci, 3, (0.5), 1<<3+0.5, "a"+"b"+"c", !true, xr, 7.0, mid.MSec+1, mid.Twice+1, nil)
		ts[0].ID = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0788() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Mbool(mid.Twice > 3, 1 < 2, !true)
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0789() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: d}
		go g.M(mid.Greeting, "")
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0790() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mstr("a"+lib.Cs, "a"+"b"+"c", mid.Word, ("lit"), mid.Word, lib.Cs)
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0791() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, "x"+lib.Cst)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0792() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Marr([...]byte{3, 4}, [2]byte{1, 2})
		t.ID = 2
	}()
	return join(sb)
}

func u0793() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Mi(lib.Two())
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0794() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mp(pn)
		e.T.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0795() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go lib.T.Mp(t)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0796() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.Many(1<<3, lib.P{1, 2}, lib.Sec*2, 7)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0797() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xc := complex64(1 + 1i)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}}
		go e.Mcx('a'+1, xc, lib.Ci+2i, 'a'+1)
		e.ID = 2
		xc = 9
		<-d
	}()
	return join(sb)
}

func u0798() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.Rec(&sb, d, 7.5-0.5, 1<<3, lib.Ci*2)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0800() string {
	var sb []string
	func() {
		defer lib.MkT(1, &sb, nil).Mbool(true, !mid.Flag)
	}()
	return join(sb)
}

func u0801() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mst(lib.P{X: 1}, xp, lib.P{1, 2})
		p.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0802() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		e.Mmix(x8, "a"+"b"+"c", lib.Ci > 3, (0.5), nil, !lib.Cb, 'z')
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0803() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[byte]{ID: 1, Log: &sb, D: d}
		go g.M(1<<3, 1<<lib.Ci>>10)
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0804() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(('a' + 1), ('a' + 1))
		t.ID = 2
	}()
	return join(sb)
}

func u0805() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mst
		go f(lib.P{}, lib.P{1, 2}, xp, lib.P{})
		t.ID = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0806() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Ms("", "a"+("b"+"c"))
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0807() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).Mfn(func() int { return 3 })
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0808() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Ms("a" + lib.Cs)
		<-d
	}()
	return join(sb)
}

func u0809() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mf(lib.Ci, float64(x32), lib.Ci/5, lib.Ci+1)
		e.ID = 2
		x32 = 99
	}()
	return join(sb)
}

func u0810() string {
	var sb []string
	func() {
		x8 := byte(8)
		g := lib.G[byte]{ID: 1, Log: &sb, D: nil}
		defer g.M(1<<lib.Ci>>10, x8, lib.Cr)
		g.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0811() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Mf(mid.Twice, 'a', (2.5), 1<<3+0.5, 1)
		p.ID = 2
	}()
	return join(sb)
}

func u0812() string {
	var sb []string
	func() {
		xi := 11
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, mid.Twice+1, byte(xi))
		xi = 99
		xs = "changed"
	}()
	return join(sb)
}

func u0813() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		g := lib.G[*int]{ID: 1, Log: &sb, D: nil}
		defer g.M(pn, pn)
		g.ID = 2
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0814() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix(1+lib.C8, lib.Cs+"!", lib.Ci > 3, lib.Ci+lib.Cf, mid.Twice)
		t.ID = 2
	}()
	return join(sb)
}

func u0815() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mi(lib.Two())
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0816() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go (*p).M16v('a'+1, 9, -300, lib.Ci, 'a'+1, 'a'+1, mid.Twice, lib.Ci+1, -lib.Cf, lib.Ci/5, mid.Word, false, lib.Ci+1, 'a', lib.Ci*1000, 'a'+1, 1<<15+1, 1<<15+1)
		p.ID = 2
		<-d
	}()
	return join(sb)
}

func u0817() string {
	var sb []string
	func() {
		lib.T{ID: 1, Log: &sb, D: nil}.Marr([...]byte{3, 4}, [...]byte{3, 4}, [2]byte{1, 2}, [2]byte{1, 2})
	}()
	return join(sb)
}

func u0818() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mfix((7), lib.Cs, lib.Cb && true, mid.Twice/5, 'a'+1)
		t.ID = 2
	}()
	return join(sb)
}

func u0819() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Many(1 < 2)
		t.ID = 2
	}()
	return join(sb)
}

func u0820() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Marr([2]byte{1, 2}, [...]byte{3, 4}, [2]byte{1, 2}, [...]byte{3, 4})
		p.ID = 2
	}()
	return join(sb)
}

func u0821() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xi := 11
		xr := 'x'
		xd := lib.Dur(3)
		n := 5
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.M17(lib.Ci, (9), 'a'+1, 'a'+1, xr, lib.Ci, lib.Ci+1, 'a'+1, 'a'+1, mid.Twice/5, "x"+lib.Cst, lib.B(xi > 3), mid.Twice, 7, xd, 1<<3, &n)
		t.ID = 2
		xi = 99
		xr = 'y'
		xd = 99
		<-d
	}()
	return join(sb)
}

func u0822() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Mstr("a"+"b", mid.Word+"s", "a"+"b", "a"+"b", "lit")
		<-d
	}()
	return join(sb)
}

func u0823() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer t.Mf(1<<3, 1, lib.Ci/5, 1, mid.Twice/5)
		t.ID = 2
	}()
	return join(sb)
}

func u0824() string {
	var sb []string
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: nil}}
		defer m["k"].Marr([2]byte{1, 2})
		m["k"] = lib.T{ID: 2, Log: &sb, D: nil}
	}()
	return join(sb)
}

func u0825() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		x32 := float32(0.5)
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Mfix(-(-1), mid.Word, lib.Ci > 3, float64(x32), 7)
		t.ID = 2
		x32 = 99
		<-d
	}()
	return join(sb)
}

func u0826() string {
	var sb []string
	func() {
		n := 5
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Mmix(lib.Ci+1, mid.Greeting, mid.Twice > 3, 1<<3, &n, lib.N(2), 9, lib.Ci+1, lib.Ci+1, 9)
		e.ID = 2
		n = 99
	}()
	return join(sb)
}

func u0827() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Ms("a"+"b"+"c", "a"+"b")
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0828() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		i.Many(int64(5), 'a'+1.0)
		t.ID = 2
	}()
	return join(sb)
}

func u0829() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		go t.M16v('a', lib.C8, -300, 'z', lib.Cr+1, lib.Ci, lib.Cf*2, lib.Ci, -lib.Cf, 1<<3, "", lib.Cb && true, 1<<3, ^0&0x7f, mid.MSec, lib.Ci, mid.Twice)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0830() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mi(mid.Twice, mid.Twice<<2, 5)
		p.ID = 2
	}()
	return join(sb)
}

func u0831() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer (*p).Mdur(1<<3, 1<<3, 2*lib.Sec)
		p.ID = 2
	}()
	return join(sb)
}

func u0832() string {
	var sb []string
	func() {
		defer lib.Str("lit").Rec(&sb, nil, lib.Ci%5)
	}()
	return join(sb)
}

func u0833() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.M16v(lib.Ci, 1<<3, lib.Ci, lib.Ci, 1<<3, lib.Ci, -(lib.Ci), 1<<63, lib.Cf*2, lib.Ci/5, "a"+("b"+"c"), mid.Flag, mid.Letter, lib.Ci+1, -lib.Sec, lib.Ci, lib.Cr*2, 9, lib.Ci+1)
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0834() string {
	var sb []string
	func() {
		n := 5
		pn := &n
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mmix(1<<3, mid.Word, lib.Ci > 3, 1, pn, 'a'+1, 1<<15)
		n = 99
		pn = nil
	}()
	return join(sb)
}

func u0836() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		i.Ms(lib.Str("c"), `raw`+"b")
		t.ID = 2
	}()
	return join(sb)
}

func u0837() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.RecS(&sb, nil, "a"+("b"+"c"), `raw`)
		xs = "changed"
	}()
	return join(sb)
}

func u0838() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.T{ID: 1, Log: &sb, D: d}.Many()
		<-d
	}()
	return join(sb)
}

func u0839() string {
	var sb []string
	func() {
		xe := errors.New("xe")
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Merr(nil, nil, errors.New("e"), xe)
		e.T.ID = 2
		xe = nil
	}()
	return join(sb)
}

func u0840() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Mp()
		p.ID = 2
	}()
	return join(sb)
}

func u0841() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		var i lib.IM = t
		go i.Many('a' + 1)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0842() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mmix3(lib.Mix3())
		e.ID = 2
	}()
	return join(sb)
}

func u0843() string {
	var sb []string
	func() {
		x32 := float32(0.5)
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mfix('a', mid.Word, false, float64(x32), -(1))
		ts[0].ID = 2
		x32 = 99
	}()
	return join(sb)
}

func u0844() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mstr("a"+"b"+"c", string(mid.Greeting), "a"+"b"+"c")
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0845() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.M16v(1, 'a'+1, 1<<9, lib.Ci+1, 3, lib.Ci+1, lib.Cr*2, lib.Ci+1, lib.Ci+1, 1/2.0, lib.Cs+"!", true, -(-65), x8, lib.Ci*1000, 'a'+1, 'z', lib.Ci, 1<<15)
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0846() string {
	var sb []string
	func() {
		xf := 2.25
		g := lib.G[float64]{ID: 1, Log: &sb, D: nil}
		g.M(1<<3, xf, lib.Cf*2, lib.Ci)
		g.ID = 2
		xf = 99
	}()
	return join(sb)
}

func u0847() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mi(lib.Ci, 'a'+1, -(lib.Ci))
		e.ID = 2
	}()
	return join(sb)
}

func u0848() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		defer g.M("lit")
		g.ID = 2
	}()
	return join(sb)
}

func u0849() string {
	var sb []string
	func() {
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		p.Mrune(65, 'a'+lib.Ci, 'a'+lib.Ci, mid.Letter+1)
		p.ID = 2
	}()
	return join(sb)
}

func u0850() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mdur(5)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0851() string {
	var sb []string
	func() {
		xp := lib.P{3, 4}
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mst(xp, xp, xp)
		e.T.ID = 2
		xp.X = 99
	}()
	return join(sb)
}

func u0852() string {
	var sb []string
	func() {
		g := lib.G[lib.Dur]{ID: 1, Log: &sb, D: nil}
		defer g.M(5, 2*lib.Sec, 2*lib.Sec, (5))
		g.ID = 2
	}()
	return join(sb)
}

func u0853() string {
	var sb []string
	func() {
		xn := lib.N(4)
		e := mid.E2{mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}}
		defer e.Mif(nil, xn)
		e.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0854() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xp := lib.P{3, 4}
		p := &lib.T{ID: 1, Log: &sb, D: d}
		go p.Mst(lib.P{X: 1}, xp, lib.P{})
		p.ID = 2
		xp.X = 99
		<-d
	}()
	return join(sb)
}

func u0855() string {
	var sb []string
	func() {
		g := lib.G[any]{ID: 1, Log: &sb, D: nil}
		defer g.M('a'+1, nil)
		g.ID = 2
	}()
	return join(sb)
}

func u0856() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mstr(("lit"), mid.Word, lib.Cs+"?")
		e.ID = 2
	}()
	return join(sb)
}

func u0857() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, "x"+lib.Cst, "a"+"b"+"c", lib.Cs)
	}()
	return join(sb)
}

func u0858() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mdur(2*mid.MSec, (5), 2*lib.Sec+lib.Ci)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0859() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		i.Mfix(lib.Cr, mid.Greeting, lib.Cs == "cs", 'a', mid.MSec)
		t.ID = 2
	}()
	return join(sb)
}

func u0860() string {
	var sb []string
	func() {
		x8 := byte(8)
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Many(lib.Ci, mid.Letter+1, x8)
		e.ID = 2
		x8 = 99
	}()
	return join(sb)
}

func u0861() string {
	var sb []string
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: nil}, lib.T{ID: 1, Log: &sb, D: nil}}
		k := 1
		defer ts[k].Ms()
		ts[1].ID = 2
		k = 0
	}()
	return join(sb)
}

func u0862() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		n := 5
		pn := &n
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mp
		go f(pn, nil)
		t.ID = 2
		pn = nil
		<-d
	}()
	return join(sb)
}

func u0863() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mi
		for i := 0; i < 2; i++ {
			defer f('r')
		}
		t.ID = 2
	}()
	return join(sb)
}

func u0864() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mmix3
		defer f(lib.Mix3())
		t.ID = 2
	}()
	return join(sb)
}

func u0865() string {
	var sb []string
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mcx(1 << 3)
		e.T.ID = 2
	}()
	return join(sb)
}

func u0867() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		defer e.Ms()
		e.ID = 2
	}()
	return join(sb)
}

func u0868() string {
	var sb []string
	func() {
		mp := map[string]int{"k": 1}
		p := &lib.T{ID: 1, Log: &sb, D: nil}
		defer p.Mm(nil, mp)
		p.ID = 2
		mp["k"] = 99
	}()
	return join(sb)
}

func u0869() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Ms(lib.Cs+"!", lib.Cs, mid.Word+"s")
	}()
	return join(sb)
}

func u0871() string {
	var sb []string
	func() {
		xi := 11
		fn := func() int { return 9 }
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mfn(func() int { return xi }, fn)
		ts[0].ID = 2
		xi = 99
		fn = nil
	}()
	return join(sb)
}

func u0872() string {
	var sb []string
	func() {
		xn := lib.N(4)
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Mif(lib.N(1), xn)
		e.T.ID = 2
		xn = 99
	}()
	return join(sb)
}

func u0873() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		go lib.Cst.Rec(&sb, d, 7, 'a'+lib.Ci)
		<-d
	}()
	return join(sb)
}

func u0874() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mfix
		defer f(lib.C8, lib.Cs+"!", 1 < 2, 2.5, lib.Sec)
		t.ID = 2
	}()
	return join(sb)
}

func u0875() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Ms([]lib.Str{"x", lib.Cs}...)
		t.ID = 2
	}()
	return join(sb)
}

func u0876() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Merr(errors.New("e"), errors.New("e"))
	}()
	return join(sb)
}

func u0877() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mf(lib.Cf, 1<<3+0.5, lib.Ci/5)
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0878() string {
	var sb []string
	func() {
		defer lib.Str("lit").RecS(&sb, nil, lib.Str("c"), "a"+lib.Cs, mid.Greeting)
	}()
	return join(sb)
}

func u0879() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		var i lib.IM = t
		defer i.Mb(lib.C8 + 1)
		t.ID = 2
	}()
	return join(sb)
}

func u0880() string {
	var sb []string
	func() {
		g := lib.G[lib.Str]{ID: 1, Log: &sb, D: nil}
		defer g.M(lib.Cs, lib.Cs)
		g.ID = 2
	}()
	return join(sb)
}

func u0881() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: d}
		go g.M(-(lib.Ci))
		g.ID = 2
		<-d
	}()
	return join(sb)
}

func u0882() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		m := map[string]lib.T{"k": lib.T{ID: 1, Log: &sb, D: d}}
		go m["k"].Mstr(("lit"), lib.Cs+"?")
		m["k"] = lib.T{ID: 2, Log: &sb, D: d}
		<-d
	}()
	return join(sb)
}

func u0883() string {
	var sb []string
	func() {
		xb := lib.B(true)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mfix(t, lib.Ci, lib.Cst+"x", xb, 2.5, 7/2.0)
		t.ID = 2
		xb = !xb
	}()
	return join(sb)
}

func u0884() string {
	var sb []string
	func() {
		e := mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}, Extra: 5}
		e.Mp(nil, nil, nil)
		e.ID = 2
	}()
	return join(sb)
}

func u0885() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M(2.0)
		g.ID = 2
	}()
	return join(sb)
}

func u0886() string {
	var sb []string
	func() {
		defer lib.T{ID: 1, Log: &sb, D: nil}.Mcx()
	}()
	return join(sb)
}

func u0887() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		ts := [2]lib.T{lib.T{ID: 1, Log: &sb, D: d}, lib.T{ID: 1, Log: &sb, D: d}}
		k := 1
		go ts[k].Mm(map[string]int{"a": 1})
		ts[1].ID = 2
		k = 0
		<-d
	}()
	return join(sb)
}

func u0888() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		h := struct{ t lib.T }{lib.T{ID: 1, Log: &sb, D: d}}
		go h.t.Mf(lib.Ci/5, 1e3)
		h.t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0889() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := mid.EP{T: &lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mf('a'+1, 1<<3)
		e.T.ID = 2
		<-d
	}()
	return join(sb)
}

func u0890() string {
	var sb []string
	func() {
		ts := []lib.T{lib.T{ID: 1, Log: &sb, D: nil}}
		defer ts[0].Mif(lib.N(1), lib.N(1), lib.N(1))
		ts[0].ID = 2
	}()
	return join(sb)
}

func u0891() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xr := 'x'
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Mrune(mid.Twice, xr)
		e.ID = 2
		xr = 'y'
		<-d
	}()
	return join(sb)
}

func u0892() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		t := lib.T{ID: 1, Log: &sb, D: d}
		f := t.Mrune
		go f(-(-65), mid.Twice, lib.Ci+1, 65)
		t.ID = 2
		<-d
	}()
	return join(sb)
}

func u0893() string {
	var sb []string
	func() {
		t := lib.T{ID: 1, Log: &sb, D: nil}
		defer lib.T.Mrune(t, 'r', 'a'+lib.Ci, mid.Letter, mid.Letter)
		t.ID = 2
	}()
	return join(sb)
}

func u0894() string {
	var sb []string
	func() {
		xs := lib.Str("xs")
		defer xs.Rec(&sb, nil, lib.C8+1, 'a'|1, lib.Ci)
		xs = "changed"
	}()
	return join(sb)
}

func u0895() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: d}}
		go e.Many(7, 'a'+1)
		e.ID = 2
		<-d
	}()
	return join(sb)
}

func u0896() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		defer e.Many()
		e.ID = 2
	}()
	return join(sb)
}

func u0897() string {
	var sb []string
	func() {
		e := &mid.E{T: lib.T{ID: 1, Log: &sb, D: nil}}
		e.Merr(errors.New("e"), errors.New("e"), errors.New("e"))
		e.ID = 2
	}()
	return join(sb)
}

func u0898() string {
	var sb []string
	func() {
		xf := 2.25
		xs := lib.Str("xs")
		xb := lib.B(true)
		t := lib.T{ID: 1, Log: &sb, D: nil}
		f := t.Mfix
		defer f(-(-1), xs, xb, xf, 'a'+1)
		t.ID = 2
		xf = 99
		xs = "changed"
		xb = !xb
	}()
	return join(sb)
}

func u0899() string {
	var sb []string
	d := make(chan bool, 4)
	func() {
		xs := lib.Str("xs")
		go xs.RecS(&sb, d, lib.Str(mid.Word), lib.Cs)
		xs = "changed"
		<-d
	}()
	return join(sb)
}

func u0900() string {
	var sb []string
	func() {
		g := lib.G[int64]{ID: 1, Log: &sb, D: nil}
		defer g.M(5)
		g.ID = 2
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
	show(204, u0204)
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
	show(867, u0867)
	show(868, u0868)
	show(869, u0869)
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
