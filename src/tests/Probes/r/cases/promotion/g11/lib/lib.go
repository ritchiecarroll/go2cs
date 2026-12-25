package lib

type Sealed interface {
	Decode() string
	seal() string
}
type Open interface{ Decode() string }

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Decode() + "/" + s.seal()
	}
	return "no"
}

type V struct{ N int }

func (V) Decode() string { return "V" }
func (V) seal() string   { return "seal V" }

type W struct{ N int }

func (W) Decode() string { return "W" }
