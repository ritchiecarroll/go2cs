package main

// A field reached through a pointer to a DEFINED type over a struct, where the pointer is reinterpreted from
// unsafe.Pointer: the converter reads such a site through a field property on the pointer (`pd.x`), and a
// defined type declares none of the fields it has, so the property must come from the struct beneath.

import (
	"fmt"
	"unsafe"

	"DefinedTypePointerFields/dtpflib"
)

type info struct{ name string }

// s holds a reference, so its CLR layout is not Go's; d is a defined type over it, and e over d.
type s struct {
	x int
	p *info
}

type d s

type e d

// g is generic: gd is a defined type over an instance of it, gp a generic defined type over it.
type g[T any] struct {
	v T
	n *int
}

type gd g[string]

type gp[T any] g[T]

// ld is a defined type of this package over a FOREIGN struct, whose fields come from metadata.
type ld dtpflib.S

func main() {
	sv := s{x: 1}
	pd := (*d)(unsafe.Pointer(&sv))
	pd.x += 10
	pd.p = &info{"i"}
	fmt.Println("d", sv.x, sv.p.name, pd.x, pd.p.name)

	px := &pd.x
	*px *= 2
	fmt.Println("d address", sv.x, pd.x)

	pe := (*e)(unsafe.Pointer(&sv))
	pe.x *= 3
	fmt.Println("e", sv.x, pe.x, pe.p.name)

	gv := g[string]{v: "g"}
	pg := (*gd)(unsafe.Pointer(&gv))
	pg.v += "!"
	fmt.Println("gd", gv.v, pg.v)

	iv := g[int]{v: 4}
	pi := (*gp[int])(unsafe.Pointer(&iv))
	pi.v *= 10
	fmt.Println("gp", iv.v, pi.v)

	lv := dtpflib.S{X: 5}
	pf := (*dtpflib.D)(unsafe.Pointer(&lv))
	pf.X++
	fmt.Println("foreign", lv.X, pf.X)

	pl := (*ld)(unsafe.Pointer(&lv))
	pl.X *= 7
	fmt.Println("local over foreign", lv.X, pl.X)
}
