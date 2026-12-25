package lib

type Decoder interface{ Decode() string }

func IsDecoder(v any) bool { _, ok := v.(Decoder); return ok }

type V struct{ S string }

func (V) Decode() string { return "V" }

type P struct{ N int }

func (p *P) Decode() string { p.N++; return "P" }

var Last *string

// Box takes the address of its receiver's field.
type Box struct{ S string }

func (b *Box) Decode() string { Last = &b.S; return "Box" }

type G[T any] struct {
	V
	X T
}
