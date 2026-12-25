package lib2

type A15 struct{ Kind string }

type AD15 struct {
	A15
	Rank int
}

type AD16 AD15

func NewAD16(k string) *AD16 { return &AD16{A15{k}, 4} }
