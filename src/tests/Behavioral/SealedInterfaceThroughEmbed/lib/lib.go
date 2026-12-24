// Package lib declares interfaces only its own types have the methods of, and asks at run time which values meet them.
package lib

import "strconv"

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
