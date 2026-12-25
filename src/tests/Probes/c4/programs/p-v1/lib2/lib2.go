package lib2

import "v1/lib"

// Mid promotes lib's method from one field down, MidFar from five, MidP a pointer one.
type Mid struct{ lib.Direct }
type MidFar struct{ lib.Far }
type MidP struct{ lib.PNear }
