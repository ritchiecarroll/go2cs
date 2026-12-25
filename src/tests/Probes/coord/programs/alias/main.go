package main

import (
	"fmt"

	"example.com/alias/lib"
)

type TA = lib.Tri

type XA struct{ TA }

type Z struct{ lib.Tri }

type WZ struct{ Z }

// S12 reaches the interface twice, at two depths, once under the alias: Go selects XA's.
type S12 struct {
	XA
	WZ
}

func (s *S12) A() string { return "own A" }

func main() {
	s := &S12{XA{lib.Impl{S: "near"}}, WZ{Z{lib.Impl{S: "far"}}}}
	var t lib.Tri = s
	fmt.Println(t.A(), t.B(), t.C(), s.B(), s.WZ.B())
}
