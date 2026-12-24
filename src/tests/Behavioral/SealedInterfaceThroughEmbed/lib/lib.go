// Package lib declares interfaces only its own types have the methods of, and asks at run time which values meet them.
package lib

import (
	"fmt"
	"strconv"
)

type Sealed interface {
	Decode() string
	seal() string
}

// Marker is the shape of a generated server's guard: its method does nothing.
type Marker interface{ mark() }

// Other is met by nothing here.
type Other interface{ other() }

type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) seal() string   { return "seal " + v.Name }

type M struct{}

func (M) mark() {}

// Counter has both methods by pointer, and counts.
type Counter struct{ Count int }

func (c *Counter) Decode() string { c.Count++; return "count " + strconv.Itoa(c.Count) }
func (c *Counter) seal() string   { c.Count += 10; return "sealed at " + strconv.Itoa(c.Count) }

// Holder has V's methods through a type no other package can name.
type inner struct{ V }
type Holder struct{ inner }

func NewHolder(name string) Holder { return Holder{inner{V{name}}} }

func IsSealed(value any) string {
	sealed, ok := value.(Sealed)

	if !ok {
		return "no"
	}

	return sealed.Decode() + ", " + sealed.seal()
}

func Kind(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case Other:
		return "other"
	case Sealed:
		return "sealed: " + v.seal()
	case Marker:
		v.mark()
		return "marker"
	}

	return "neither"
}

// DecodesBelow has Decode from an interface two embeds down.
type Decoder interface{ Decode() string }
type Decodes struct{ Decoder }
type DecodesBelow struct{ Decodes }

// Box and HiddenBox hold the interface itself, HiddenBox through a type no other package can name.
type Box struct{ Sealed }
type hidden struct{ Sealed }
type HiddenBox struct{ hidden }

func NewHiddenBox(sealed Sealed) HiddenBox { return HiddenBox{hidden{sealed}} }

// GenericBox and FieldBox hold it the same way, and UnnamedBox holds an interface no other package can name either.
type GenericBox[T any] struct {
	hidden
	Value T
}
type FieldBox struct {
	hidden
	Sealed int
}
type unnamed interface {
	Decode() string
	seal() string
}
type holdsUnnamed struct{ unnamed }
type UnnamedBox struct{ holdsUnnamed }

func NewGenericBox[T any](sealed Sealed, value T) GenericBox[T] {
	return GenericBox[T]{hidden{sealed}, value}
}
func NewFieldBox(sealed Sealed) FieldBox     { return FieldBox{hidden{sealed}, 1} }
func NewUnnamedBox(sealed Sealed) UnnamedBox { return UnnamedBox{holdsUnnamed{sealed}} }

// Step's method takes and answers types of lib's own.
type step struct{ count int }
type Step interface {
	Sealed
	step(s step, more ...int) *step
}

type Stepper struct{ V }

func (v Stepper) step(s step, more ...int) *step { return &step{s.count + len(more)} }

func Steps(value any) string {
	if s, ok := value.(Step); ok {
		return strconv.Itoa(s.step(step{40}, 1, 2).count) + " " + s.seal()
	}

	return "no steps"
}

// Marked has a method of M's or Counted's, and those of the interface.
type Marked interface {
	Sealed
	mark()
}

// Counted's mark is by pointer, and counts.
type Counted struct{ Marks int }

func (c *Counted) mark() { c.Marks++ }

// Both has all three itself.
type Both struct {
	V
	*Counted
}

func IsMarked(value any) string {
	marked, ok := value.(Marked)

	if !ok {
		return "not marked"
	}

	marked.mark()

	return "marked " + marked.seal()
}

// Keeps is generic, and so is what meets it.
type Keeps[T any] interface {
	Kept() T
	keep(value T) string
}
type keeper[T any] struct{ value T }

func (k keeper[T]) Kept() T             { return k.value }
func (k keeper[T]) keep(value T) string { return fmt.Sprint("keeps ", value, " after ", k.value) }

func NewKeeper[T any](value T) Keeps[T] { return keeper[T]{value} }

func Keep[T any](keeps any, value T) string {
	if k, ok := keeps.(Keeps[T]); ok {
		return fmt.Sprint(k.Kept(), " ", k.keep(value))
	}

	return "keeps nothing"
}

// Gate has an unexported method named with a C# keyword, and Hall holds one.
type Gate interface {
	Name() string
	lock() string
}
type Door struct{ Label string }

func (d Door) Name() string { return d.Label }
func (d Door) lock() string { return d.Label + " locked" }

type Hall struct{ Gate }

func Lock(gate Gate) string { return gate.Name() + ": " + gate.lock() }
