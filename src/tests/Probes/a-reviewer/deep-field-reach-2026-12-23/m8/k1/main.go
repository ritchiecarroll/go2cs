// Kept: a hidden struct of another package on the way, an exported interface below it.
package main

import (
	"fmt"
	"m8/lib"
)

type S struct{ lib.Box }
type SP struct{ *lib.Box }
type SQ struct{ lib.BoxP }
type ST struct{ lib.BoxT }

func (ST) B() string { return "own B" }

type SD struct{ S }

func main() {
	s := S{lib.NewBox("s")}
	fmt.Println("01", s.Name(), s.Namer.Name())
	var n lib.Namer = s
	_, ok := any(s).(lib.Namer)
	fmt.Println("02", n.Name(), ok)
	bx := lib.NewBox("p")
	sp := SP{&bx}
	n = sp
	fmt.Println("03", sp.Name(), n.Name())
	sq := SQ{lib.NewBoxP("q")}
	n = sq
	fmt.Println("04", sq.Name(), n.Name())
	st := ST{lib.NewBoxT("t")}
	var t lib.Tri = st
	fmt.Println("05", st.A(), st.B(), st.C(), t.A(), t.B(), t.C())
	sd := SD{s}
	n = sd
	fmt.Println("06", sd.Name(), n.Name())
}
