package lib

type Decoder interface{ Decode() string }
type dec struct{}

func (dec) Decode() string { return "far" }

type c struct{ dec }
type b struct{ c }
type a struct{ b }
type Far struct{ a }
type dec2 struct{}

func (dec2) Decode() string { return "far2" }

type e struct{ dec2 }
type Far2 struct{ e }
type Fixed string

func (f Fixed) Decode() string { return string(f) }

type held struct{ Decoder }
type Held struct{ held }

func NewHeld(s string) Held { return Held{held{Fixed(s)}} }
func Ask(v any) string {
	if d, ok := v.(Decoder); ok {
		return d.Decode()
	}
	return "no"
}
