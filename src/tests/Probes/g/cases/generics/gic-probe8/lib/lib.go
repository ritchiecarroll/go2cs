package lib

type Lesser[T any] interface{ Less(T) bool }

type Ord2[T Lesser[T]] struct{ V T }

func (o Ord2[T]) Below(t T) bool { return o.V.Less(t) }

type Ord[T interface{ Less(T) bool }] struct{ V T }

func (o Ord[T]) Below(t T) bool { return o.V.Less(t) }
