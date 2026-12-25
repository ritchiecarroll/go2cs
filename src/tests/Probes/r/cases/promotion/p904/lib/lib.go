package lib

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

// Each: the one level down method is Go's, Inner's V is two down.
type T1 struct {
	Inner
	*P
}
type T2 struct {
	Inner
	*Q
}
type T3 struct {
	Inner
	*U
}
type T4 struct {
	*Inner
	*U
}
type T5 struct {
	Inner
	P
}
type T6 struct {
	Inner
	U
}
type T7 struct {
	Inner
	Decoder
}

// Two holds Decode twice: V's one down, and Inner's V two down.
type Two struct {
	V
	Inner
}

// TieIn holds it twice at one depth, so it has none.
type TieIn struct {
	V
	U
}
type T8 struct {
	TieIn
	*Q
}
type T9 struct {
	Two
	Decoder
}
type T10 struct {
	Two
	*U
}
type T11 struct {
	*TieIn
	*U
}
type T12 struct {
	TieIn
	Q
}
type hid struct {
	V
	Q
	Decoder
}
type T13 struct {
	hid
	*P
}
