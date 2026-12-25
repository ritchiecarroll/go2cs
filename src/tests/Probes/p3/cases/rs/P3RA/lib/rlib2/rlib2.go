package rlib2

type v0 struct{}

func (v0) seal() string { return "lib2 seal" }

type W struct{ v0 }

type Sealed2 interface{ seal() string }

func IsSealed2(value any) string {
	s, ok := value.(Sealed2)
	if !ok {
		return "no"
	}
	return s.seal()
}
