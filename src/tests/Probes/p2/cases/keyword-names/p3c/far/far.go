package far

import "example.com/probe/lib"

type Far struct{ *lib.Holds }
type FarHidden struct{ *lib.Hidden }
type FarOwn struct{ *lib.OwnP }
type FarGate struct{ lib.Gate }
type FarGen[T any] struct {
	*lib.Holds
	V T
}
