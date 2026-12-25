package lib

type Sealed interface {
	Decode() string
	Take() int
	seal() string
}

type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) Take() int      { return len(v.Name) }
func (v V) seal() string   { return "seal " + v.Name }

func Ask(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Decode() + " " + s.seal()
	}
	return "no"
}
