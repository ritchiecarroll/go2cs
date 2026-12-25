package lib

import "example.com/probe/lib2"

type S2 struct {
	*lib2.A
	lib2.B
}
type SD S2
type E struct{ *lib2.H[string] }
