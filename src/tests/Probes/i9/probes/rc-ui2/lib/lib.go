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

// Marker's method returns nothing, and V's does something.
type Marker interface{ mark() }

// Numbered's method has a parameter and two results.
type Numbered interface{ number(int) (int, error) }

// V meets each interface.
type V struct{ Name string }

// Marks counts the calls of V's mark.
var Marks int

func (v V) Dec() string               { return "dec " + v.Name }
func (v V) seal() string              { return "lib " + v.Name }
func (v V) mark()                     { Marks++ }
func (v V) number(n int) (int, error) { return n, nil }

// Counter meets Sealed by its pointer.
type Counter struct{ N int }

func (c *Counter) Dec() string  { return "counter" }
func (c *Counter) seal() string { c.N++; return "lib counter" }

// Holder has Sealed's methods from the interface it embeds.
type Holder struct{ Sealed }

// Seal calls the method of an interface value, by the method, a method value and a method expression.
func Seal(s Sealed) string {
	bound := s.seal
	return s.seal() + ", " + bound() + ", " + Sealed.seal(s)
}

// SealOnly calls the method of the narrower interface.
func SealOnly(o Only) string { return o.seal() }

// Number calls number.
func Number(n Numbered) int { value, _ := n.number(3); return value }

// Mark is how many calls V's mark counted in one of m's.
func Mark(m Marker) int { Marks = 0; m.mark(); return Marks }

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

// Wrapped promotes Sealed's methods from an embed no other package can name, and WrappedCounter from one by pointer.
type wrappedV struct{ V }
type Wrapped struct{ wrappedV }

func NewWrapped(name string) Wrapped { return Wrapped{wrappedV{V{Name: name}}} }

type wrappedCounter struct{ Counter }
type WrappedCounter[T any] struct {
	wrappedCounter
	Held T
}
