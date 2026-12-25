package lib

import "fmt"

var _ fmt.Stringer

type Namer interface { Who() string }
type Both interface { Who() string; Tag(n int) string }
type Shower interface { String() string }

type All struct{ ID string }
type PAll struct{ ID string }
func (r All) Who() string { return "All.Who(" + r.ID + ")" }
func (r All) Tag(n int) string { return "All.Tag(" + r.ID + ")" }
func (r All) String() string { return "All.String(" + r.ID + ")" }
func (r *PAll) Who() string { if r == nil { return "nil PAll" }; return "PAll.Who(" + r.ID + ")" }
func (r *PAll) Tag(n int) string { if r == nil { return "nil PAll" }; return "PAll.Tag(" + r.ID + ")" }
func (r *PAll) String() string { if r == nil { return "nil PAll" }; return "PAll.String(" + r.ID + ")" }

type L0 struct {
	ID string
}
func (r L0) Who() string { return "lib.L0.Who(" + r.ID + ")" }
func (r *L0) Tag(n int) string { if r == nil { return "nil lib.L0.Tag" }; return "lib.L0.Tag(" + r.ID + ")" }

type P1[X any] struct {
	ID string
	L0
	Stringer fmt.Stringer
	V X
}
func (r P1[X]) String() string { return "lib.P1.String(" + r.ID + ")" }

func CallNamer(i Namer) string { return i.Who() + " " }
func CallBoth(i Both) string { return i.Who() + " " + i.Tag(1) + " " }
func CallShower(i Shower) string { return i.String() + " " }
