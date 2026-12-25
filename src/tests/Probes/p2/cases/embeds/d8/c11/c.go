// Package c11 is one shape.
package c11

import (
	"example.com/probe/lib"
	"fmt"
)

type Sealed struct{ lib.Sealed }
type Doc struct{ Sealed }
type Box struct {
	lib.SealBox
	Sealed int
}

func Run() string {
	d := Doc{Sealed{lib.Seal{"d"}}}
	b := Box{lib.SealBox{lib.Seal{"b"}}, 1}
	f, g := d.Name, b.Name
	return fmt.Sprint(f(), g(), d.Name(), b.Name(), lib.Take(d.Sealed.Sealed), lib.Take(d), lib.Take(b))
}
