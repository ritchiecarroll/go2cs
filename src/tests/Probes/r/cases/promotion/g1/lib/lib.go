package lib

type Decoder interface{ Decode() string }

func Is(v any) bool { _, ok := v.(Decoder); return ok }

type A struct{ S string }

func (A) Decode() string { return "A" }

type B struct{ N int }

func (B) Decode() string { return "B" }

// Tied has two Decodes one level down, so none.
type Tied struct {
	A
	Decoder
}

type Over Tied
type Two struct {
	A
	B
}
type OverTwo Two
type Holds struct{ B }
type Plain struct{ A }
type OverPlain Plain
