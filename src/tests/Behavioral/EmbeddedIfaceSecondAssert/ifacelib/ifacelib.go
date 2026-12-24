// Package ifacelib declares an interface with an unexported method, for a struct in another package to embed.
package ifacelib

import "EmbeddedIfaceSecondAssert/shapes"

type Hidden interface {
	tag() string
	Other() string
}

type Pair interface{ Other() string }

// Figure is the alias that a struct of a third package embeds.
type Figure = shapes.Shape

type tagger interface{ tag() string }

type Impl struct{ ID string }

func (i Impl) tag() string   { return "tag:" + i.ID }
func (i Impl) Other() string { return "other:" + i.ID }

// Tagged asserts v to this package's tagger: a struct of another package that embeds Hidden has tag() by
// promotion, and that tag() is this package's.
func Tagged(v any) string {
	if t, ok := v.(tagger); ok {
		return "true  " + t.tag()
	}

	return "false"
}

// Failure embeds an interface as a field other packages cannot name.
type Failure struct{ error }

func NewFailure(err error) Failure { return Failure{err} }

func (f Failure) Text() string { return "failure: " + f.Error() }

// Registry is embedded by Option, and a package can call its own struct over an Option a Registry too.
type Registry interface{ Entry() string }

type Option struct{ Registry }

type Word string

func (w Word) Entry() string { return "entry " + string(w) }

type cause struct{ error }

// hidden has the entries of its promoted methods in this package alone.
type hidden cause

// Open is hidden for others to embed.
type Open = hidden

type Shown cause

func NewCauses(err error) (Open, Shown) { return Open{err}, Shown{err} }
