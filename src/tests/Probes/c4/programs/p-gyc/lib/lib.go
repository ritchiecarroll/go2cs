// Package lib has interfaces with unexported methods. A method of the same name in another package is another method.
package lib

import "reflect"

// Sealed has an exported method and an unexported one.
type Sealed interface {
	Dec() string
	seal() string
}

// Only has the unexported method alone.
type Only interface{ seal() string }

// V meets each interface.
type V struct{ Name string }


func (v V) Dec() string               { return "dec " + v.Name }
func (v V) seal() string              { return "lib " + v.Name }

// Seal calls the method of an interface value, by the method, a method value and a method expression.
func Seal(s Sealed) string {
	bound := s.seal
	return s.seal() + ", " + bound() + ", " + Sealed.seal(s)
}

// SealOnly calls the method of the narrower interface.
func SealOnly(o Only) string { return o.seal() }

// Ask is what assertions, a type switch and reflect find.
func Ask(value any) string {
	result := "no"
	if s, ok := value.(Sealed); ok {
		result = s.seal()
	}
	if o, ok := value.(Only); ok {
		result += ", " + o.seal()
	}
	switch each := value.(type) {
	case Sealed:
		result += ", sealed " + each.seal()
	case Only:
		result += ", only " + each.seal()
	}
	if reflect.TypeOf(value).Implements(reflect.TypeFor[Sealed]()) {
		result += ", implements"
	}
	return result
}
