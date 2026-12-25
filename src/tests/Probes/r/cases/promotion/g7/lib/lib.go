package lib

import "g7/lib2"

type own struct{ n int }

func (own) seal() string { return "lib seal" }

type in struct{ own }

type Sealed interface{ seal() string }

func Try(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.seal()
	}
	return "no"
}

// Both has lib's seal two levels down, and lib2's one level down: two methods.
type Both struct {
	in
	lib2.V
}
type BothP struct {
	*in
	*lib2.V
}

func NewBothP() BothP { return BothP{&in{}, &lib2.V{}} }

func Direct() string { return Both{}.seal() + ", " + NewBothP().seal() }

type WithW struct {
	in
	lib2.W
}
type WithP struct {
	in
	lib2.P
}
type WithG struct {
	in
	lib2.G[int]
}

func Direct2() string { return WithW{}.seal() + ", " + WithP{}.seal() + ", " + WithG{}.seal() }
