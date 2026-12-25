// P3I4 holds neighbours of crypto/mlkem's test shape: a value implementation at a pointer element, a generic struct
// over the same parameter pair, and a function that takes the generic interface itself.
package main

import "fmt"

type encapKey interface{ Bytes() []byte }

type decapKey[E encapKey] interface {
	Bytes() []byte
	EncapsulationKey() E
}

type encKey struct{ b []byte }

func (e *encKey) Bytes() []byte { return e.b }

type venc struct{ b []byte }

func (e venc) Bytes() []byte { return e.b }

// vdec implements the interface by value at a pointer element.
type vdec struct{ ek *encKey }

func (d vdec) Bytes() []byte             { return []byte{7} }
func (d vdec) EncapsulationKey() *encKey { return d.ek }

// vvdec implements it by value at a value element.
type vvdec struct{ ek venc }

func (d vvdec) Bytes() []byte          { return []byte{6} }
func (d vvdec) EncapsulationKey() venc { return d.ek }

// pvdec implements it by pointer at a value element.
type pvdec struct{ ek venc }

func (d *pvdec) Bytes() []byte          { return []byte{5} }
func (d *pvdec) EncapsulationKey() venc { return d.ek }

func show[E encapKey, D decapKey[E]](name string, make func() D) {
	dk := make()
	fmt.Println(name, dk.Bytes(), dk.EncapsulationKey().Bytes())
}

func viaInterface[E encapKey](name string, dk decapKey[E]) {
	fmt.Println(name, dk.Bytes(), dk.EncapsulationKey().Bytes())
}

func main() {
	e := &encKey{b: []byte{3, 4}}
	show("value at pointer", func() vdec { return vdec{e} })
	show("value at value", func() vvdec { return vvdec{venc{[]byte{1}}} })
	show("pointer at value", func() *pvdec { return &pvdec{venc{[]byte{2, 2}}} })
	viaInterface[venc]("interface at value", vvdec{venc{[]byte{4}}})
	viaInterface[venc]("interface at value, pointer", &pvdec{venc{[]byte{4, 4}}})
}
