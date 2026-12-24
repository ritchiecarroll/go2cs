// A pointer to a generic struct that embeds another package's type meets that package's interface through an unexported method
// with an EMPTY body, the sealed-marker idiom: `v.(lib.Sealed)` inside lib read false for it, where Go reads true.
package main

import (
	"fmt"

	"SealedMarkerGenericPointer/lib"
)

type value[E any] struct{ lib.T }

type pointer[E any] struct{ *lib.Q }

type inside[E any] struct {
	lib.Q
	V E
}

type two[K comparable, V any] struct {
	lib.T
	M map[K]V
}

type below[E any] struct{ value[E] }

type plain struct{ lib.T }

type never[E any] struct{ lib.Never }

// own has a method of the marker's name that is main's own, which is another method to Go.
type own[E any] struct{ V E }

func (*own[E]) sealed() {}

func main() {
	q := &lib.Q{C: 3}
	fmt.Println(lib.IsSealed(&value[int]{}), lib.IsSealed(value[int]{}))
	fmt.Println(lib.IsSealed(&pointer[int]{q}), lib.IsSealed(pointer[int]{q}))
	fmt.Println(lib.IsSealed(&inside[string]{}), lib.IsSealed(inside[string]{}))
	fmt.Println(lib.IsSealed(&two[string, int]{}), lib.IsSealed(two[string, int]{}))
	fmt.Println(lib.IsSealed(&below[bool]{}), lib.IsSealed(below[bool]{}))
	fmt.Println(lib.IsSealed(&plain{}), lib.IsSealed(plain{}))
	fmt.Println(lib.IsSealed(&never[int]{}), lib.IsSealed(never[int]{}), lib.IsSealed(&own[int]{}), lib.IsSealed(new(int)))

	in := &inside[string]{Q: lib.Q{C: 4}, V: "v"}
	fmt.Println(lib.Kind(&value[int]{}), lib.Kind(&pointer[int]{q}), lib.Kind(in), lib.Kind(*in), lib.Kind(&never[int]{}))
	in.C = 5
	fmt.Println(lib.Kind(in), lib.Same(in, in), lib.Same(in, &inside[string]{Q: lib.Q{C: 5}, V: "v"}))
}
