package lib2

type Sealed interface {
	Decode() string
	seal() string
}

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Decode() + "/" + s.seal()
	}
	return "no"
}

type A1 struct{ N int }

func (a A1) Decode() string { return "A1" }
func (a A1) seal() string   { return "seal A1" }

type A2 struct{ *A1 }
type A2v struct{ A1 }

type B struct{ S string }

func (b B) Decode() string { return "B" }
func (b B) seal() string   { return "seal B" }

type BelowB struct{ B }

// P's methods are by pointer, and one keeps the address of a field.
type P struct{ N int }

var last *int

func (p *P) Decode() string { last = &p.N; return "P" }
func (p *P) seal() string   { p.N++; return "seal P" }

type OnlyDecode struct{}

func (OnlyDecode) Decode() string { return "only" }

type BelowOnly struct{ OnlyDecode }
