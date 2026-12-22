package main

import (
	"fmt"

	"EmbeddedGenericPromotion/lib"
)

// Each struct below reaches one struct of another package twice, at two depths: Go promotes its methods from the
// shallower embed alone, whichever embed is written first.
type in struct{ lib.Box }

type inV struct{ lib.Val }

type inG[T any] struct {
	lib.Box
	v T
}

type deeper struct{ in }

type direct struct {
	lib.Box
	in
}

type directLast struct {
	in
	lib.Box
}

type directGeneric[T any] struct {
	lib.Box
	in
	v T
}

type directLastGeneric[T any] struct {
	in
	lib.Box
	v T
}

type value[T any] struct {
	lib.Val
	inV
	v T
}

type valueLast struct {
	inV
	lib.Val
}

type overInstance struct {
	lib.Box
	inG[int]
}

type overInstanceGeneric[T any] struct {
	lib.Box
	inG[T]
	v T
}

type below struct {
	in
	deeper
}

type belowLast struct {
	deeper
	in
}

// tied reaches Box twice at depth 2, so it has no Decode.
type tied struct {
	in
	inG[int]
}

func calls(v any) string {
	d, decodes := v.(interface{ Decode() string })
	e, encodes := v.(interface{ Encode() string })
	switch {
	case decodes:
		return d.Decode()
	case encodes:
		return e.Encode()
	}
	return "none"
}

func repeatedEmbeds() {
	near, far := lib.Box{S: "near"}, in{lib.Box{S: "far"}}
	vNear, vFar := lib.Val{S: "near"}, inV{lib.Val{S: "far"}}
	farthest := deeper{in{lib.Box{S: "farthest"}}}

	a, b := direct{near, far}, directLast{far, near}
	fmt.Println(a.Decode(), calls(&a), calls(a), b.Decode(), calls(&b))
	c, d := directGeneric[int]{near, far, 1}, directLastGeneric[string]{far, near, "v"}
	fmt.Println(c.Decode(), calls(&c), calls(c), d.Decode(), calls(&d))
	e, f := value[int]{vNear, vFar, 1}, valueLast{vFar, vNear}
	fmt.Println(e.Encode(), calls(&e), calls(e), f.Encode(), calls(f))
	g, h := overInstance{near, inG[int]{far.Box, 1}}, overInstanceGeneric[bool]{near, inG[bool]{far.Box, true}, false}
	fmt.Println(g.Decode(), calls(&g), h.Decode(), calls(&h))
	i, j := below{far, farthest}, belowLast{farthest, far}
	fmt.Println(i.Decode(), calls(&i), j.Decode(), calls(&j))
	fmt.Println(calls(&tied{far, inG[int]{near, 1}}))
}
