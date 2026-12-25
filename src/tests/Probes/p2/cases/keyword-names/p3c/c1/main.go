package main

import (
	"fmt"

	"example.com/probe/far"
	"example.com/probe/lib"
)

type a struct{ *lib.Hidden }
type b struct{ *far.FarHidden }
type c struct{ *lib.OwnP }
type d struct{ *far.FarOwn }
type e struct{ *far.FarGate }
type f struct{ *far.FarGen[int] }
type g[T any] struct {
	*far.FarGen[T]
	*lib.Tag
}
type h struct {
	*far.Far
	*lib.Tag
}
type i struct{ *lib.Deep }
type j struct{ *lib.Own }

func main() {
	d0 := lib.Door{N: "d"}
	hs := &lib.Holds{Gate: d0}
	hd := lib.NewHidden(d0)
	op := lib.NewOwnP("o")
	va, vb := a{&hd}, b{&far.FarHidden{Hidden: &hd}}
	vc, vd := c{&op}, d{&far.FarOwn{OwnP: &op}}
	ve, vf := e{&far.FarGate{Gate: d0}}, f{&far.FarGen[int]{Holds: hs}}
	vg, vh := g[int]{&far.FarGen[int]{Holds: hs}, &lib.Tag{}}, h{&far.Far{Holds: hs}, &lib.Tag{}}
	vi, vj := i{&lib.Deep{Hidden: hd}}, j{&lib.Own{}}
	fmt.Println(lib.Use(va), "|", lib.Use(&va))
	fmt.Println(lib.Use(vb), "|", lib.Use(&vb))
	fmt.Println(lib.Use(vc), "|", lib.Use(&vc))
	fmt.Println(lib.Use(vd), "|", lib.Use(&vd))
	fmt.Println(lib.Use(ve), "|", lib.Use(&ve))
	fmt.Println(lib.Use(vf), "|", lib.Use(&vf))
	fmt.Println(lib.Use(vg), "|", lib.Use(&vg))
	fmt.Println(lib.Use(vh), "|", lib.Use(&vh))
	fmt.Println(lib.Use(vi), "|", lib.Use(&vi))
	fmt.Println(lib.Use(vj), "|", lib.Use(&vj))
}
