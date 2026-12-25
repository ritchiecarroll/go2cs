// Package lib has a sealed interface.
package lib

type Sealed interface {
	Name() string
	sealed()
}

type Seal struct{ S string }

func (s Seal) Name() string { return s.S }
func (s Seal) sealed()      {}

type SealBox struct{ Sealed }

func Take(s Sealed) string { s.sealed(); return "taken " + s.Name() }
