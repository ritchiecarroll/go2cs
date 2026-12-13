package plib

import "ForeignNamedPointerFieldIface/innerlib"

// P1 has a NAMED pointer field spelled like its type (the converter emits it as ж<Writer> Writer, the spelling of a
// pointer embed) and an INTERFACE embed that supplies Write. A named field promotes nothing: *P1's Write is WI's.
type P1 struct {
	Writer *innerlib.Writer
	innerlib.WI
}

// P2 has the same named field and a POINTER embed that supplies Write.
type P2 struct {
	Writer *innerlib.Writer
	*innerlib.Inner
}

// P3 has the same named field and a VALUE embed that supplies Write.
type P3 struct {
	Writer *innerlib.Writer
	innerlib.Inner
}

// P4 has only the named field; Write is its own method.
type P4 struct {
	Writer *innerlib.Writer
	in     innerlib.Inner
}

func (p *P4) Write(b []byte) (int, error) { return p.in.Write(b) }

func (p *P4) Counts() (int, int) { return p.in.N(), p.Writer.N() }

func NewP1() (*P1, *innerlib.Inner) {
	in := new(innerlib.Inner)
	return &P1{Writer: new(innerlib.Writer), WI: in}, in
}

func NewP2() *P2 { return &P2{Writer: new(innerlib.Writer), Inner: new(innerlib.Inner)} }

func NewP3() *P3 { return &P3{Writer: new(innerlib.Writer)} }

func NewP4() *P4 { return &P4{Writer: new(innerlib.Writer)} }
