package lib

import "fmt"

type inner struct{ N int }

func (i *inner) Bump(by int) { i.N += by; fmt.Println("bump", i.N) }
func (i inner) Show(s string) { fmt.Println("show", s, i.N) }

type Outer struct {
	inner
	Name string
}

type PtrOuter struct{ *inner }

func NewPtr(n int) PtrOuter { return PtrOuter{&inner{n}} }
func Make(n int) Outer       { return Outer{inner{n}, "o"} }

type Shower interface{ Show(string) }

type Gen[T any] struct{ V T }

func (g *Gen[T]) Set(v T) { g.V = v; fmt.Println("set", g.V) }

type Holds[T any] struct{ Gen[T] }
