package lib

import "t2/lib2"

type T struct {
	lib2.Inner
	lib2.U
}
type TR struct {
	lib2.U
	lib2.Inner
}
type TP struct {
	lib2.Inner
	*lib2.U
}
type TPI struct {
	*lib2.Inner
	lib2.U
}
type TPP struct {
	*lib2.Inner
	*lib2.U
}
type TM struct {
	lib2.Inner
	lib2.P
}
type TMP struct {
	lib2.Inner
	*lib2.P
}
type TI struct {
	lib2.Inner
	lib2.Decoder
}
type TB struct {
	lib2.Inner
	lib2.B
}
type TBI struct {
	lib2.Inner2
	lib2.BInner
}
type own struct{ lib2.U }
type TO struct {
	lib2.Inner2
	own
}
type TPO struct {
	lib2.Inner2
	*own
}

func NewTPO() *TPO { return &TPO{own: &own{}} }

type mine struct{ s string }

func (mine) Decode() string { return "mine" }

type TMine struct {
	lib2.Inner
	mine
}
type TMinePtr struct {
	lib2.Inner
	*mine
}

func NewTMinePtr() *TMinePtr { return &TMinePtr{mine: &mine{}} }

type pmine struct{ s string }

func (p *pmine) Decode() string { return "pmine" + p.s }

type TPMine struct {
	lib2.Inner
	pmine
}
type TOne struct{ lib2.Inner }
type TOneP struct{ *lib2.Inner }
type TPIn struct {
	lib2.Inner2
	lib2.PInner
}
type TH struct {
	lib2.Inner2
	lib2.Hidden
}
type Far struct{ T }
type G[X any] struct {
	lib2.Inner
	lib2.U
	V X
}
type D T
