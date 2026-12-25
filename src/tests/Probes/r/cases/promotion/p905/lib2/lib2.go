package lib2

type Decoder interface{ Decode() string }

type V struct{}

func (V) Decode() string { return "V" }

type Inner struct{ V }

var Last *string

type P struct{ S string }

func (p *P) Decode() string { Last = &p.S; return "P" }

type Q struct{ N int }

func (q *Q) Decode() string { q.N++; return "Q" }

type U struct{}

func (U) Decode() string { return "U" }

