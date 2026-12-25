package lib

type Tagged[T any] interface{ Tag() string }
type Same[A, B any] struct{ S string }

func (s Same[A, B]) Tag() string { return s.S }
