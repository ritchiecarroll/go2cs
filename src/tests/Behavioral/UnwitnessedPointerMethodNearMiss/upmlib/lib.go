// Package upmlib declares generic functions over a pointer-method type parameter that nothing in this
// package instantiates. None converts the value to a non-empty interface or reaches a method through it, so
// none is refused: the calls come from another package (main), with main's own pointer type and with this
// package's. A method called through the type parameter here would be refused (GO2CS2013); main.go's header
// names the pin.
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
