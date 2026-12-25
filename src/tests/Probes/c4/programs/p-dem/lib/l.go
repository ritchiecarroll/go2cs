package lib

type Marker interface{ mark() }
type M struct{}

func (M) mark() {}

type O struct{}
type Gen[T any] struct{}

func (Gen[T]) mark() {}

func Take(m Marker) string { m.mark(); return "taken" }
