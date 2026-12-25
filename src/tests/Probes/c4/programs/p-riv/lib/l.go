package lib

type A interface {
	Dec() string
	seal() string
}
type V struct{}

func (V) Dec() string  { return "d" }
func (V) seal() string { return "lib seal" }

func Call(a A) string { return a.seal() }
func Ask(v any) string {
	if a, ok := v.(A); ok {
		return a.seal()
	}
	return "no"
}
