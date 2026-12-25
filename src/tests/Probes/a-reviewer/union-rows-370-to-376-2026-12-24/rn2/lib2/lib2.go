// Package lib2 is the second package on the way.
package lib2

import "rn2/lib3"

type A1 struct{ lib3.B3 }

type b2 struct{ lib3.G[string] }

type A2 struct{ b2 }

type A3 struct{ lib3.C3 }

type A4 struct{ lib3.AliasG }

type A5 struct{ *lib3.GQ[int] }

type A6 struct{ lib3.G[string] }
