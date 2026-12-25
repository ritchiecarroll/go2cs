// Uses of a defined type over a struct that reaches another package's hidden interface.
package main

import (
	"fmt"

	"dd3/lib"
	"dd3/mid"
)

type hider interface{ Hid() string }

type w struct{ lib.X }

type D w

type shadow struct{ lib.X }

func (shadow) Hid() string { return "shadow's own" }

type DS shadow

type deep struct {
	lib.Z
	lib.B
}

type DD deep

type pw struct{ *lib.X }

type DP pw

type DM mid.W

type DPW mid.PW

type both struct {
	lib.Y
	n int
}

type DB both

type g[T any] struct {
	lib.X
	v T
}

type DG g[int]

type GG[T any] g[T]

type holder struct{ D }

type pholder struct{ *DM }

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panic:", r)
		}
	}()
	fmt.Println(name, "|", f())
}

func main() {
	run("01 call", func() string {
		d := D(w{lib.NewX("d")})
		pd := &d
		return d.Hid() + ", " + pd.Hid()
	})
	run("02 interface", func() string {
		d := D(w{lib.NewX("i")})
		var h hider = d
		var a any = &d
		_, ok := a.(hider)
		_, ok2 := a.(error)
		return fmt.Sprint(h.Hid(), ok, ok2)
	})
	run("03 the base's own method is not the defined type's", func() string {
		s := shadow{lib.NewX("s")}
		ds := DS(s)
		var h hider = ds
		return s.Hid() + ", " + ds.Hid() + ", " + h.Hid()
	})
	run("04 two hidden interfaces at two depths", func() string {
		dd := DD(deep{lib.NewZ("z"), lib.NewB("b")})
		var err error = dd
		return dd.Hid() + ", " + dd.Error() + ", " + err.Error()
	})
	run("05 pointer embed", func() string {
		x := lib.NewX("p")
		dp := DP(pw{&x})
		return dp.Hid()
	})
	run("06 nil pointer embed", func() string {
		var dp DP
		return dp.Hid()
	})
	run("07 over a third package's struct", func() string {
		dm := DM(mid.W{X: lib.NewX("m"), N: 4})
		b := lib.NewB("pw")
		dpw := DPW(mid.PW{B: &b})
		var err error = dpw
		return fmt.Sprint(dm.Hid(), dm.N, " ", dpw.Error(), " ", err)
	})
	run("08 an interface of two methods", func() string {
		db := DB(both{lib.NewY(), 1})
		n, err := db.Second(21)
		return fmt.Sprint(db.Hid(), n, err)
	})
	run("09 generic bases", func() string {
		dg := DG(g[int]{lib.NewX("g"), 1})
		gg := GG[string](g[string]{lib.NewX("gg"), "v"})
		var h hider = gg
		return dg.Hid() + ", " + gg.Hid() + ", " + h.Hid()
	})
	run("10 embedded in a struct", func() string {
		h := holder{D(w{lib.NewX("held")})}
		dm := DM(mid.W{X: lib.NewX("pheld")})
		ph := pholder{&dm}
		var i hider = h
		var j hider = ph
		return h.Hid() + ", " + ph.Hid() + ", " + i.Hid() + ", " + j.Hid()
	})
	run("11 method value and expression", func() string {
		d := D(w{lib.NewX("mv")})
		f := d.Hid
		g := D.Hid
		k := (*D).Hid
		d = D(w{lib.NewX("later")})
		return f() + ", " + g(d) + ", " + k(&d)
	})
	run("12 a copy is a copy", func() string {
		d := D(w{lib.NewX("one")})
		e := d
		e.X = lib.NewX("two")
		back := w(d)
		return d.Hid() + ", " + e.Hid() + ", " + back.Hid()
	})
}
