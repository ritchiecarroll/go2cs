// Package lib has the method at several depths below its structs, behind fields it does not export.
package lib

type Decoder interface{ Decode() string }

type far0 struct{ s string }

func (far0) Decode() string { return "far" }

type far1 struct{ far0 }
type far2 struct{ far1 }
type far3 struct{ far2 }

// Far has Decode four levels down.
type Far struct{ far3 }

type near0 struct{ s string }

func (near0) Decode() string { return "near" }

type near1 struct{ near0 }

// Near has Decode two levels down.
type Near struct{ near1 }

// Direct declares it.
type Direct struct{ s string }

func (Direct) Decode() string { return "direct" }

type pfar0 struct{ s string }

func (p *pfar0) Decode() string { return "pfar" + p.s }

type pfar1 struct{ pfar0 }
type pfar2 struct{ pfar1 }
type pfar3 struct{ pfar2 }

// PFar has a pointer method four levels down.
type PFar struct{ pfar3 }

type pnear0 struct{ s string }

func (p *pnear0) Decode() string { return "pnear" + p.s }

type pnear1 struct{ pnear0 }

// PNear has a pointer method two levels down.
type PNear struct{ pnear1 }

var last *string

type bfar0 struct{ s string }

// Decode takes the address of its receiver's field.
func (b *bfar0) Decode() string { last = &b.s; return "bfar" + *last }

type bfar1 struct{ bfar0 }
type bfar2 struct{ bfar1 }
type bfar3 struct{ bfar2 }

// BFar has such a method four levels down.
type BFar struct{ bfar3 }

type bnear0 struct{ s string }

// Decode takes the address of its receiver's field.
func (b *bnear0) Decode() string { last = &b.s; return "bnear" + *last }

type bnear1 struct{ bnear0 }

// BNear has such a method two levels down.
type BNear struct{ bnear1 }

type tied struct{ s string }

func (tied) Decode() string { return "tied" }

type ptied struct{ s string }

func (p *ptied) Decode() string { return "ptied" + p.s }

// Go promotes Decode to none of these: two embeds hold it, one or both of them unexported, or two interfaces.
type Tie struct {
	Direct
	tied
}

type HiddenTie struct {
	tied
	ptied
}

type below struct{ HiddenTie }

// DeepTie has the tie two levels down.
type DeepTie struct{ below }

type Decoder2 interface{ Decode() string }

type IfaceTie struct {
	Decoder
	Decoder2
}

// TieOver declares the method its embeds tie for.
type TieOver struct {
	Direct
	tied
}

func (TieOver) Decode() string { return "tieover" }
