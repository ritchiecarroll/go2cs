package lib

type Sealed interface {
	Decode() string
	seal() string
}
type Decoder interface{ Decode() string }
type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) seal() string   { return "seal " + v.Name }

type Inner struct{ Decoder }
type Inner2 struct{ Inner }
type held struct{ Decoder }
type Held struct{ held }
type DV struct{ V }

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Decode() + "/" + s.seal()
	}
	return "no"
}
