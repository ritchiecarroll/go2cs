// Package lib declares the embedding struct AND the unexported embedded types, so its generator emits Outer's
// promoted forwarders; only the caller is in another package.
package lib

type base struct{ b int }

func (p *base) IncB() { p.b++ }

func (p *base) B() int { return p.b }

type obj struct{ o int }

func (p *obj) IncO() { p.o++ }

func (p obj) O() int { return p.o }

// Outer embeds an unexported VALUE struct and an unexported POINTER struct.
type Outer struct {
	base
	*obj
}

func New() Outer { return Outer{obj: &obj{}} }

// Obj is the control: an EXPORTED pointer embed, whose field is visible across the boundary.
type Obj struct{ n int }

func (p *Obj) IncN() { p.n++ }

func (p *Obj) N() int { return p.n }

type Wrap struct{ *Obj }

func NewWrap() Wrap { return Wrap{&Obj{}} }
