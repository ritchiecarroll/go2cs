package lib

type Gen[T any] struct {
	Name string
	Val  T
}

func (g Gen[T]) Get() string   { return "Gen.Get/" + g.Name }
func (g *Gen[T]) Set(s string) { g.Name = s }

type Outer struct{ Gen[string] } // embeds an instantiation of the generic struct

type Plain struct{ Name string }

func (p Plain) Get() string { return "Plain.Get/" + p.Name }

type OuterPlain struct{ Plain } // the same without the generic

func NewOuter() Outer           { return Outer{Gen[string]{"n", "v"}} }
func NewOuterPlain() OuterPlain { return OuterPlain{Plain{"n"}} }
func ViaLib(o Outer) string     { return o.Get() } // the same call inside lib

