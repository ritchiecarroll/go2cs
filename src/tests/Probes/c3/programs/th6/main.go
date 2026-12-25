package main

import (
	"fmt"

	"th6/lib"
)

type Both interface {
	Who() string
	Tag() string
}
type M struct{ s string }

func (m *M) Who() string { return "M.Who " + m.s }
func (m *M) Tag() string { return "M.Tag " + m.s }

type V struct{ s string }

func (v V) Tag() string { return "V.Tag " + v.s }

type X struct{ n int }

func show(b Both)      { fmt.Println(b.Who(), b.Tag()) }
func showL(b lib.Both) { fmt.Println(b.Who(), b.Tag()) }

var f = &lib.All{S: "f"}

type U struct {
	lib.L
	X
	Both lib.Both
}

func main() { u := U{lib.L{S: "l"}, X{}, f}; show(&u); showL(u) }
