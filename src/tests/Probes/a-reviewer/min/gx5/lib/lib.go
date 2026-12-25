package lib

import "fmt"

type Shape interface{ Area() float64 }
type Named interface{ Name() string }
type Both interface {
	Shape
	Named
}

// Sealed can only be met by embedding a type of this package.
type Sealed interface {
	mark() string
	Name() string
}

type Base struct{ N string }

func (b Base) mark() string { return "lib.Base:" + b.N }
func (b Base) Name() string { return b.N }

type Mid struct {
	Base
	Extra int
}

func AsSealed(v any) (string, bool) {
	s, ok := v.(Sealed)
	if !ok {
		return "", false
	}
	return s.mark() + "/" + s.Name(), true
}

func Mark(s Sealed) string { return s.mark() }

func Sum[T Shape](xs []T) float64 {
	total := 0.0
	for _, x := range xs {
		total += x.Area()
	}
	return total
}

func Describe[T Both](x T) string { return fmt.Sprintf("%s=%.1f", x.Name(), x.Area()) }

func First[T Named](xs ...T) string {
	if len(xs) == 0 {
		return "none"
	}
	return xs[0].Name()
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

type Box[T Shape] struct{ Items []T }

func (b *Box[T]) Add(x T)        { b.Items = append(b.Items, x) }
func (b *Box[T]) Total() float64 { return Sum(b.Items) }

func Pick[T Named](a, b T, first bool) T {
	if first {
		return a
	}
	return b
}
