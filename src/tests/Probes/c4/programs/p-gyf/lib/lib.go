package lib

type Sealed interface {
	Dec() string
	seal() string
}
type V struct{ Name string }

func (v V) Dec() string  { return "dec " + v.Name }
func (v V) seal() string { return "lib " + v.Name }

func Ask(v any) bool { _, ok := v.(Sealed); return ok }

func Seal(s Sealed) string {
	bound := s.seal
	return s.seal() + ", " + bound() + ", " + Sealed.seal(s)
}
