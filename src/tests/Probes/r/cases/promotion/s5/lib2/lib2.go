package lib2

type Sealed interface {
	Decode() string
	seal() string
}

func IsSealed(v any) bool { _, ok := v.(Sealed); return ok }
func Seal(s Sealed) string { return s.seal() }

type A1 struct{ N int }

func (A1) Decode() string { return "A1" }
func (A1) seal() string   { return "seal A1" }

type A2 struct{ *A1 }
type A2v struct{ A1 }
