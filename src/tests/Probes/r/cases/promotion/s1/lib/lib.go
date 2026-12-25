package lib

import "s1/lib2"

type One struct{ lib2.V }
type Two struct{ One }
type Ptr struct{ *lib2.V }
type PtrP struct{ *lib2.P }
type ValP struct{ lib2.P }

type inner struct {
	lib2.D
	lib2.V
}

// Dup has V one down, and once more below inner.
type Dup struct {
	lib2.V
	inner
}

type Gen[T any] struct {
	lib2.V
	X T
}
