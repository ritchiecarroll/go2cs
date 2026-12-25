package lib2

type V struct{ N int }

func (V) seal() string { return "lib2 seal" }
func (V) Name() string { return "V" }

type Sealed interface{ seal() string }

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.seal()
	}
	return "no"
}

// W promotes seal from an unexported embed.
type v0 struct{ n int }

func (v0) seal() string { return "lib2 v0 seal" }

type W struct{ v0 }
type p0 struct{ n int }

func (p *p0) seal() string { p.n++; return "lib2 p0 seal" }

type P struct{ p0 }
type G[T any] struct {
	p0
	v T
}
