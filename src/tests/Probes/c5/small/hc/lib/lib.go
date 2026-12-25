package lib

type Gen[T any] struct {
	Name string
	Val  T
}

func (g Gen[T]) Get() string  { return "get " + g.Name }
func (g *Gen[T]) Tag() string { return "tag " + g.Name }

type Outer struct{ Gen[string] }
