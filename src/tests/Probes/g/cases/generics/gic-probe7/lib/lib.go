package lib

// Ord's inline constraint names the parameter it constrains.
type Ord[T interface{ Less(T) bool }] struct{ V T }

func (o Ord[T]) Below(t T) bool { return o.V.Less(t) }

func Min[T interface{ Less(T) bool }](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

// The NAMED equivalent, the control.
type Lesser[T any] interface{ Less(T) bool }

type Ord2[T Lesser[T]] struct{ V T }

func (o Ord2[T]) Below(t T) bool { return o.V.Less(t) }
