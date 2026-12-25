package lib

type Decoder interface{ Decode() string }

type Leaf struct{}

func (Leaf) Decode() string { return "leaf" }

type Mid struct{ Leaf }

type P struct{ S string }

func (p *P) Decode() string { return "P" + p.S }

// T: P's method is one level down, Leaf's two.
type T struct {
	Mid
	P
}
