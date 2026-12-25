package lib

type Sealed interface {
	Dec() string
	seal() string
}
type V struct{ Name string }

func (v V) Dec() string  { return "dec " + v.Name }
func (v V) seal() string { return "lib " + v.Name }



type Only interface{ seal() string }

func SealOnly(o Only) string { return o.seal() }
func Ask(v any) bool { _, ok := v.(Sealed); if o, ok2 := v.(Only); ok2 { println(o.seal()) }; return ok }
