// Package upmlib declares generic functions over a pointer-method type parameter that nothing in this
// package instantiates. None reaches a method through the type parameter, so none is refused: the calls come
// from another package (main), with main's own pointer type and with this package's. A method called through
// the type parameter here would be refused (GO2CS2013); main.go's header names the pin.
//
// A value of the type parameter converted to a NON-EMPTY interface is not refused: it is erased to its pointer,
// and with no shape witness beside it the conversion goes through the dynamic type at run time, which binds the
// pointer's methods however the pointee's package declares them. The interface's methods are then called on the
// interface value, never through the type parameter.
package upmlib

// Positioner is the method the type parameter's pointer carries.
type Positioner interface{ Pos() int }

// Item is this package's own type with a pointer method.
type Item struct{ ID int }

func (i *Item) Pos() int { return i.ID }

// Load passes the value where the parameter is the pointer type itself, and returns the pointee.
func Load[N interface {
	*S
	Positioner
}, S any](n N) S {
	var p *S = n
	return *p
}

// AsAny converts the value to the empty interface.
func AsAny[N interface {
	*S
	Positioner
}, S any](n N) any {
	return n
}

// AsPositioner returns the value as the non-empty interface (a return).
func AsPositioner[N interface {
	*S
	Positioner
}, S any](n N) Positioner {
	return n
}

// NilKind passes a nil value of the type parameter as an argument: Go's non-nil interface over a nil pointer.
func NilKind[N interface {
	*S
	Positioner
}, S any]() string {
	return kind((N)(nil))
}

func kind(p Positioner) string {
	if p == nil {
		return "nil"
	}
	if i, ok := p.(*Item); ok {
		if i == nil {
			return "item(nil)"
		}
		return "item"
	}
	return "other"
}

// Total converts each value in a declaration and calls the method on the interface.
func Total[N interface {
	*S
	Positioner
}, S any](ns ...N) int {
	total := 0
	for _, n := range ns {
		var p Positioner = n
		total += p.Pos()
	}
	return total
}

// Pair converts as a composite-literal element and as an explicit conversion.
func Pair[N interface {
	*S
	Positioner
}, S any](a, b N) []Positioner {
	return []Positioner{a, Positioner(b)}
}
