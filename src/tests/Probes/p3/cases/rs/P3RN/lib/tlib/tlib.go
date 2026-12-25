package tlib

type Sealed interface {
	Decode() string
	seal() string
}
type Sealer interface{ seal() string }
type Decoder interface{ Decode() string }

type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) seal() string   { return "seal " + v.Name }

type DV struct{ V }

type Inner struct{ Decoder }
type Inner2 struct{ Inner }
type held struct{ Decoder }
type Held struct{ held }

func NewHeld(d Decoder) Held { return Held{held{d}} }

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
	case Sealed:
		return "sealed: " + v.Decode()
	case Decoder:
		return "decoder: " + v.Decode()
	case Sealer:
		return "sealer: " + v.seal()
	}
	return "neither"
}

type DDV struct{ DV }

type Plain interface {
	Decode() string
	Take() int
}

// Wrap takes Take itself, and Decode from the interface.
type Wrap struct{ Plain }

func (Wrap) Take() int { return 90 }

type Middle struct{ Wrap }

// Outer picks DV's Decode over Inner2's inside this package.
type Outer struct {
	Inner2
	DV
}

// Below has Decode from an interface three embeds down.
type Below struct{ Inner2 }
