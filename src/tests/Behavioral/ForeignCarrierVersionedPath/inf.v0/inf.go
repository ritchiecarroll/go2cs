// Package inf sits at the import path element "inf.v0" (gopkg.in/inf.v0's shape): the
// package is named for the part before the dot, so its C# class is inf_package in the
// namespace the full path gives, never a path-derived v0_package.
package inf

type rounder interface{ Round() int }

// Rounder is a defined type over an interface, so its descriptor rides a carrier type,
// Rounderᴅ, beside it in this package's class.
type Rounder rounder

// Half rounds a value halfway up.
type Half struct{ N int }

func (h Half) Round() int { return (h.N + 1) / 2 }
