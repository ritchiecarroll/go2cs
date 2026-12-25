package rlib

import (
	"strconv"

	"P3RA/lib/rlib2"
)

type Sealed interface {
	Decode() string
	seal() string
}

type Sealer interface{ seal() string }
type Decoder interface{ Decode() string }
type Marker interface{ mark() }
type Other interface{ other() }

type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) seal() string   { return "seal " + v.Name }

type M struct{}

func (M) mark() {}

type Counter struct{ Count int }

func (c *Counter) Decode() string { c.Count++; return "count " + strconv.Itoa(c.Count) }
func (c *Counter) seal() string   { c.Count += 10; return "sealed at " + strconv.Itoa(c.Count) }

type inner struct{ V }
type Holder struct{ inner }

func NewHolder(name string) Holder { return Holder{inner{V{name}}} }

type W struct{ V }

type own struct{}

func (own) seal() string { return "lib own seal" }

type in struct{ own }

// Both has rlib's seal below in, and rlib2's below W.
type Both struct {
	in
	rlib2.W
}

func BothSeal() string {
	return Both{}.seal() + " | " + IsSealer(Both{}) + " | " + rlib2.IsSealed2(Both{})
}

func IsSealed(value any) string {
	sealed, ok := value.(Sealed)
	if !ok {
		return "no"
	}
	return sealed.Decode() + ", " + sealed.seal()
}

func IsSealer(value any) string {
	sealed, ok := value.(Sealer)
	if !ok {
		return "no"
	}
	return sealed.seal()
}

func Kind(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case Other:
		return "other"
	case Sealed:
		return "sealed: " + v.seal()
	case Marker, Decoder:
		return "marker or decoder"
	case Sealer:
		return "sealer: " + v.seal()
	}
	return "neither"
}
