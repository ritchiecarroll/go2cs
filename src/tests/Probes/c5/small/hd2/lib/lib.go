package lib

type Gen[T any] struct {
	Name string
	Val  T
}

func (g Gen[T]) Get() string { return "get " + g.Name }

type Outer struct{ Gen[string] }
