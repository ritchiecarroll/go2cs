package lib

type Sealed interface{ sealed() }

type SealedInt interface{ mark() int }

type G[T any] struct{ V T }

func (*G[T]) sealed() {}

func (*G[T]) mark() int { return 1 }

type P struct{}

func (*P) sealed() {}

type V[T any] struct{ V T }

func (V[T]) sealed() {}

func IsSealed(v any) bool {
	_, ok := v.(Sealed)
	return ok
}

func IsMarked(v any) bool {
	_, ok := v.(SealedInt)
	return ok
}

func Kind(v any) string {
	switch v.(type) {
	case Sealed:
		return "sealed"
	case nil:
		return "nil"
	}
	return "open"
}

func Call(v any) { v.(Sealed).sealed() }
