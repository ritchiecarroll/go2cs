package lib

type Sealed interface {
	Decode() string
	seal() string
}
type Open interface{ Decode() string }

type V struct{ N string }

func (v V) Decode() string { return "decode " + v.N }
func (v V) seal() string   { return "seal " + v.N }

type P struct{ N int }

func (p *P) Decode() string { p.N++; return "pointer decode" }
func (p *P) seal() string   { p.N++; return "pointer seal" }

type Holder struct{ Sealed }

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Decode() + "/" + s.seal()
	}
	return "no"
}
