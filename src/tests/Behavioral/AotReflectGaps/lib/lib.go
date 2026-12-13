// Package lib declares a struct and never spells a pointer to it. Until 2026-12-09 go2cs-gen gave
// such a struct no generated operations face (IGoTypeOpsSource); the pointer to it is spelled in
// package main, a different compilation, which is the shape seat #34's first gap names. Every
// converted struct now carries its own face, and this row keeps guarding the cross-compilation shape.
package lib

// Hidden is reached only through main's *lib.Hidden field.
type Hidden struct {
	A int
	B string
}
