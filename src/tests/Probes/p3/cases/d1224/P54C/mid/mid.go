package mid

import "P54C/in"

type Header struct{ in.Header }

type A struct{ in.T }

type T struct{ A }

type PH struct{ *in.Header }

type Zed struct {
	in.Z
	N int
}

type Box[E any] struct {
	in.Header
	V E
}
