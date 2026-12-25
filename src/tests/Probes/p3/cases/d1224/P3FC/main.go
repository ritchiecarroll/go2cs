package main

import (
	"fmt"

	"P3FC/lib"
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


func (m Mine) String() string { return "mine " + m.Text }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }






func c6() {
	p := lib.Make("one")
	k := lib.Key(p)
	r := lib.Release(k)
	l := lib.Long(r)
	line(6, k, r, lib.Release(l), l.Text)
}






















func c28() {
	x := Mine(lib.Make("x"))
	l := Loc(x)
	l.Cells[0] = 28
	line(28, l.Text, l.Cells, x.Cells, fmt.Sprintf("%T", l))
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






func c38() {
	p := lib.Make("pp")
	pp := &p
	rp := (*lib.Release)(pp)
	rp.Code = 38
	line(38, p.Code, rp.Text)
}



func main() {
	c6()
	c28()
	c32()
	c33()
	c38()
}

