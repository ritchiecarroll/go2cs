package lib

type Pub struct{ N int }

type G[T any] struct{ V T }

func Local[T any](v T) any {
	type Item struct{ V T }
	return Item{v}
}
