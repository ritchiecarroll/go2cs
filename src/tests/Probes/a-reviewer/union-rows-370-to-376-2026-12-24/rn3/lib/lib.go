// Package lib has the structs that main defines its types over.
package lib

import (
	"rn3/lib2"
	"rn3/lib3"
)

type hid struct{ lib2.A1 }

type Y1 struct{ hid } // lib, lib2, lib3, generic

type Y2 struct{ lib2.A2 } // lib2, lib2 (unexported), generic of lib3

type Y3 struct{ *lib2.A3 } // lib2, lib3, lib3, generic

type Y4 struct{ lib2.A4 } // lib2, an alias of a generic instance

type Y5 struct{ lib2.A5 } // lib2, pointer to a generic struct, a plain struct with the method

type Y6 struct{ lib2.A6 } // lib2, generic

type gl = lib3.G[bool]

type Y7 struct{ gl } // an unexported alias of a generic instance, embedded itself

type hid8 struct{ lib3.AliasG }

type Y8 struct{ *hid8 } // pointer to an unexported struct over the alias

type Y9[T any] struct { // a generic struct as the base
	lib2.A2
	v T
}

type Y10 struct{ lib3.C3 } // lib3, lib3, generic

type Y11 struct{ lib3.GQ[string] } // a generic struct itself, the method below it

type hid12 struct{ lib3.GQ[string] }

type Y12 struct{ hid12 } // the same behind an unexported struct
