// Kept: this package's own wraps, a pointer on the way, a deeper field met first, an alias, the predeclared error.
package main

import (
	"fmt"
	"m8/lib"
)

type wrap struct{ lib.Namer }
type reached struct{ wrap }
type byPtr struct{ *reached }
type near struct {
	*wrap
	lib.Namer
}
type after struct{ *near }
type alias = lib.Namer
type aliasWrap struct{ alias }
type byAlias struct{ aliasWrap }
type c struct{ lib.Namer }
type b struct{ c }
type a struct{ lib.Namer }
type deeperFirst struct {
	b
	a
}
type w struct{ error }
type ownErr struct{ w }
type twri struct{ lib.Tri }
type part struct{ twri }

func (part) A() string { return "part A" }

func main() {
	r := reached{wrap{lib.N{S: "r"}}}
	var n lib.Namer = r
	fmt.Println("01", r.Name(), n.Name())
	bp := byPtr{&r}
	n = bp
	fmt.Println("02", bp.Name(), n.Name())
	af := after{&near{&wrap{lib.N{S: "deep"}}, lib.N{S: "near"}}}
	n = af
	fmt.Println("03", af.Name(), n.Name())
	ba := byAlias{aliasWrap{lib.N{S: "al"}}}
	n = ba
	fmt.Println("04", ba.Name(), n.Name())
	df := deeperFirst{b{c{lib.N{S: "three deep"}}}, a{lib.N{S: "two deep"}}}
	n = df
	fmt.Println("05", df.Name(), n.Name())
	oe := ownErr{w{lib.E{M: "own"}}}
	var e error = oe
	fmt.Println("06", oe.Error(), e)
	p := part{twri{lib.T3{S: "p"}}}
	var t lib.Tri = p
	fmt.Println("07", p.A(), p.B(), p.C(), t.A(), t.B(), t.C())
	_, ok1 := any(df).(lib.Namer)
	_, ok2 := any(oe).(error)
	fmt.Println("08", ok1, ok2)
}
