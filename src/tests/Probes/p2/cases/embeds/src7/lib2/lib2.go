package lib2

type A15 struct {
	id   int
	Kind string
	Tag  string
}
type AD16 A15
type A9 struct{ A15 }
type AD9 A9
type AD10 AD9

func (v *AD9) Tag2() string { return "AD9.Tag2" }

func New16(s string) *AD16 { return &AD16{1, s, "t"} }
