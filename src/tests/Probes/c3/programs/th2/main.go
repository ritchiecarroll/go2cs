package main

import (
	"fmt"

	"th2/lib"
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
	*M
	*lib.PL
	Both Both
}

func main() { show(&U{&M{"m"}, &lib.PL{}, f}); showL(U{&M{"m"}, &lib.PL{}, f}) }
