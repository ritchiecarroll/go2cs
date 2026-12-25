package main

import (
	"fmt"

	"m7b/lib"
)

// one interface below two struct embeds at different depths, the nearer one through an alias
type TA = lib.Tri

type XA struct{ TA }
type Z struct{ lib.Tri }
type WZ struct{ Z }

type S12 struct {
	XA
	WZ
}

func (s *S12) A() string { return "S12.A" }

func main() {
	s := S12{XA{lib.T3{S: "d1"}}, WZ{Z{lib.T3{S: "d2"}}}}
	var t lib.Tri = &s
	fmt.Println(t.A(), t.B(), t.C(), s.B(), s.WZ.B())
	var bc lib.BC = s
	fmt.Println(bc.B(), bc.C())
}
