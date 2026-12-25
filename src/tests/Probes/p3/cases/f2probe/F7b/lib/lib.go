package lib

type Object interface{ GetName() string }

type Agg interface{ Mark() string }

type Funcs[T Object] struct{ Add func(T) }

func (f Funcs[T]) Mark() string { return "funcs" }

func (f Funcs[T]) NameOf(obj T) string { return obj.GetName() }
