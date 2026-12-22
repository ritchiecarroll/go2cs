// Package lib2 promotes methods of its own and of package lib.
package lib2

import "PromotedForeignDepth/lib"

type z0 struct{ s string }

func (z0) Decode() string { return "z" }

type z1 struct{ z0 }
type z2 struct{ z1 }
type z3 struct{ z2 }

// Z has Decode four levels down.
type Z struct{ z3 }

// Mid has lib.Direct's Decode one level down, MidFar lib.Far's five, and MidP lib.PNear's three.
type Mid struct{ lib.Direct }
type MidFar struct{ lib.Far }
type MidP struct{ lib.PNear }

// Over has lib's tie one level further down, and Mixed ties lib's method with one of its own.
type Over struct{ lib.HiddenTie }
type Mixed struct {
	lib.Direct
	z0
}
