package main

import (
	"fmt"

	"ForeignDefinedEmbedNames/lib"
	"ForeignDefinedEmbedNames/lib3"
)

// A method of an embedded interface beside a deeper field of its name: Go selects the method, the shallower one. The field
// is below a defined type, which declares no field itself: of this package, of another one, over a chain, through a
// pointer and generic. The struct has an accessor for the field all the same, so the method is implemented explicitly.
type namer interface{ Name() string }
type tagger interface {
	Kind() string
	Tag() string
}
type says struct{}

func (says) Name() string { return "Name()" }
func (says) Kind() string { return "Kind()" }
func (says) Tag() string  { return "Tag()" }

type hInner struct{ Name string }
type hMid struct{ hInner }
type hDef hMid
type hPlain struct{ Name string }
type hOver hPlain
type hGen[T any] struct{ Name T }
type hInst hGen[int]
type h1 struct{ hDef }
type h2 struct{ *hOver }
type h3 struct{ hInst }
type h4 struct{ lib.Def }
type h5 struct{ *lib3.AD10 }
type h6 h4

type w1 struct {
	h1
	namer
}
type w2 struct {
	h2
	namer
}
type w3 struct {
	*h3
	namer
}
type w4 struct {
	h4
	namer
}
type w5 struct {
	h5
	tagger
}
type w6 struct {
	h6
	namer
}

func hidden() {
	s := says{}
	a := w1{h1{hDef{hInner{"field"}}}, s}
	d := w4{h4{lib.NewDef("field")}, s}
	for _, v := range []namer{a, w2{h2{&hOver{"field"}}, s}, w3{&h3{hInst{3}}, s}, d, w6{h6{lib.NewDef("field")}, s}} {
		fmt.Print(v.Name(), " ")
	}
	e := w5{h5{&lib3.AD10{}}, s}
	var t tagger = e
	fmt.Println(t.Kind(), t.Tag(), e.Kind(), a.Name(), a.h1.Name, d.h4.Name)
}
