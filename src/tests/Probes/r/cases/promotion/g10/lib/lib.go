package lib

type Sealed interface{ seal() string }
type V struct{ N string }

func (v V) seal() string { return "lib " + v.N }
func Ask(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.seal()
	}
	return "no"
}
