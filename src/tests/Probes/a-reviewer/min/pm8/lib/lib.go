package lib

type Gen[T any] struct {
	Name string
	Val  T
}

func (g *Gen[T]) Tag() string { return "(*Gen).Tag/" + g.Name }
func (g Gen[T]) Get() string  { return "Gen.Get/" + g.Name }

type Outer struct{ Gen[string] }

func NewOuter() Outer { return Outer{Gen[string]{Name: "n", Val: "v"}} }
