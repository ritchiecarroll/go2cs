package lib

// Setter is a pointer-method constraint: P is T's pointer, with methods.
type Setter[T any] interface {
	*T
	Set(s string)
	Get() string
}

// Maker answers P, so a generic that hands it P hands it the parameter C# writes as T's box.
type Maker[T any, P Setter[T]] interface{ Make(s string) P }

type maker[T any, P Setter[T]] struct{ made int }

func (m *maker[T, P]) Make(s string) P {
	m.made++
	p := P(new(T))
	p.Set(s)
	return p
}

func NewMaker[T any, P Setter[T]]() Maker[T, P] { return &maker[T, P]{} }

// Made holds the interface.
type Made[T any, P Setter[T]] struct{ M Maker[T, P] }

func (m Made[T, P]) Use(s string) string { return m.M.Make(s).Get() }
