package lib

// Doubler constrains its parameter by itself.
type Doubler[T Doubler[T]] interface {
	Double() T
	Value() int
}

// Keyed constrains its parameter by itself too, and nothing but conversions uses it.
type Keyed[T Keyed[T]] interface {
	Double() T
	Key() string
}

type Loose[T any] interface{ Double() T }

func Twice[T Doubler[T]](t T) int { return t.Double().Double().Value() }

type Box[T Doubler[T]] struct{ V T }

func (b Box[T]) Get() int { return b.V.Double().Value() }

type Getter interface{ Get() int }
