package lib2

type A8 struct {
	id int
	V8 int
}

type AD8 A8

func NewAD8() AD8   { return AD8{id: 8, V8: 80} }
func ID8(a AD8) int { return a.id }

type A15 struct {
	Kind string
	id   int
}

type AD15 A15
type AD16 AD15

func NewAD16() *AD16   { return &AD16{Kind: "k", id: 16} }
func ID16(a *AD16) int { return a.id }
