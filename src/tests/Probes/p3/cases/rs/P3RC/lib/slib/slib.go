package slib

import "strconv"

type Sealed interface {
	Decode() string
	seal() string
}
type Sealer interface{ seal() string }
type Plain interface {
	Decode() string
	Take() int
}

type V struct{ Name string }

func (v V) Decode() string { return "V.Decode " + v.Name }
func (v V) seal() string   { return "V.seal " + v.Name }
func (v V) Take() int      { return len(v.Name) }

// Wrap takes Take itself, and Decode from the interface.
type Wrap struct{ Plain }

func (Wrap) Take() int { return 90 }

type Middle struct{ Wrap }
type Third struct{ Middle }

// SWrap has its own Decode, and seal from the interface.
type SWrap struct{ Sealed }

func (SWrap) Decode() string { return "SWrap.Decode" }

type SMiddle struct{ SWrap }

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

func IsPlain(value any) string {
	p, ok := value.(Plain)
	if !ok {
		return "no"
	}
	return p.Decode() + "/" + strconv.Itoa(p.Take())
}

func Kind(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case Sealed:
		return "sealed " + v.seal()
	case Plain:
		return "plain " + v.Decode()
	case Sealer:
		return "sealer " + v.seal()
	case interface{ Decode() string }:
		return "decoder " + v.Decode()
	}
	return "neither"
}
