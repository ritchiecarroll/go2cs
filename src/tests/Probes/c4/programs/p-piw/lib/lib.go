package lib

type Sealed interface{ seal() string }
type Full interface {
	Dec() string
	seal() string
}
type V struct{ Name string }

func (v V) seal() string { return v.Name }
func (v V) Dec() string  { return "dec" }

func Find(v any) string {
	r := ""
	if s, ok := v.(Sealed); ok { r += "S " + s.seal() } else { r += "S no" }
	if s, ok := v.(Full); ok { r += ", F " + s.seal() } else { r += ", F no" }
	return r
}
