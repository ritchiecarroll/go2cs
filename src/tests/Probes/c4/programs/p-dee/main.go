package main

import (
	"dee/lib"
	"fmt"
)

type V string

func (v V) Dec() string { return string(v) }

type M struct{ lib.A }

type Same struct {
	M
	lib.A
}
type Cross struct {
	lib.M
	lib.A
}
type Swap struct {
	lib.A
	lib.M
}
type D interface{ Dec() string }
type W struct{ V }
type Mixed struct {
	W
	lib.A
}
type MixedF struct {
	lib.M
	V
}

func main() {
	s := Same{M{V("deep")}, V("near")}
	c := Cross{lib.M{A: V("deep")}, V("near")}
	w := Swap{V("near"), lib.M{A: V("deep")}}
	x := Mixed{W{V("deep")}, V("near")}
	f := MixedF{lib.M{A: V("deep")}, V("near")}
	for _, a := range []lib.A{s, &s, c, &c, w, &w, x, &x, f, &f} {
		fmt.Printf("%T %s %s\n", a, a.Dec(), D(a).Dec())
	}
	for _, a := range []D{s, &s, c, &c, w, &w, x, &x, f, &f} {
		fmt.Printf("%T %s\n", a, a.Dec())
	}
	fmt.Println(s.Dec(), (&s).Dec(), c.Dec(), (&c).Dec(), w.Dec(), x.Dec(), f.Dec())
}
